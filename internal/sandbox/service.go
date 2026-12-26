// Package sandbox owns NeoRouter's cloud sandbox routing: starting remote
// sandboxes across connected providers with startup fallback, binding each
// running sandbox to its creating provider account, tracking vCPU-hour and USD
// credit allowances, enforcing global concurrency limits, reaping idle
// sandboxes automatically, and exposing both HTTP (/v1/sandboxes) and MCP
// (/v1/mcp) interfaces.
package sandbox

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
	"github.com/NeoLabs-Systems/neorouter/internal/providers"
	"github.com/NeoLabs-Systems/neorouter/internal/routerkeys"
	"github.com/NeoLabs-Systems/neorouter/internal/usage"
)

const (
	// Default rules applied when a user has not customized sandbox settings.
	DefaultMaxConcurrent  = 3
	MinMaxConcurrent      = 1
	MaxMaxConcurrent      = 20
	DefaultIdleTimeoutSec = 600  // 10 minutes
	MinIdleTimeoutSec     = 60   // 1 minute
	MaxIdleTimeoutSec     = 3600 // 1 hour
	DefaultMaxLifetimeSec = 7200 // 2 hours
	MinMaxLifetimeSec     = 300  // 5 minutes
	MaxMaxLifetimeSec     = 28800

	// DefaultExecTimeout bounds one command execution when the caller omits it.
	DefaultExecTimeout = 30 * time.Second
	MaxExecTimeout     = 120 * time.Second

	// MaxFileBytes caps a file uploaded or downloaded through the sandbox API.
	MaxFileBytes    = 10 << 20 // 10 MB over HTTP
	MaxMCPFileBytes = 2 << 20  // 2 MB inline over MCP

	settingKeyMaxConcurrent = "sandbox.max_concurrent"
	settingKeyIdleTimeout   = "sandbox.idle_timeout_sec"
	settingKeyMaxLifetime   = "sandbox.max_lifetime_sec"
)

// Status values stored in sandboxes.status.
const (
	StatusStarting = "starting"
	StatusRunning  = "running"
	StatusStopping = "stopping"
	StatusStopped  = "stopped"
	StatusExpired  = "expired"
	StatusFailed   = "failed"
)

// KeyAuth is the gateway's router-key authentication middleware.
type KeyAuth interface {
	Require(next http.Handler) http.Handler
	Key(r *http.Request) (*routerkeys.Row, bool)
}

// Space is the resolved management request space (internal/teams).
type Space struct {
	OwnerID string
	ActorID string
	IsOwner bool
	Role    string
}

// AccountInfo is one connected sandbox provider account as internal/sandbox
// needs it.
type AccountInfo struct {
	ID           string
	UserID       string
	DefinitionID string
	Slug         string
	Label        string
	BillingMode  providers.BillingMode
	Enabled      bool
	Status       string
	Definition   providers.Definition
}

// Accounts supplies the user's connected sandbox accounts and their adapters.
type Accounts interface {
	ListSandboxAccounts(ctx context.Context, userID string) ([]AccountInfo, error)
	Adapter(accountID string) providers.Adapter
}

// Settings reads and writes per-user settings (internal/settings).
type Settings interface {
	GetUser(ctx context.Context, userID, key string) (json.RawMessage, bool, error)
	SetUser(ctx context.Context, userID, key string, value any) error
}

// Budget records paid sandbox spend and checks key budget exhaustion.
type Budget interface {
	Spent(routerKeyID, budgetPeriod string, now time.Time) (float64, error)
	Record(routerKeyID, requestID string, amountUSD float64, now time.Time) error
}

// Usage records sandbox lifecycle events in the request log.
type Usage interface {
	Log(entry usage.Entry) error
}

// Rules is a user's configured sandbox safety limits.
type Rules struct {
	AutoStopMode   string `json:"autoStopMode"` // smart (default) | fixed
	MaxConcurrent  int    `json:"maxConcurrent"`
	IdleTimeoutSec int    `json:"idleTimeoutSec"`
	MaxLifetimeSec int    `json:"maxLifetimeSec"`
}

// Options wires external domain hooks into sandbox.Service.
type Options struct {
	DB         *dbx.DB
	Log        *slog.Logger
	Now        func() time.Time
	Accounts   Accounts
	Settings   Settings
	Budget     Budget
	Usage      Usage
	KeyAuth    KeyAuth
	ConsumeRPM func(row *routerkeys.Row, now time.Time) routerkeys.RPMResult
	KeyName    func(ctx context.Context, keyID string) string
	Space      func(r *http.Request) (Space, bool)
	Require    func(permission string) func(http.Handler) http.Handler
}

// Service owns cloud sandbox lifecycle, routing, allowances, and reaping.
type Service struct {
	db         *dbx.DB
	log        *slog.Logger
	now        func() time.Time
	accounts   Accounts
	settings   Settings
	budget     Budget
	usage      Usage
	keyAuth    KeyAuth
	consumeRPM func(row *routerkeys.Row, now time.Time) routerkeys.RPMResult
	keyName    func(ctx context.Context, keyID string) string
	space      func(r *http.Request) (Space, bool)
	require    func(permission string) func(http.Handler) http.Handler

	// Active reports whether the Sandboxes extension is on for ownerID.
	// Nil means always on (used by unit tests).
	Active func(ctx context.Context, ownerID string) bool
	// KeyRow looks up one of ownerID's router keys for Playground calls.
	KeyRow func(ownerID, keyID string) (*routerkeys.Row, error)

	// startMu serializes global concurrency reservation per user so parallel
	// POST /v1/sandboxes requests cannot overshoot MaxConcurrent.
	startMu  sync.Mutex
	inFlight map[string]int

	live liveUsage
}

// New constructs a sandbox Service.
func New(opts Options) *Service {
	log := opts.Log
	if log == nil {
		log = slog.Default()
	}
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	return &Service{
		db:         opts.DB,
		log:        log,
		now:        now,
		accounts:   opts.Accounts,
		settings:   opts.Settings,
		budget:     opts.Budget,
		usage:      opts.Usage,
		keyAuth:    opts.KeyAuth,
		consumeRPM: opts.ConsumeRPM,
		keyName:    opts.KeyName,
		space:      opts.Space,
		require:    opts.Require,
		inFlight:   map[string]int{},
		live:       liveUsage{entries: map[string]*liveEntry{}},
	}
}

// RulesFor returns the effective sandbox rules for userID.
func (s *Service) RulesFor(ctx context.Context, userID string) Rules {
	rules := Rules{
		AutoStopMode:   AutoStopSmart,
		MaxConcurrent:  DefaultMaxConcurrent,
		IdleTimeoutSec: DefaultIdleTimeoutSec,
		MaxLifetimeSec: DefaultMaxLifetimeSec,
	}
	if s.settings == nil {
		return rules
	}
	if raw, ok := s.readStringSetting(ctx, userID, settingKeyAutoStopMode); ok {
		rules.AutoStopMode = normalizeAutoStopMode(raw)
	}
	if n, ok := s.readIntSetting(ctx, userID, settingKeyMaxConcurrent); ok {
		rules.MaxConcurrent = clampInt(n, MinMaxConcurrent, MaxMaxConcurrent)
	}
	if n, ok := s.readIntSetting(ctx, userID, settingKeyIdleTimeout); ok {
		rules.IdleTimeoutSec = clampInt(n, MinIdleTimeoutSec, MaxIdleTimeoutSec)
	}
	if n, ok := s.readIntSetting(ctx, userID, settingKeyMaxLifetime); ok {
		rules.MaxLifetimeSec = clampInt(n, MinMaxLifetimeSec, MaxMaxLifetimeSec)
	}
	return rules
}

// RulesPatch updates one or more sandbox rules for userID.
type RulesPatch struct {
	AutoStopMode   *string `json:"autoStopMode"`
	MaxConcurrent  *int    `json:"maxConcurrent"`
	IdleTimeoutSec *int    `json:"idleTimeoutSec"`
	MaxLifetimeSec *int    `json:"maxLifetimeSec"`
}

// UpdateRules validates and persists rule overrides for userID.
func (s *Service) UpdateRules(ctx context.Context, userID string, patch RulesPatch) (Rules, error) {
	if patch.AutoStopMode != nil {
		mode := *patch.AutoStopMode
		if mode != AutoStopSmart && mode != AutoStopFixed {
			return Rules{}, httpserver.New(http.StatusBadRequest, "VALIDATION_ERROR", "autoStopMode must be smart or fixed.")
		}
		if s.settings != nil {
			if err := s.settings.SetUser(ctx, userID, settingKeyAutoStopMode, mode); err != nil {
				return Rules{}, err
			}
		}
	}
	if patch.MaxConcurrent != nil {
		if *patch.MaxConcurrent < MinMaxConcurrent || *patch.MaxConcurrent > MaxMaxConcurrent {
			return Rules{}, httpserver.New(http.StatusBadRequest, "VALIDATION_ERROR", "maxConcurrent must be between 1 and 20.")
		}
		if s.settings != nil {
			if err := s.settings.SetUser(ctx, userID, settingKeyMaxConcurrent, *patch.MaxConcurrent); err != nil {
				return Rules{}, err
			}
		}
	}
	if patch.IdleTimeoutSec != nil {
		if *patch.IdleTimeoutSec < MinIdleTimeoutSec || *patch.IdleTimeoutSec > MaxIdleTimeoutSec {
			return Rules{}, httpserver.New(http.StatusBadRequest, "VALIDATION_ERROR", "idleTimeoutSec must be between 60 and 3600.")
		}
		if s.settings != nil {
			if err := s.settings.SetUser(ctx, userID, settingKeyIdleTimeout, *patch.IdleTimeoutSec); err != nil {
				return Rules{}, err
			}
		}
	}
	if patch.MaxLifetimeSec != nil {
		if *patch.MaxLifetimeSec < MinMaxLifetimeSec || *patch.MaxLifetimeSec > MaxMaxLifetimeSec {
			return Rules{}, httpserver.New(http.StatusBadRequest, "VALIDATION_ERROR", "maxLifetimeSec must be between 300 and 28800.")
		}
		if s.settings != nil {
			if err := s.settings.SetUser(ctx, userID, settingKeyMaxLifetime, *patch.MaxLifetimeSec); err != nil {
				return Rules{}, err
			}
		}
	}
	return s.RulesFor(ctx, userID), nil
}

func (s *Service) readIntSetting(ctx context.Context, userID, key string) (int, bool) {
	raw, ok, err := s.settings.GetUser(ctx, userID, key)
	if err != nil || !ok || len(raw) == 0 {
		return 0, false
	}
	var value float64
	if err := json.Unmarshal(raw, &value); err != nil {
		return 0, false
	}
	return int(value), true
}

func (s *Service) readStringSetting(ctx context.Context, userID, key string) (string, bool) {
	raw, ok, err := s.settings.GetUser(ctx, userID, key)
	if err != nil || !ok || len(raw) == 0 {
		return "", false
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", false
	}
	return value, true
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
