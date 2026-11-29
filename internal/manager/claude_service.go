package manager

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/cli"
	"github.com/NeoLabs-Systems/neolabs-go/cli/oauthcli"
	"github.com/NeoLabs-Systems/neolabs-go/cli/service"
	"github.com/NeoLabs-Systems/neorouter/internal/claudeproxy"
	"github.com/NeoLabs-Systems/neorouter/internal/config"
)

func (m *Manager) claudeStart(ctx context.Context) error {
	paths := m.installPaths()
	cfg, err := claudeproxy.Load(paths.ClaudeProxyEnvFile, m.Getenv)
	if err != nil {
		return err
	}
	if err := cfg.ValidateReady(); err != nil {
		return inputError("Claude Code proxy is not configured yet. Run `neorouter claude install --url <url> --key <nrt_...>` first.")
	}
	if m.inContainer() {
		return m.claudeServe(ctx)
	}
	sm, err := m.claudeServiceManager(paths)
	if err != nil {
		return err
	}
	if err := m.UI.RunSteps(true,
		cli.Step{Label: cli.Label{Doing: "Starting Claude Code proxy", Done: "Started Claude Code proxy"}, Run: func() error {
			if !sm.Installed() {
				return sm.Install()
			}
			return sm.Launch()
		}},
		cli.Step{Label: cli.Label{Doing: "Checking proxy is answering", Done: "Proxy is answering"}, Run: func() error {
			return m.waitForClaudeProxy(ctx, cfg.Port, 15*time.Second)
		}},
	); err != nil {
		return err
	}
	m.UI.Blank()
	m.UI.OK("Claude Code proxy is running at " + cfg.ProxyURL())
	m.UI.Blank()
	return nil
}

func (m *Manager) claudeStop(ctx context.Context) error {
	paths := m.installPaths()
	cfg, _ := claudeproxy.Load(paths.ClaudeProxyEnvFile, m.Getenv)
	stopped := m.stopClaudeAndWait(ctx, paths, cfg.Port)
	m.UI.Blank()
	if stopped {
		m.UI.OK("Claude Code proxy stopped")
	} else {
		m.UI.Warn("Claude Code proxy wasn't running")
	}
	m.UI.Blank()
	return nil
}

func (m *Manager) claudeRestart(ctx context.Context) error {
	paths := m.installPaths()
	cfg, err := claudeproxy.Load(paths.ClaudeProxyEnvFile, m.Getenv)
	if err != nil {
		return err
	}
	if err := cfg.ValidateReady(); err != nil {
		return inputError("Claude Code proxy is not configured yet. Run `neorouter claude install --url <url> --key <nrt_...>` first.")
	}
	sm, err := m.claudeServiceManager(paths)
	if err != nil {
		return err
	}
	if err := m.UI.RunSteps(true,
		cli.Step{Label: cli.Label{Doing: "Stopping Claude Code proxy", Done: "Stopped Claude Code proxy"}, Run: func() error {
			m.stopClaudeAndWait(ctx, paths, cfg.Port)
			return nil
		}},
		cli.Step{Label: cli.Label{Doing: "Starting Claude Code proxy", Done: "Started Claude Code proxy"}, Run: func() error {
			if !sm.Installed() {
				return sm.Install()
			}
			return sm.Launch()
		}},
		cli.Step{Label: cli.Label{Doing: "Checking proxy is answering", Done: "Proxy is answering"}, Run: func() error {
			return m.waitForClaudeProxy(ctx, cfg.Port, 15*time.Second)
		}},
	); err != nil {
		return err
	}
	m.UI.Blank()
	m.UI.OK("Claude Code proxy restarted at " + cfg.ProxyURL())
	m.UI.Blank()
	return nil
}

func (m *Manager) claudeServe(ctx context.Context) error {
	paths := m.installPaths()
	if err := paths.Ensure(); err != nil {
		return err
	}
	cfg, err := claudeproxy.Load(paths.ClaudeProxyEnvFile, m.Getenv)
	if err != nil {
		return err
	}
	if err := cfg.ValidateReady(); err != nil {
		return inputError("Claude Code proxy is not configured yet. Run `neorouter claude install --url <url> --key <nrt_...>` first.")
	}
	logLevel := slog.LevelInfo
	if strings.EqualFold(strings.TrimSpace(m.Getenv("NEOROUTER_LOG_LEVEL")), "debug") {
		logLevel = slog.LevelDebug
	}
	log := slog.New(slog.NewTextHandler(m.Err, &slog.HandlerOptions{Level: logLevel}))
	proxy, err := claudeproxy.New(claudeproxy.Options{
		Config:     cfg,
		ConfigFile: paths.ClaudeProxyEnvFile,
		PIDFile:    paths.ClaudeProxyPIDFile,
		Version:    m.versionLabel(),
		Getenv:     m.Getenv,
		Logger:     log,
	})
	if err != nil {
		return err
	}
	return proxy.ListenAndServe(ctx)
}

func (m *Manager) claudeUninstall(ctx context.Context) error {
	paths := m.installPaths()
	cfg, _ := claudeproxy.Load(paths.ClaudeProxyEnvFile, m.Getenv)
	m.stopClaudeAndWait(ctx, paths, cfg.Port)
	if sm, err := m.claudeServiceManager(paths); err == nil {
		sm.Uninstall()
	}
	settingsPath := config.ClaudeSettingsPath(m.Getenv, m.UserHome)
	cleanedSettings, err := claudeproxy.RemoveSettings(settingsPath, cfg.ProxyURL())
	if err != nil {
		return err
	}
	_ = os.Remove(paths.ClaudeProxyEnvFile)
	m.UI.Blank()
	m.UI.OK("Claude Code proxy removed")
	if cleanedSettings {
		m.UI.OK("Restored Claude Code settings in " + settingsPath)
	}
	m.UI.Blank()
	return nil
}

func (m *Manager) claudeServiceManager(paths config.Paths) (*service.Manager, error) {
	if m.ClaudeServiceFactory != nil {
		return m.ClaudeServiceFactory(paths)
	}
	return NewClaudeServiceManager(paths, m.currentBinary(), m.Getenv("PATH"))
}

// NewClaudeServiceManager builds the launchd agent / systemd user unit for the
// local Claude Code hybrid proxy.
func NewClaudeServiceManager(paths config.Paths, binary, currentPath string) (*service.Manager, error) {
	spec := service.Spec{
		Label:       config.ClaudeServiceLabel,
		Name:        config.ClaudeServiceName,
		TaskName:    "NeoRouterClaudeProxy",
		Description: "NeoRouter Claude Code hybrid routing proxy",
		Program:     binary,
		Args:        []string{"claude", "serve"},
		WorkDir:     paths.Home,
		Env: []service.EnvVar{
			{Key: "NEOROUTER_HOME", Value: paths.Home},
			{Key: "PATH", Value: ServicePath(currentPath, binary)},
		},
		EnvFile: paths.ClaudeProxyEnvFile,
		LogDir:  paths.Logs,
		LogName: config.ClaudeServiceName,
		PIDFile: paths.ClaudeProxyPIDFile,
	}
	return service.New(spec, Platform())
}

func (m *Manager) refreshClaudeService(paths config.Paths, binary string) {
	sm, err := m.claudeServiceManager(paths)
	if err != nil || !sm.Installed() {
		return
	}
	sm.Spec.Program = binary
	setSpecEnv(&sm.Spec, "PATH", ServicePath(m.Getenv("PATH"), binary))
	if err := sm.Install(); err != nil {
		m.UI.Warn("Claude Code proxy service could not be refreshed: " + err.Error())
	}
}

func (m *Manager) teardownClaudeOnUninstall(paths config.Paths) {
	if !exists(paths.ClaudeProxyEnvFile) {
		if sm, err := m.claudeServiceManager(paths); err == nil && sm.Installed() {
			sm.Stop()
			sm.Uninstall()
		}
		return
	}
	cfg, _ := claudeproxy.Load(paths.ClaudeProxyEnvFile, m.Getenv)
	m.stopClaudeAndWait(context.Background(), paths, cfg.Port)
	if sm, err := m.claudeServiceManager(paths); err == nil {
		sm.Uninstall()
	}
	settingsPath := config.ClaudeSettingsPath(m.Getenv, m.UserHome)
	_, _ = claudeproxy.RemoveSettings(settingsPath, cfg.ProxyURL())
}

func (m *Manager) stopClaudeAndWait(ctx context.Context, paths config.Paths, port int) bool {
	stopped := false
	if sm, err := m.claudeServiceManager(paths); err == nil {
		if sm.Installed() {
			stopped = true
		}
		sm.Stop()
	}
	if stopPIDFile(paths.ClaudeProxyPIDFile) {
		stopped = true
	}
	if port <= 0 {
		port = claudeproxy.DefaultPort
	}
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) && cli.PortOpen(port) {
		select {
		case <-ctx.Done():
			return stopped
		case <-time.After(150 * time.Millisecond):
		}
	}
	return stopped
}

func stopPIDFile(pidFile string) bool {
	raw, err := os.ReadFile(pidFile)
	if err != nil {
		return false
	}
	if pid, err := strconv.Atoi(strings.TrimSpace(string(raw))); err == nil && pid > 0 && pid != os.Getpid() {
		if process, ferr := os.FindProcess(pid); ferr == nil {
			_ = process.Signal(syscall.SIGTERM)
			waitGone(process, 5*time.Second)
		}
	}
	_ = os.Remove(pidFile)
	return true
}

func (m *Manager) waitForClaudeProxy(ctx context.Context, port int, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if cli.PortOpen(port) {
			if _, ok := fetchClaudeHealth(ctx, port); ok {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}
	return cli.Errorf("SERVER_NOT_READY", "Claude Code proxy did not become reachable on 127.0.0.1:%d.", port)
}

func fetchClaudeHealth(ctx context.Context, port int) (claudeproxy.HealthSnapshot, bool) {
	if port <= 0 {
		port = claudeproxy.DefaultPort
	}
	client := &http.Client{Timeout: 2 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/health", port), nil)
	if err != nil {
		return claudeproxy.HealthSnapshot{}, false
	}
	resp, err := client.Do(req)
	if err != nil {
		return claudeproxy.HealthSnapshot{}, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return claudeproxy.HealthSnapshot{}, false
	}
	var out claudeproxy.HealthSnapshot
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return claudeproxy.HealthSnapshot{}, false
	}
	return out, out.Status == "ok" && out.Process == "claude-proxy"
}

func (m *Manager) claudeCatalogClient() *http.Client {
	return &http.Client{Timeout: 8 * time.Second}
}

// authorizeClaudeDevice obtains a scoped NeoRouter key interactively through
// NeoRouter's RFC 8628 device flow when --key was omitted on a terminal.
func (m *Manager) authorizeClaudeDevice(ctx context.Context, gatewayURL string) (string, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	data, status, err := oauthcli.PostJSON(ctx, client, gatewayURL+"/oauth/device/code", nil, map[string]any{
		"client_id":   "neorouter-claude-proxy",
		"client_name": "Claude Code (Hybrid)",
		"scope":       "chat",
	})
	if err != nil || status != http.StatusOK {
		return "", errors.New("could not start device authorization with " + gatewayURL + "; pass --key <nrt_...> instead")
	}
	deviceCode := oauthcli.Str(data, "device_code")
	userCode := oauthcli.Str(data, "user_code")
	verifyURL := oauthcli.Str(data, "verification_uri_complete")
	if verifyURL == "" {
		verifyURL = oauthcli.Str(data, "verification_uri")
	}
	if deviceCode == "" || verifyURL == "" {
		return "", errors.New("gateway returned incomplete device authorization; pass --key <nrt_...> instead")
	}
	interval := 5 * time.Second
	if rawInt, ok := data["interval"].(float64); ok && rawInt > 0 {
		interval = time.Duration(rawInt) * time.Second
	}

	m.UI.Blank()
	m.UI.Info("Approve Claude Code (Hybrid) in your browser:")
	m.UI.Print("  " + m.UI.Accent(verifyURL))
	if userCode != "" {
		m.UI.Print("  " + m.UI.Muted("Code: ") + m.UI.Bold(userCode))
	}
	_ = openInBrowser(verifyURL)

	var issuedKey string
	err = oauthcli.PollDevice(ctx, client, gatewayURL+"/oauth/token", func() any {
		return map[string]any{
			"grant_type":  "urn:ietf:params:oauth:grant-type:device_code",
			"device_code": deviceCode,
			"client_id":   "neorouter-claude-proxy",
		}
	}, interval, 10*time.Minute, func(token map[string]any) bool {
		issuedKey = oauthcli.Str(token, "access_token")
		return issuedKey != ""
	})
	if err != nil {
		return "", err
	}
	if issuedKey == "" {
		return "", errors.New("no API key received from authorization")
	}
	return issuedKey, nil
}

func splitCommaList(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
