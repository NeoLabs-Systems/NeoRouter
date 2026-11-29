package manager

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/cli"
	"github.com/NeoLabs-Systems/neolabs-go/cli/service"
	"github.com/NeoLabs-Systems/neorouter/internal/claudeproxy"
	"github.com/NeoLabs-Systems/neorouter/internal/config"
)

type fakeClaudeService struct {
	t       *testing.T
	paths   config.Paths
	mu      sync.Mutex
	enabled bool
	cancel  context.CancelFunc
	done    chan error
}

func installFakeClaudeService(t *testing.T, s *testSetup) *fakeClaudeService {
	t.Helper()
	paths := s.m.installPaths()
	fake := &fakeClaudeService{t: t, paths: paths}
	s.m.ClaudeServiceFactory = func(p config.Paths) (*service.Manager, error) {
		sm, err := NewClaudeServiceManager(p, s.m.currentBinary(), "/usr/bin:/bin")
		if err != nil {
			return nil, err
		}
		sm.Runner = fake
		sm.PlistPath = config.ClaudeLaunchAgentPlistPath(s.home)
		sm.UnitPath = config.ClaudeSystemdUnitPath(s.home)
		return sm, nil
	}
	t.Cleanup(fake.stop)
	return fake
}

func (f *fakeClaudeService) start() {
	f.stop()
	cfg, err := claudeproxy.Load(f.paths.ClaudeProxyEnvFile, func(string) string { return "" })
	if err != nil {
		f.t.Errorf("load claude config: %v", err)
		return
	}
	proxy, err := claudeproxy.New(claudeproxy.Options{
		Config:     cfg,
		ConfigFile: f.paths.ClaudeProxyEnvFile,
		PIDFile:    f.paths.ClaudeProxyPIDFile,
		Version:    "test",
	})
	if err != nil {
		f.t.Errorf("build claude proxy: %v", err)
		return
	}
	listener, err := net.Listen("tcp", cfg.ListenAddr())
	if err != nil {
		f.t.Errorf("listen claude proxy: %v", err)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- proxy.Serve(ctx, listener) }()

	f.mu.Lock()
	f.cancel = cancel
	f.done = done
	f.mu.Unlock()
}

func (f *fakeClaudeService) stop() {
	f.mu.Lock()
	cancel := f.cancel
	done := f.done
	f.cancel = nil
	f.done = nil
	f.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}
}

func (f *fakeClaudeService) Run(_ string, args ...string) (string, error) {
	switch {
	case slices.Contains(args, "bootstrap"), slices.Contains(args, "load"), slices.Contains(args, "start"), slices.Contains(args, "restart"):
		f.enabled = true
		f.start()
	case slices.Contains(args, "bootout"), slices.Contains(args, "unload"), slices.Contains(args, "stop"):
		f.enabled = false
		f.stop()
	case slices.Contains(args, "list"), slices.Contains(args, "is-active"):
		if !f.enabled {
			return "", errors.New("not running")
		}
		return "active", nil
	}
	return "", nil
}

func (f *fakeClaudeService) Exists(string) bool { return true }

func TestCLIClaudeInstallSyncStatusAndUninstall(t *testing.T) {
	s := newTestSetup(t)
	installFakeClaudeService(t, s)

	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/models" {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"object": "list",
				"data": []any{
					map[string]any{
						"id": "auto", "name": "Auto (Balanced)", "owned_by": "neorouter",
						"neorouter": map[string]any{"auto": true, "keyDefault": true},
					},
					map[string]any{
						"id": "ollama/qwen-coder", "name": "Qwen Coder", "owned_by": "ollama", "supports_tools": true,
					},
					map[string]any{
						"id": "deepseek/deepseek-chat", "name": "DeepSeek Chat", "owned_by": "deepseek", "supports_tools": true,
					},
				},
			})
			return
		}
		http.NotFound(w, r)
	}))
	defer gateway.Close()

	proxyPort := freePortNumber(t)
	out, err := runCLI(t, s, "claude", "install",
		"--url", gateway.URL,
		"--key", "nrt_secret_key",
		"--port", strconv.Itoa(proxyPort),
		"--subagent-model", "auto",
	)
	if err != nil {
		t.Fatalf("claude install: %v\n%s", err, out)
	}
	if !strings.Contains(out, "Claude Code hybrid routing is ready") {
		t.Errorf("install output:\n%s", out)
	}

	settingsPath := filepath.Join(s.home, ".claude", "settings.json")
	configured, pickerCount := claudeproxy.InspectSettings(settingsPath, "http://127.0.0.1:"+strconv.Itoa(proxyPort))
	if !configured || pickerCount != 3 {
		t.Fatalf("InspectSettings = (%v, %d), want (true, 3)", configured, pickerCount)
	}

	// Status reports running proxy without leaking the key.
	out, err = runCLI(t, s, "claude", "status")
	if err != nil {
		t.Fatalf("claude status: %v\n%s", err, out)
	}
	if !strings.Contains(out, "Claude Code proxy is running") {
		t.Errorf("status output:\n%s", out)
	}
	if strings.Contains(out, "nrt_secret_key") {
		t.Fatalf("status leaked secret key:\n%s", out)
	}

	// Sync with explicit --models narrows the picker list cleanly.
	out, err = runCLI(t, s, "claude", "sync", "--models", "auto,ollama/qwen-coder")
	if err != nil {
		t.Fatalf("claude sync: %v\n%s", err, out)
	}
	configured, pickerCount = claudeproxy.InspectSettings(settingsPath, "http://127.0.0.1:"+strconv.Itoa(proxyPort))
	if !configured || pickerCount != 2 {
		t.Errorf("after sync InspectSettings = (%v, %d), want (true, 2)", configured, pickerCount)
	}

	// Doctor checks the configured Claude Code proxy alongside NeoRouter.
	out, err = runCLI(t, s, "doctor")
	if err != nil {
		t.Fatalf("doctor: %v\n%s", err, out)
	}
	if !strings.Contains(out, "Claude Code proxy") || !strings.Contains(out, "Answering at http://127.0.0.1:"+strconv.Itoa(proxyPort)) {
		t.Errorf("doctor output missing Claude Code proxy check:\n%s", out)
	}

	// Backup & restore preserve data/claude-proxy.env automatically.
	if _, err := s.m.migrateDatabase(s.ctx, s.config(t)); err != nil {
		t.Fatalf("migrateDatabase: %v", err)
	}
	if _, err := runCLI(t, s, "backup"); err != nil {
		t.Fatalf("backup: %v", err)
	}
	listOut, err := runCLI(t, s, "backup", "list")
	if err != nil {
		t.Fatalf("backup list: %v", err)
	}
	backupKey := strings.Fields(listOut)[0]

	// Uninstall stops the proxy, removes claude-proxy.env and cleans settings.json.
	out, err = runCLI(t, s, "claude", "uninstall")
	if err != nil {
		t.Fatalf("claude uninstall: %v\n%s", err, out)
	}
	configured, pickerCount = claudeproxy.InspectSettings(settingsPath, "http://127.0.0.1:"+strconv.Itoa(proxyPort))
	if configured || pickerCount != 0 {
		t.Errorf("after uninstall InspectSettings = (%v, %d)", configured, pickerCount)
	}
	if _, statErr := os.Stat(s.m.installPaths().ClaudeProxyEnvFile); !os.IsNotExist(statErr) {
		t.Errorf("claude-proxy.env still exists: %v", statErr)
	}

	// Restoring the backup puts data/claude-proxy.env back intact.
	newFakeService(t, s)
	if _, err := runCLI(t, s, "restore", backupKey); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if _, statErr := os.Stat(s.m.installPaths().ClaudeProxyEnvFile); statErr != nil {
		t.Errorf("restore did not recover claude-proxy.env: %v", statErr)
	}
}

func TestCLIClaudeValidationErrors(t *testing.T) {
	s := newTestSetup(t)
	for _, bad := range [][]string{
		{"claude", "nope"},
		{"claude", "install", "--unknown"},
		{"claude", "install", "--port", "99999", "--key", "nrt_x"},
		{"claude", "install", "--url", "ftp://bad", "--key", "nrt_x"},
		{"claude", "install", "--url", "http://127.0.0.1:4600"},
	} {
		if _, err := runCLI(t, s, bad...); cli.CodeOf(err, "") != "CLI_INPUT" {
			t.Errorf("%v: err = %v, want CLI_INPUT", bad, err)
		}
	}
}
