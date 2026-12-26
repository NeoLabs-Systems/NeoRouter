// Package mcp serves NeoRouter's shared streamable-HTTP Model Context Protocol
// endpoint at /v1/mcp. Individual services (Email, Sandboxes, and future tools)
// register their own ToolProvider so /v1/mcp is never coupled to any single
// service being enabled.
package mcp

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
	"github.com/NeoLabs-Systems/neorouter/internal/routerkeys"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// KeyAuth is the gateway's router-key authentication middleware.
type KeyAuth interface {
	Require(next http.Handler) http.Handler
	Key(r *http.Request) (*routerkeys.Row, bool)
}

// ToolProvider adds one service's MCP tools for a calling router key.
// Register returns a short instruction snippet (when tools were added) and how
// many tools were registered for this key.
type ToolProvider interface {
	Name() string
	Register(server *sdk.Server, key *routerkeys.Row) (instructions string, count int)
}

// ProviderFunc adapts a named function to ToolProvider.
type ProviderFunc struct {
	ProviderName string
	Fn           func(server *sdk.Server, key *routerkeys.Row) (string, int)
}

// Name satisfies ToolProvider.
func (p ProviderFunc) Name() string { return p.ProviderName }

// Register satisfies ToolProvider.
func (p ProviderFunc) Register(server *sdk.Server, key *routerkeys.Row) (string, int) {
	if p.Fn == nil {
		return "", 0
	}
	return p.Fn(server, key)
}

// Service owns /v1/mcp and aggregates tools from every registered provider.
type Service struct {
	KeyAuth    KeyAuth
	ConsumeRPM func(row *routerkeys.Row, now time.Time) routerkeys.RPMResult
	Log        *slog.Logger
	Now        func() time.Time
	Providers  []ToolProvider
}

// New constructs a shared MCP service.
func New(log *slog.Logger) *Service {
	if log == nil {
		log = slog.Default()
	}
	return &Service{Log: log, Now: time.Now}
}

// Register adds a ToolProvider to the shared MCP server.
func (s *Service) Register(provider ToolProvider) {
	if provider == nil {
		return
	}
	s.Providers = append(s.Providers, provider)
}

// Routes mounts /v1/mcp on the gateway mux.
func (s *Service) Routes(mux *http.ServeMux) {
	mux.Handle("/v1/mcp", s.keyedHandler(s.Handler()))
}

// Handler returns the stateless streamable-HTTP MCP handler built per request
// for the calling router key.
func (s *Service) Handler() http.Handler {
	return sdk.NewStreamableHTTPHandler(func(r *http.Request) *sdk.Server {
		if s.KeyAuth == nil {
			return nil
		}
		row, ok := s.KeyAuth.Key(r)
		if !ok || row == nil {
			return nil
		}
		return s.serverForKey(row)
	}, &sdk.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
}

func (s *Service) serverForKey(row *routerkeys.Row) *sdk.Server {
	// Build the server first, then register all permitted tools and set dynamic
	// instructions based on what the key actually holds.
	var parts []string
	// Probe instructions cleanly by attaching tools to a fresh server.
	opts := &sdk.ServerOptions{}
	server := sdk.NewServer(&sdk.Implementation{Name: "neorouter", Title: "NeoRouter", Version: "1"}, opts)
	for _, provider := range s.Providers {
		if provider == nil {
			continue
		}
		hint, count := provider.Register(server, row)
		if count > 0 && strings.TrimSpace(hint) != "" {
			parts = append(parts, strings.TrimSpace(hint))
		}
	}
	if len(parts) > 0 {
		// Rebuild with combined instructions only if any provider contributed
		// instructions, so initialize responses carry accurate guidance.
		server = sdk.NewServer(&sdk.Implementation{Name: "neorouter", Title: "NeoRouter", Version: "1"}, &sdk.ServerOptions{
			Instructions: strings.Join(parts, " "),
		})
		for _, provider := range s.Providers {
			if provider != nil {
				provider.Register(server, row)
			}
		}
	}
	return server
}

var errInvalidKey = httpserver.New(http.StatusUnauthorized, "INVALID_API_KEY", "A valid NeoRouter key (nrt_…) is required.")

func (s *Service) keyedHandler(next http.Handler) http.Handler {
	serve := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.KeyAuth == nil {
			s.writeAPIError(w, r, errInvalidKey)
			return
		}
		row, ok := s.KeyAuth.Key(r)
		if !ok || row == nil {
			s.writeAPIError(w, r, errInvalidKey)
			return
		}
		if s.ConsumeRPM != nil {
			now := time.Now()
			if s.Now != nil {
				now = s.Now()
			}
			if result := s.ConsumeRPM(row, now); !result.Allowed {
				err := httpserver.New(http.StatusTooManyRequests, "KEY_RATE_LIMITED", "This router key exceeded its requests-per-minute limit.",
					map[string]any{"retryAfterSeconds": result.RetryAfterSeconds})
				err.RetryAfter = result.RetryAfterSeconds
				s.writeAPIError(w, r, err)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
	if s.KeyAuth == nil {
		return serve
	}
	return s.KeyAuth.Require(serve)
}

func (s *Service) writeAPIError(w http.ResponseWriter, r *http.Request, err error) {
	status, code, message := http.StatusInternalServerError, "INTERNAL_ERROR", "An internal error occurred."
	var details any
	var he *httpserver.HttpError
	if errors.As(err, &he) {
		if he.Status != 0 {
			status = he.Status
		}
		if he.Code != "" {
			code = he.Code
		}
		message, details = he.Message, he.Details
		if he.RetryAfter > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(he.RetryAfter))
		}
	} else if s.Log != nil {
		s.Log.Error("mcp: request failed", "path", r.URL.Path, "error", err)
	}
	kind := "invalid_request_error"
	switch {
	case status == http.StatusUnauthorized:
		kind = "authentication_error"
	case status == http.StatusForbidden:
		kind = "permission_error"
	case status == http.StatusNotFound:
		kind = "not_found_error"
	case status == http.StatusTooManyRequests:
		kind = "rate_limit_error"
	case status >= 500:
		kind = "api_error"
	}
	body := map[string]any{"message": message, "type": kind, "code": code}
	if details != nil {
		body["details"] = details
	}
	httpx.WriteJSON(w, status, map[string]any{"error": body})
}
