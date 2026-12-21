// Package app constructs NeoRouter's database, domain services and HTTP handler,
// and is the only place where the domains are wired together. It mirrors the
// shape of the NeoRecall/NeoAgent apps: Options in, Open builds everything,
// Close releases it.
//
// Everything a domain needs from another one arrives here as a narrow interface
// or a func field (CONVERSION_PLAN.md rule 2): the adapter files next to this
// one hold those bridges.
package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neolabs-go/landing"
	"github.com/NeoLabs-Systems/neolabs-go/ssrf"
	"github.com/NeoLabs-Systems/neorouter/internal/backup"
	"github.com/NeoLabs-Systems/neorouter/internal/config"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
	"github.com/NeoLabs-Systems/neorouter/internal/secrets"
)

// Options configure Open. Either StaticConfig or ConfigLoader supplies the
// configuration; the loader is kept for live reloads.
type Options struct {
	ConfigLoader func() (config.Config, error)
	StaticConfig *config.Config
	Getenv       func(string) string
	Logger       *slog.Logger
	HTTPClient   *http.Client
	AppDir       string
	Version      string
}

// App is one running NeoRouter instance: every domain service plus the handler
// that serves them.
type App struct {
	mu     sync.RWMutex
	cfg    config.Config
	loader func() (config.Config, error)

	DB         *dbx.DB
	Log        *slog.Logger
	HTTPClient *http.Client
	Version    string
	Handler    http.Handler

	// cancel ends the background work started at boot (samplers, schedulers,
	// relays); Close calls it before releasing the services.
	cancel   context.CancelFunc
	shutdown func()

	svc services
}

// Open loads the configuration, creates the runtime directories, opens the
// SQLite database, applies the schema, builds every domain and mounts the
// routes.
func Open(ctx context.Context, opts Options) (*App, error) {
	getenv := opts.Getenv
	if getenv == nil {
		getenv = os.Getenv
	}
	log := opts.Logger
	if log == nil {
		log = slog.Default()
	}
	initial, err := loadConfig(opts, getenv)
	if err != nil {
		return nil, err
	}
	if err := initial.Paths.Ensure(); err != nil {
		return nil, err
	}
	// Provider keys are encrypted with this key; refuse to start without it.
	secretKey, err := secrets.EnsureKey(initial.Paths.SecretKey)
	if err != nil {
		return nil, err
	}
	// This is also the Docker upgrade path, so a database that is about to be
	// upgraded (a Node.js one, or an older schema) is saved first.
	db, saved, err := backup.OpenDatabase(ctx, backup.InstallOf(initial.Paths), dbx.Options{BusyTimeout: 10 * time.Second})
	if err != nil {
		return nil, fmt.Errorf("app: prepare schema: %w", err)
	}
	if saved != nil {
		log.Info("Saved a backup before upgrading the database", "path", saved.Path)
	}
	httpClient := opts.HTTPClient
	if httpClient == nil {
		httpClient = ssrf.NewClient(ssrf.Options{Timeout: initial.UpstreamTimeout})
	}
	version := opts.Version
	if version == "" {
		version = config.Version
	}
	if opts.AppDir != "" {
		initial.AppDir = opts.AppDir
		initial.WebDir = config.WebClientDir(opts.AppDir)
		initial.Landing = config.LandingDir(opts.AppDir)
	}

	bootCtx, cancel := context.WithCancel(ctx)
	a := &App{
		cfg:        initial,
		loader:     opts.ConfigLoader,
		DB:         db,
		Log:        log,
		HTTPClient: httpClient,
		Version:    version,
		cancel:     cancel,
	}

	deps := &deps{
		app:        a,
		db:         db,
		log:        log,
		getenv:     getenv,
		version:    version,
		httpClient: httpClient,
		secretKey:  secretKey,
		cfg:        a.Config,
	}
	if err := deps.build(bootCtx); err != nil {
		cancel()
		_ = db.Close()
		return nil, err
	}
	a.svc = deps.services
	a.Handler = deps.handler()
	a.shutdown = deps.shutdown
	// The pool relay answers a relayed partner request through the same handler
	// the HTTP server serves.
	deps.Pools.SetLoopback(a.Handler)
	deps.startReporting(bootCtx)
	return a, nil
}

// buildServices is buildEverything, kept separate so Open stays readable.
func (d *deps) handler() http.Handler {
	cfgFn := d.cfg
	getenv := d.getenv
	inner := http.NewServeMux()
	d.mountHealth(inner)
	d.mountManagement(inner)
	// The assistant's tools call the management API as the signed-in user.
	d.Assistant.SetAPI(inner)
	// Signed-in visitors of / go straight to the web app.
	inner.Handle("/", landing.RedirectSignedIn(d.Auth.SignedIn, d.telemetryPages(httpserver.Static(httpserver.StaticOptions{
		WebDir:     func() string { return cfgFn().WebDir },
		LandingDir: func() string { return cfgFn().Landing },
		WebDevURL:  func() string { return cfgFn().WebDevURL },
	}))))

	// The gateway streams, so it is mounted outside the compression middleware
	// and gets its own body limit.
	root := http.NewServeMux()
	gateway := httpserver.MethodFallback(d.gatewayMux)
	root.Handle("/v1/", gateway)
	root.Handle("/ws/", gateway) // Gemini Live uses the provider's WebSocket paths.
	// Management API requests are counted by feature group (the manifest's
	// features); the paths outside /api/v1/ pass straight through.
	root.Handle("/", httpserver.Gzip(httpserver.MethodFallback(d.telemetry.APIUsage("/api/v1/")(inner))))
	return httpserver.Shell(root, httpserver.ShellOptions{
		Log:          d.log,
		Getenv:       getenv,
		MaxBodyBytes: func() int64 { return cfgFn().MaxBodyBytes },
	})
}

func (d *deps) mountHealth(mux *http.ServeMux) {
	version := d.version
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, healthResponse{Status: "ok", Process: "http", Version: version})
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		httpserver.NotFound(w)
	})
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		var one int
		if err := d.db.R.QueryRowContext(r.Context(), `SELECT 1`).Scan(&one); err != nil {
			d.log.Error("database not ready", "error", err)
			httpserver.WriteError(w, r, d.log, httpserver.New(http.StatusServiceUnavailable, "NOT_READY", "Database is not ready."))
			return
		}
		httpx.WriteJSON(w, http.StatusOK, readyResponse{Status: "ready", Database: true})
	})
	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		httpserver.NotFound(w)
	})
}

func loadConfig(opts Options, getenv func(string) string) (config.Config, error) {
	switch {
	case opts.StaticConfig != nil:
		return *opts.StaticConfig, nil
	case opts.ConfigLoader != nil:
		cfg, err := opts.ConfigLoader()
		if err != nil {
			return config.Config{}, err
		}
		return cfg, nil
	default:
		userHome, err := os.UserHomeDir()
		if err != nil {
			return config.Config{}, fmt.Errorf("app: find home directory: %w", err)
		}
		cwd, err := os.Getwd()
		if err != nil {
			return config.Config{}, fmt.Errorf("app: find working directory: %w", err)
		}
		return config.Load(getenv, userHome, cwd)
	}
}

// Config returns the configuration the app is running with.
func (a *App) Config() config.Config {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.cfg
}

// ReloadConfig re-runs the config loader, if one was supplied.
func (a *App) ReloadConfig() error {
	if a.loader == nil {
		return nil
	}
	next, err := a.loader()
	if err != nil {
		return err
	}
	a.mu.Lock()
	a.cfg = next
	a.mu.Unlock()
	return nil
}

// Close runs the shutdown sequence (scheduler, pools, server) and
// releases the database.
func (a *App) Close() error {
	if a.cancel != nil {
		a.cancel()
	}
	if a.shutdown != nil {
		a.shutdown()
		a.shutdown = nil
	}
	if a.DB != nil {
		return a.DB.Close()
	}
	return nil
}

// executablePath is where the running binary is, for the update runner.
func executablePath() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		return resolved
	}
	return exe
}

type healthResponse struct {
	Status  string `json:"status"`
	Process string `json:"process"`
	Version string `json:"version"`
}

type readyResponse struct {
	Status   string `json:"status"`
	Database bool   `json:"database"`
}
