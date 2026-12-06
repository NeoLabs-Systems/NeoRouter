package claudeproxy

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	maxProxyBodyBytes     = 32 << 20
	upstreamDialTimeout   = 15 * time.Second
	upstreamModelTimeout  = 3 * time.Second
	gracefulShutdownWait  = 10 * time.Second
	readHeaderTimeoutWait = 30 * time.Second
)

// Options configures a Proxy instance.
type Options struct {
	Config     Config
	ConfigFile string
	PIDFile    string
	Version    string
	Getenv     func(string) string
	Logger     *slog.Logger
	Transport  http.RoundTripper
	Now        func() time.Time
}

// HealthSnapshot is the secret-free JSON status returned by GET /health.
type HealthSnapshot struct {
	Status            string `json:"status"`
	Process           string `json:"process"`
	Version           string `json:"version"`
	Port              int    `json:"port"`
	GatewayURL        string `json:"gatewayUrl"`
	AnthropicRequests int64  `json:"anthropicRequests"`
	NeoRouterRequests int64  `json:"neorouterRequests"`
	SanitizedRequests int64  `json:"sanitizedRequests"`
	Errors            int64  `json:"errors"`
	ModelsCached      int    `json:"modelsCached"`
}

// Proxy is the local loopback HTTP router between Claude Code, Anthropic and
// a NeoRouter gateway.
type Proxy struct {
	mu         sync.RWMutex
	cfg        Config
	configFile string
	pidFile    string
	version    string
	getenv     func(string) string
	log        *slog.Logger
	now        func() time.Time

	proxyClient   *http.Client
	catalogClient *http.Client
	catalog       catalogCache

	anthropicCount atomic.Int64
	neorouterCount atomic.Int64
	sanitizedCount atomic.Int64
	errorCount     atomic.Int64
}

// New constructs and validates a Proxy.
func New(opts Options) (*Proxy, error) {
	cfg, err := normalizeConfig(opts.Config)
	if err != nil {
		return nil, err
	}
	if err := cfg.ValidateReady(); err != nil {
		return nil, err
	}
	log := opts.Logger
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	getenv := opts.Getenv
	if getenv == nil {
		getenv = os.Getenv
	}
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	rt := opts.Transport
	if rt == nil {
		rt = &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			DialContext: (&net.Dialer{
				Timeout:   upstreamDialTimeout,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			ForceAttemptHTTP2:     true,
			DisableCompression:    true,
			MaxIdleConns:          64,
			MaxIdleConnsPerHost:   16,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: time.Second,
		}
	}
	return &Proxy{
		cfg:           cfg,
		configFile:    opts.ConfigFile,
		pidFile:       opts.PIDFile,
		version:       opts.Version,
		getenv:        getenv,
		log:           log,
		now:           now,
		proxyClient:   &http.Client{Transport: rt},
		catalogClient: &http.Client{Transport: rt, Timeout: catalogFetchTimeout},
	}, nil
}

// Config returns the active configuration snapshot.
func (p *Proxy) Config() Config {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.cfg
}

// Reload re-reads ConfigFile without dropping active connections.
func (p *Proxy) Reload() error {
	if strings.TrimSpace(p.configFile) == "" {
		return nil
	}
	next, err := Load(p.configFile, p.getenv)
	if err != nil {
		return err
	}
	if err := next.ValidateReady(); err != nil {
		return err
	}
	p.mu.Lock()
	next.Port = p.cfg.Port
	p.cfg = next
	p.mu.Unlock()
	p.catalog.invalidate()
	p.log.Info("claude proxy reloaded", "gateway", next.GatewayURL)
	return nil
}

// Health returns current proxy counters and non-secret metadata.
func (p *Proxy) Health() HealthSnapshot {
	cfg := p.Config()
	return HealthSnapshot{
		Status:            "ok",
		Process:           "claude-proxy",
		Version:           p.version,
		Port:              cfg.Port,
		GatewayURL:        cfg.GatewayURL,
		AnthropicRequests: p.anthropicCount.Load(),
		NeoRouterRequests: p.neorouterCount.Load(),
		SanitizedRequests: p.sanitizedCount.Load(),
		Errors:            p.errorCount.Load(),
		ModelsCached:      p.catalog.count(),
	}
}

// ListenAndServe binds 127.0.0.1:<port> and serves until ctx is cancelled.
func (p *Proxy) ListenAndServe(ctx context.Context) error {
	addr := p.Config().ListenAddr()
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("claudeproxy: invalid listen address %q: %w", addr, err)
	}
	ip, err := netip.ParseAddr(host)
	if err != nil || !ip.IsLoopback() {
		return fmt.Errorf("claudeproxy: refusing non-loopback listen address %q", addr)
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("claudeproxy: listen %s: %w", addr, err)
	}
	return p.Serve(ctx, listener)
}

// Serve runs the HTTP proxy on listener until ctx is cancelled.
func (p *Proxy) Serve(ctx context.Context, listener net.Listener) error {
	if p.pidFile != "" {
		pid := strconv.Itoa(os.Getpid()) + "\n"
		if err := os.WriteFile(p.pidFile, []byte(pid), 0o600); err == nil {
			defer os.Remove(p.pidFile)
		}
	}
	stopReload := watchReloadSignal(ctx, func() {
		if err := p.Reload(); err != nil {
			p.log.Warn("claude proxy reload failed", "error", err)
		}
	})
	defer stopReload()

	srv := &http.Server{
		Handler:           p,
		ReadHeaderTimeout: readHeaderTimeoutWait,
		IdleTimeout:       90 * time.Second,
	}
	errc := make(chan error, 1)
	go func() {
		p.log.Info("Claude Code proxy listening", "addr", listener.Addr().String(), "gateway", p.Config().GatewayURL)
		errc <- srv.Serve(listener)
	}()

	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
		shutCtx, cancel := context.WithTimeout(context.Background(), gracefulShutdownWait)
		defer cancel()
		return srv.Shutdown(shutCtx)
	}
}

// ServeHTTP dispatches incoming Claude Code requests.
func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if isBrowserRequest(r) || !remoteIsLoopback(r.RemoteAddr) {
		writeAnthropicError(w, http.StatusForbidden, "permission_error", "claude-proxy accepts local CLI requests only.")
		return
	}

	path := r.URL.Path
	switch {
	case path == "/health" || path == "/-/health":
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			writeAnthropicError(w, http.StatusMethodNotAllowed, "invalid_request_error", "Method not allowed.")
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, p.Health())
		return

	case r.Method == http.MethodGet && path == "/v1/models":
		p.handleModels(w, r)
		return

	case r.Method == http.MethodGet && strings.HasPrefix(path, "/v1/models/"):
		p.handleSingleModel(w, r, strings.TrimPrefix(path, "/v1/models/"))
		return

	case r.Method == http.MethodPost && (path == "/v1/messages" || path == "/v1/messages/count_tokens"):
		p.handleMessages(w, r)
		return
	}

	p.anthropicCount.Add(1)
	p.forwardStream(w, r, p.Config().AnthropicURL, copyHeadersForAnthropic(r.Header), r.Body, -1)
}

func (p *Proxy) handleModels(w http.ResponseWriter, r *http.Request) {
	cfg := p.Config()
	catalog := p.currentCatalog(r.Context())
	var upstream []AnthropicModelItem
	if hasClientCredentials(r.Header) {
		upstream = p.fetchAnthropicModels(r.Context(), cfg.AnthropicURL, r.Header)
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, BuildAnthropicModelList(cfg, catalog, upstream))
}

func (p *Proxy) handleSingleModel(w http.ResponseWriter, r *http.Request, requested string) {
	cfg := p.Config()
	if cfg.ClassifyModel(requested) == TargetAnthropic {
		p.anthropicCount.Add(1)
		p.forwardStream(w, r, cfg.AnthropicURL, copyHeadersForAnthropic(r.Header), nil, 0)
		return
	}
	catalog := p.currentCatalog(r.Context())
	resolved := ResolveNeoRouterModel(requested, catalog)
	if autoModelRE.MatchString(resolved) || poolModelRE.MatchString(resolved) {
		writeJSON(w, http.StatusOK, AnthropicModelItem{
			Type:        "model",
			ID:          requested,
			DisplayName: requested,
			CreatedAt:   defaultCreatedAtTime,
		})
		return
	}
	for _, entry := range catalog {
		if strings.EqualFold(entry.ID, resolved) || strings.EqualFold(entry.ID, requested) {
			writeJSON(w, http.StatusOK, AnthropicModelItem{
				Type:           "model",
				ID:             requested,
				DisplayName:    entry.Name,
				CreatedAt:      defaultCreatedAtTime,
				MaxInputTokens: entry.ContextLength,
				MaxTokens:      entry.MaxOutput,
			})
			return
		}
	}
	for _, pinned := range cfg.Models {
		if strings.EqualFold(pinned, requested) {
			writeJSON(w, http.StatusOK, AnthropicModelItem{
				Type:        "model",
				ID:          requested,
				DisplayName: requested,
				CreatedAt:   defaultCreatedAtTime,
			})
			return
		}
	}
	writeAnthropicError(w, http.StatusNotFound, "not_found_error", fmt.Sprintf("Model %q not found.", requested))
}

func (p *Proxy) handleMessages(w http.ResponseWriter, r *http.Request) {
	reader := http.MaxBytesReader(w, r.Body, maxProxyBodyBytes)
	raw, err := io.ReadAll(reader)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeAnthropicError(w, http.StatusRequestEntityTooLarge, "request_too_large", "Request body exceeds maximum size.")
			return
		}
		p.errorCount.Add(1)
		writeAnthropicError(w, http.StatusBadRequest, "invalid_request_error", "Could not read request body.")
		return
	}

	model, hasThread, parsed := InspectMessagePayload(raw)
	cfg := p.Config()

	if cfg.ClassifyModel(model) == TargetAnthropic {
		sanitized, cleaned := SanitizeForAnthropic(raw)
		if cleaned > 0 {
			p.sanitizedCount.Add(1)
		}
		p.anthropicCount.Add(1)
		headers := copyHeadersForAnthropic(r.Header)
		p.forwardStream(w, r, cfg.AnthropicURL, headers, bytes.NewReader(sanitized), int64(len(sanitized)))
		return
	}

	if hasThread && r.URL.Path == "/v1/messages" {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"type": "error",
			"error": map[string]any{
				"type":    "invalid_request_error",
				"message": "Message Threads is not supported for NeoRouter models; resend with full messages.",
				"details": map[string]any{"error_code": "thread_unsupported_request"},
			},
		})
		return
	}

	resolved := ResolveNeoRouterModel(model, p.currentCatalog(r.Context()))
	outBody := RewritePayloadModel(raw, parsed, resolved)
	headers := copyHeadersForNeoRouter(r.Header, cfg.APIKey)
	p.neorouterCount.Add(1)
	p.forwardStream(w, r, cfg.GatewayURL, headers, bytes.NewReader(outBody), int64(len(outBody)))
}

func (p *Proxy) currentCatalog(ctx context.Context) []CatalogModel {
	now := p.now()
	if cached, ok := p.catalog.get(now); ok {
		return cached
	}
	cfg := p.Config()
	items, err := FetchCatalog(ctx, p.catalogClient, cfg.GatewayURL, cfg.APIKey)
	if err != nil {
		if stale := p.catalog.stale(); len(stale) > 0 {
			return stale
		}
		return nil
	}
	p.catalog.set(items, now)
	return items
}
