// Package pdavoice integrates github.com/neooriginal/subnautica-voice-sdk as a
// local text-to-speech model extension in NeoRouter.
//
// Admins enable the extension and install the English and/or German PDA voice
// models from the Extensions page. Models and the sherpa-onnx runtime are
// downloaded on demand into DATA_DIR/models/subnautica-voice, loaded lazily on
// first synthesis via purego (zero CGO), and unloaded after idle timeout.
// Installed voices are exposed as shared local speech models (pda-en, pda-de)
// through /v1/audio/speech and the Playground.
package pdavoice

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neorouter/internal/config"
	"github.com/NeoLabs-Systems/neorouter/internal/extensions"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

const (
	// ExtensionID is the stable id on the Extensions page and API.
	ExtensionID = "subnautica_voice"
	// ProviderDefinitionID is the extension-managed provider definition id.
	ProviderDefinitionID = "subnautica_voice"
	// AccountID is the single server-wide provider_accounts row managed by this extension.
	AccountID = "ext-subnautica-voice"
	// AccountSlug is the model ref prefix (e.g. subnautica-voice/pda-en).
	AccountSlug = "subnautica-voice"
	// DefaultIdleTimeout is how long a loaded voice stays in memory without requests.
	DefaultIdleTimeout = 15 * time.Minute
	// MaxSpeechChars caps one synthesis request to keep CPU usage bounded.
	MaxSpeechChars = 4000
)

// VoiceState is the lifecycle state of one voice.
type VoiceState string

const (
	StateNotInstalled VoiceState = "not_installed"
	StateDownloading  VoiceState = "downloading"
	StateReady        VoiceState = "ready"
	StateLoaded       VoiceState = "loaded"
	StateError        VoiceState = "error"
)

// VoiceStatus is the API representation of one voice's state.
type VoiceStatus struct {
	Lang       string     `json:"lang"`
	ModelID    string     `json:"modelId"`
	ModelRef   string     `json:"modelRef"`
	Label      string     `json:"label"`
	SizeMB     int        `json:"sizeMb"`
	SampleText string     `json:"sampleText"`
	State      VoiceState `json:"state"`
	Installed  bool       `json:"installed"`
	Loaded     bool       `json:"loaded"`
	Progress   *float64   `json:"progress,omitempty"`
	Error      *string    `json:"error,omitempty"`
}

// StatusSnapshot is returned by GET /api/v1/extensions/subnautica_voice/status.
type StatusSnapshot struct {
	RuntimeReady bool          `json:"runtimeReady"`
	Voices       []VoiceStatus `json:"voices"`
}

type voiceSlot struct {
	downloading bool
	progress    *float64
	errText     *string
	voice       Voice
	idle        *time.Timer
	loadMu      sync.Mutex
}

// Service owns the Subnautica PDA voice extension, its assets, loaded voices,
// and managed catalog account.
type Service struct {
	DB  *dbx.DB
	Cfg func() config.Config
	Log *slog.Logger
	// Active reports whether the extension is active for ownerID.
	Active func(ctx context.Context, ownerID string) bool
	// IsAdmin reports whether an account is an instance admin (lets admins
	// preview freshly installed voices before publishing to everyone).
	IsAdmin func(ctx context.Context, userID string) bool
	// SyncCatalog reconciles the managed account's models in the catalog.
	SyncCatalog func(ctx context.Context, accountID string) error
	// Space resolves the request's space for extension routes.
	Space func(r *http.Request) (Space, bool)

	// Optional overrides for tests (unexported so wiring_test ignores them).
	httpClient *http.Client
	loader     func(files VoiceFiles) (Voice, error)
	installer  func(ctx context.Context, lang string, progress func(float64)) error
	idleTime   time.Duration

	runtimeMu sync.Mutex
	mu        sync.Mutex
	slots     map[string]*voiceSlot
	closed    bool
}

// New builds the Subnautica PDA voice service.
func New(db *dbx.DB, cfg func() config.Config, log *slog.Logger) *Service {
	slots := make(map[string]*voiceSlot, len(Voices))
	for _, v := range Voices {
		slots[v.Lang] = &voiceSlot{}
	}
	return &Service{
		DB:    db,
		Cfg:   cfg,
		Log:   log,
		slots: slots,
	}
}

// SetTestHooks overrides the voice loader and asset installer for tests.
func (s *Service) SetTestHooks(loader func(VoiceFiles) (Voice, error), installer func(context.Context, string, func(float64)) error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.loader = loader
	s.installer = installer
}

// SeedVoiceForTest writes placeholder model, tokens, and espeak files on disk
// so E2E tests can exercise catalog sync and routing without downloading weights.
func SeedVoiceForTest(baseDir string, spec VoiceSpec) error {
	files := VoiceFilesFor(baseDir, spec)
	if err := writeFileAtomic(files.Model, []byte("test-onnx")); err != nil {
		return err
	}
	if err := writeFileAtomic(files.Tokens, []byte("a 0\n")); err != nil {
		return err
	}
	for _, rel := range spec.EspeakFiles {
		dstRel := strings.TrimPrefix(rel, "de/")
		dst := filepath.Join(baseDir, filepath.FromSlash(dstRel))
		if err := writeFileAtomic(dst, []byte("espeak")); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) log() *slog.Logger {
	if s.Log != nil {
		return s.Log
	}
	return slog.Default()
}

func (s *Service) idleTimeout() time.Duration {
	if s.idleTime > 0 {
		return s.idleTime
	}
	return DefaultIdleTimeout
}

// BaseDir is DATA_DIR/models/subnautica-voice.
func (s *Service) BaseDir() string {
	if s.Cfg != nil {
		if data := s.Cfg().Paths.Data; data != "" {
			return filepath.Join(data, "models", "subnautica-voice")
		}
	}
	return filepath.Join("models", "subnautica-voice")
}

// Extension returns the server-wide extension descriptor for internal/extensions:
// its endpoints, its start and stop, and the shared connection it manages.
func (s *Service) Extension() *extensions.Extension {
	return &extensions.Extension{
		ID:              ExtensionID,
		Scope:           extensions.Server,
		Default:         extensions.Off,
		Routes:          s.Routes,
		AdminRoutes:     s.AdminRoutes,
		Start:           s.Resume,
		Stop:            s.Close,
		AccountDeleting: s.accountDeleting,
		APIDocs:         APIDocs,
		Status: func(ctx context.Context, _ string) (map[string]any, error) {
			snap := s.Status(ctx)
			installed := 0
			langs := make([]string, 0, len(snap.Voices))
			downloading := false
			for _, v := range snap.Voices {
				if v.Installed {
					installed++
					langs = append(langs, v.Lang)
				}
				if v.State == StateDownloading {
					downloading = true
				}
			}
			return map[string]any{
				"installed":   installed,
				"voices":      langs,
				"downloading": downloading,
			}, nil
		},
		ManagedAccountID: func(ctx context.Context) string {
			if s.hasAnyInstalledVoice() && s.managedAccountExists(ctx) {
				return AccountID
			}
			return ""
		},
	}
}

func (s *Service) hasAnyInstalledVoice() bool {
	base := s.BaseDir()
	for _, spec := range Voices {
		if VoiceInstalled(base, spec) {
			return true
		}
	}
	return false
}

func (s *Service) managedAccountExists(ctx context.Context) bool {
	if s.DB == nil {
		return false
	}
	var one int
	err := s.DB.R.QueryRowContext(ctx, `SELECT 1 FROM provider_accounts WHERE id = ? AND enabled = 1`, AccountID).Scan(&one)
	return err == nil
}

// Status returns the current runtime and voice states.
func (s *Service) Status(_ context.Context) StatusSnapshot {
	base := s.BaseDir()
	rtReady := HasRuntime(base)
	s.mu.Lock()
	defer s.mu.Unlock()

	voices := make([]VoiceStatus, 0, len(Voices))
	for _, spec := range Voices {
		slot := s.slotLocked(spec.Lang)
		installed := VoiceInstalled(base, spec)
		loaded := slot.voice != nil

		state := StateNotInstalled
		switch {
		case slot.downloading:
			state = StateDownloading
		case loaded:
			state = StateLoaded
		case installed:
			state = StateReady
		case slot.errText != nil:
			state = StateError
		}
		var progressCopy *float64
		if slot.progress != nil {
			p := *slot.progress
			progressCopy = &p
		}
		var errCopy *string
		if slot.errText != nil {
			e := *slot.errText
			errCopy = &e
		}
		voices = append(voices, VoiceStatus{
			Lang:       spec.Lang,
			ModelID:    spec.ModelID,
			ModelRef:   AccountSlug + "/" + spec.ModelID,
			Label:      spec.Label,
			SizeMB:     spec.SizeMB,
			SampleText: spec.SampleText,
			State:      state,
			Installed:  installed,
			Loaded:     loaded,
			Progress:   progressCopy,
			Error:      errCopy,
		})
	}
	return StatusSnapshot{RuntimeReady: rtReady, Voices: voices}
}

func (s *Service) slotLocked(lang string) *voiceSlot {
	if s.slots == nil {
		s.slots = map[string]*voiceSlot{}
	}
	slot, ok := s.slots[lang]
	if !ok {
		slot = &voiceSlot{}
		s.slots[lang] = slot
	}
	return slot
}

// InstallVoice starts downloading the runtime (if missing) and the requested
// voice ("en" or "de") in the background, then syncs the catalog.
func (s *Service) InstallVoice(ctx context.Context, actorID, lang string) (StatusSnapshot, error) {
	spec, ok := VoiceSpecByLang(lang)
	if !ok {
		return StatusSnapshot{}, httpserver.New(http.StatusBadRequest, "VALIDATION_ERROR",
			fmt.Sprintf("Unknown voice %q: expected 'en' or 'de'.", lang))
	}

	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return StatusSnapshot{}, errors.New("pdavoice: service is closed")
	}
	slot := s.slotLocked(spec.Lang)
	if slot.downloading {
		s.mu.Unlock()
		return s.Status(ctx), nil
	}
	slot.downloading = true
	zero := 0.0
	slot.progress = &zero
	slot.errText = nil
	s.mu.Unlock()

	bgCtx := context.WithoutCancel(ctx)
	go s.runInstall(bgCtx, actorID, spec)
	return s.Status(ctx), nil
}

func (s *Service) runInstall(ctx context.Context, actorID string, spec VoiceSpec) {
	setProgress := func(p float64) {
		clamped := max(0, min(1, p))
		s.mu.Lock()
		slot := s.slotLocked(spec.Lang)
		slot.progress = &clamped
		s.mu.Unlock()
	}

	var err error
	if s.installer != nil {
		err = s.installer(ctx, spec.Lang, setProgress)
	} else {
		base := s.BaseDir()
		s.runtimeMu.Lock()
		needsRuntime := !HasRuntime(base)
		if needsRuntime {
			err = EnsureRuntime(ctx, s.httpClient, base, func(p float64) {
				setProgress(p * 0.45)
			})
		}
		s.runtimeMu.Unlock()
		if err == nil {
			if needsRuntime {
				err = EnsureVoice(ctx, s.httpClient, base, spec, func(p float64) {
					setProgress(0.45 + p*0.55)
				})
			} else {
				err = EnsureVoice(ctx, s.httpClient, base, spec, setProgress)
			}
		}
	}

	if err == nil {
		err = s.ensureAccountAndSync(ctx, actorID)
	}

	s.mu.Lock()
	slot := s.slotLocked(spec.Lang)
	slot.downloading = false
	if err != nil {
		msg := err.Error()
		slot.errText = &msg
		slot.progress = nil
		s.log().Warn("pdavoice: install failed", "lang", spec.Lang, "error", err)
	} else {
		slot.errText = nil
		slot.progress = nil
	}
	s.mu.Unlock()
}

// RemoveVoice unloads a voice, deletes its files, and reconciles the catalog.
func (s *Service) RemoveVoice(ctx context.Context, lang string) (StatusSnapshot, error) {
	spec, ok := VoiceSpecByLang(lang)
	if !ok {
		return StatusSnapshot{}, httpserver.New(http.StatusBadRequest, "VALIDATION_ERROR",
			fmt.Sprintf("Unknown voice %q: expected 'en' or 'de'.", lang))
	}

	s.mu.Lock()
	slot := s.slotLocked(spec.Lang)
	if slot.downloading {
		s.mu.Unlock()
		return StatusSnapshot{}, httpserver.New(http.StatusConflict, "VOICE_DOWNLOADING",
			"Wait for the download to finish before removing this voice.")
	}
	s.unloadLocked(slot)
	slot.errText = nil
	slot.progress = nil
	s.mu.Unlock()

	if err := RemoveVoiceFiles(s.BaseDir(), spec); err != nil {
		return StatusSnapshot{}, fmt.Errorf("pdavoice: remove voice files: %w", err)
	}
	if s.managedAccountExists(ctx) {
		if err := s.syncAccount(ctx); err != nil {
			s.log().Warn("pdavoice: catalog sync after remove failed", "lang", spec.Lang, "error", err)
		}
	}
	return s.Status(ctx), nil
}

// Synthesize generates WAV audio for text in the given language ("en" or "de").
func (s *Service) Synthesize(ctx context.Context, lang, text string, speed float32) ([]byte, error) {
	spec, ok := VoiceSpecByLang(lang)
	if !ok {
		return nil, fmt.Errorf("pdavoice: unknown language %q", lang)
	}
	if len([]rune(text)) > MaxSpeechChars {
		return nil, httpserver.New(http.StatusBadRequest, "INVALID_REQUEST",
			fmt.Sprintf("Input text exceeds the %d-character limit for local PDA voice synthesis.", MaxSpeechChars))
	}
	voice, err := s.loadVoice(ctx, spec)
	if err != nil {
		s.log().Warn("pdavoice: load voice failed", "lang", spec.Lang, "error", err)
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	wav, err := voice.Synthesize(text, speed)
	if err != nil {
		s.log().Warn("pdavoice: synthesize failed", "lang", spec.Lang, "error", err)
		return nil, err
	}
	s.touchIdle(spec.Lang)
	return wav, nil
}

func (s *Service) loadVoice(ctx context.Context, spec VoiceSpec) (Voice, error) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil, ErrClosed
	}
	slot := s.slotLocked(spec.Lang)
	if slot.voice != nil {
		v := slot.voice
		s.mu.Unlock()
		return v, nil
	}
	s.mu.Unlock()

	slot.loadMu.Lock()
	defer slot.loadMu.Unlock()

	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil, ErrClosed
	}
	if slot.voice != nil {
		v := slot.voice
		s.mu.Unlock()
		return v, nil
	}
	// Keep at most one ONNX voice session resident at a time to bound RAM
	// usage on small servers and avoid espeak-ng cross-language state issues.
	for otherLang, other := range s.slots {
		if otherLang != spec.Lang {
			s.unloadLocked(other)
		}
	}
	s.mu.Unlock()

	base := s.BaseDir()
	if !VoiceInstalled(base, spec) {
		return nil, httpserver.New(http.StatusServiceUnavailable, "VOICE_NOT_INSTALLED",
			fmt.Sprintf("The %s voice is not installed yet. Install it under Extensions → Subnautica PDA Voice.", spec.Label))
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	files := VoiceFilesFor(base, spec)
	loader := s.loader
	if loader == nil {
		loader = LoadSherpaVoice
	}
	v, err := loader(files)
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		v.Close()
		return nil, ErrClosed
	}
	slot.voice = v
	s.resetIdleLocked(spec.Lang, slot)
	s.mu.Unlock()
	return v, nil
}

func (s *Service) touchIdle(lang string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	slot := s.slotLocked(lang)
	if slot.voice != nil {
		s.resetIdleLocked(lang, slot)
	}
}

func (s *Service) resetIdleLocked(lang string, slot *voiceSlot) {
	if slot.idle != nil {
		slot.idle.Stop()
	}
	timeout := s.idleTimeout()
	slot.idle = time.AfterFunc(timeout, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if cur := s.slots[lang]; cur != nil {
			s.unloadLocked(cur)
		}
	})
}

func (s *Service) unloadLocked(slot *voiceSlot) {
	if slot.idle != nil {
		slot.idle.Stop()
		slot.idle = nil
	}
	if slot.voice != nil {
		slot.voice.Close()
		slot.voice = nil
	}
}

// Resume ensures the managed provider account and catalog entries stay in sync
// with voices already installed on disk when the server starts.
func (s *Service) Resume(ctx context.Context) {
	if !s.hasAnyInstalledVoice() {
		return
	}
	if err := s.ensureAccountAndSync(ctx, ""); err != nil {
		s.log().Warn("pdavoice: resume catalog sync failed", "error", err)
	}
}

// Close unloads every loaded voice and cancels idle timers.
func (s *Service) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	for _, slot := range s.slots {
		s.unloadLocked(slot)
	}
}

func (s *Service) ensureAccountAndSync(ctx context.Context, actorID string) error {
	if s.DB == nil {
		return nil
	}
	if !s.managedAccountExists(ctx) {
		ownerID := actorID
		if ownerID == "" {
			ownerID = s.firstAdminID(ctx)
		}
		if ownerID == "" {
			return nil
		}
		_, err := s.DB.W.ExecContext(ctx, `
			INSERT INTO provider_accounts (
				id, user_id, definition_id, slug, label, options_json,
				billing_mode, enabled, status, classification
			) VALUES (?, ?, ?, ?, ?, '{}', 'free_tier', 1, 'healthy', 'free')
			ON CONFLICT(id) DO UPDATE SET enabled = 1, status = 'healthy'`,
			AccountID, ownerID, ProviderDefinitionID, AccountSlug, "Subnautica PDA Voice")
		if err != nil {
			return fmt.Errorf("pdavoice: ensure provider account: %w", err)
		}
	}
	return s.syncAccount(ctx)
}

// accountDeleting hands the shared voice connection to another admin before the
// cascade would take it, and everyone's voices, along with the deleted account.
func (s *Service) accountDeleting(ctx context.Context, userID string) {
	if s.DB == nil {
		return
	}
	if _, err := s.DB.W.ExecContext(ctx, `
		UPDATE provider_accounts SET user_id = heir.id
		FROM (SELECT id FROM users WHERE role = 'admin' AND disabled_at IS NULL AND id <> ?
			ORDER BY created_at, rowid LIMIT 1) AS heir
		WHERE provider_accounts.id = ? AND provider_accounts.user_id = ?`,
		userID, AccountID, userID); err != nil {
		s.log().Warn("pdavoice: hand over the voice connection", "error", err)
	}
}

func (s *Service) syncAccount(ctx context.Context) error {
	if s.SyncCatalog == nil {
		return nil
	}
	return s.SyncCatalog(ctx, AccountID)
}

func (s *Service) firstAdminID(ctx context.Context) string {
	var id string
	err := s.DB.R.QueryRowContext(ctx, `SELECT id FROM users WHERE role = 'admin' ORDER BY created_at, rowid LIMIT 1`).Scan(&id)
	if err == sql.ErrNoRows || err != nil {
		return ""
	}
	return id
}
