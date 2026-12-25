package sandbox

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neorouter/internal/mcp"
	"github.com/NeoLabs-Systems/neorouter/internal/providers"
	"github.com/NeoLabs-Systems/neorouter/internal/routerkeys"
	"github.com/NeoLabs-Systems/neorouter/internal/schema"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type fakeSandboxAdapter struct {
	def       providers.Definition
	mu        sync.Mutex
	failStart error
	nextID    int
	created   []string
	deleted   []string
	files     map[string]map[string][]byte
	execCalls []string
}

func (f *fakeSandboxAdapter) Definition() providers.Definition { return f.def }
func (f *fakeSandboxAdapter) Validate(context.Context) (providers.Validation, error) {
	return providers.ValidKey(), nil
}
func (f *fakeSandboxAdapter) ListModels(context.Context) ([]providers.Model, error) { return nil, nil }
func (f *fakeSandboxAdapter) FetchQuota(context.Context) ([]providers.QuotaWindow, error) {
	return nil, nil
}
func (f *fakeSandboxAdapter) Supports(m providers.Capability) bool { return m == providers.CapSandbox }
func (f *fakeSandboxAdapter) TranscribeTranslate() bool            { return true }
func (f *fakeSandboxAdapter) TranscribeTimestamps() bool           { return true }

func (f *fakeSandboxAdapter) CreateSandbox(_ context.Context, req providers.SandboxCreateRequest) (*providers.SandboxInstance, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failStart != nil {
		return nil, f.failStart
	}
	f.nextID++
	id := f.def.ID + "-vm-" + string(rune('0'+f.nextID))
	f.created = append(f.created, id)
	if f.files == nil {
		f.files = map[string]map[string][]byte{}
	}
	f.files[id] = map[string][]byte{}
	return &providers.SandboxInstance{
		UpstreamID: id,
		Status:     StatusRunning,
		VCPUs:      req.VCPUs,
		MemoryMiB:  req.MemoryMiB,
		Image:      req.Image,
	}, nil
}

func (f *fakeSandboxAdapter) GetSandbox(_ context.Context, _ string) (*providers.SandboxStatus, error) {
	return &providers.SandboxStatus{Status: StatusRunning}, nil
}

func (f *fakeSandboxAdapter) Exec(_ context.Context, upstreamID string, req providers.SandboxExecRequest) (*providers.SandboxExecResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.execCalls = append(f.execCalls, upstreamID+":"+req.Command)
	return &providers.SandboxExecResult{ExitCode: 0, Stdout: "ran:" + req.Command, DurationMS: 12}, nil
}

func (f *fakeSandboxAdapter) ReadFile(_ context.Context, upstreamID, path string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	data, ok := f.files[upstreamID][path]
	if !ok {
		return nil, providers.NewError(providers.KindNotFound, "file not found", providers.ErrorOptions{})
	}
	return append([]byte(nil), data...), nil
}

func (f *fakeSandboxAdapter) WriteFile(_ context.Context, upstreamID, path string, data []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.files == nil {
		f.files = map[string]map[string][]byte{}
	}
	if f.files[upstreamID] == nil {
		f.files[upstreamID] = map[string][]byte{}
	}
	f.files[upstreamID][path] = append([]byte(nil), data...)
	return nil
}

func (f *fakeSandboxAdapter) DeleteSandbox(_ context.Context, upstreamID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deleted = append(f.deleted, upstreamID)
	return nil
}

type fakeAccounts struct {
	mu       sync.Mutex
	accounts []AccountInfo
	adapters map[string]providers.Adapter
}

func (a *fakeAccounts) ListSandboxAccounts(_ context.Context, userID string) ([]AccountInfo, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []AccountInfo
	for _, acct := range a.accounts {
		if acct.UserID == userID {
			out = append(out, acct)
		}
	}
	return out, nil
}

func (a *fakeAccounts) Adapter(accountID string) providers.Adapter {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.adapters[accountID]
}

type fakeSettings struct {
	mu   sync.Mutex
	data map[string]json.RawMessage
}

func (s *fakeSettings) GetUser(_ context.Context, userID, key string) (json.RawMessage, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.data[userID+"|"+key]
	return v, ok, nil
}

func (s *fakeSettings) SetUser(_ context.Context, userID, key string, value any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if s.data == nil {
		s.data = map[string]json.RawMessage{}
	}
	s.data[userID+"|"+key] = raw
	return nil
}

type fakeKeyAuth struct {
	mu  sync.Mutex
	row *routerkeys.Row
}

func (a *fakeKeyAuth) Require(next http.Handler) http.Handler { return next }
func (a *fakeKeyAuth) Key(*http.Request) (*routerkeys.Row, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.row, a.row != nil
}
func (a *fakeKeyAuth) set(row *routerkeys.Row) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.row = row
}

type testHarness struct {
	db        *dbx.DB
	svc       *Service
	accounts  *fakeAccounts
	freestyle *fakeSandboxAdapter
	daytona   *fakeSandboxAdapter
	auth      *fakeKeyAuth
	now       time.Time
}

func newHarness(t *testing.T) *testHarness {
	t.Helper()
	db, err := dbx.Open(context.Background(), filepath.Join(t.TempDir(), "sandbox.db"), dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := schema.Ensure(context.Background(), db.W); err != nil {
		t.Fatal(err)
	}
	_, err = db.W.Exec(`INSERT INTO users (id, username, email, password_hash, role) VALUES ('u1', 'ada', 'ada@example.test', 'x', 'admin')`)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range [][3]string{
		{"acc-free", "freestyle", "Freestyle"},
		{"acc-daytona", "daytona", "Daytona"},
	} {
		_, err = db.W.Exec(`INSERT INTO provider_accounts (id, user_id, definition_id, slug, label, billing_mode) VALUES (?, 'u1', ?, ?, ?, 'free_tier')`,
			row[0], row[1], row[1], row[2])
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, key := range []struct {
		id     string
		prefix string
		access any
	}{
		{"k1", "11111111", `{"enabled":true}`},
		{"k2", "22222222", `{"enabled":true}`},
		{"k-off", "33333333", nil},
	} {
		_, err = db.W.Exec(`INSERT INTO router_keys (id, user_id, name, prefix, key_hash, mode, sandbox_access_json) VALUES (?, 'u1', ?, ?, ?, 'both', ?)`,
			key.id, key.id, key.prefix, "hash-"+key.id, key.access)
		if err != nil {
			t.Fatal(err)
		}
	}

	freeDef := providers.Definition{
		ID: "freestyle", Label: "Freestyle", Category: providers.CategorySandbox,
		Billing: providers.Billing{DefaultMode: providers.BillingFreeTier, FreeTierAll: true, Note: "200 vCPU-hours monthly, hard stop."},
		Sandbox: &providers.SandboxSpec{
			Engine:        "freestyle",
			Allowance:     &providers.SandboxAllowance{Metric: "vcpu_hours", Amount: 200, MemoryGiBHours: 400, Period: "monthly", HardStop: true},
			Rates:         providers.SandboxRates{VCPUHourUSD: 0.05, MemoryGiBHourUSD: 0.015, DefaultVCPUs: 2, DefaultMemoryMiB: 2048},
			MaxConcurrent: 10, MaxVCPUs: 4, MaxMemoryMiB: 8192,
		},
	}
	daytonaDef := providers.Definition{
		ID: "daytona", Label: "Daytona", Category: providers.CategorySandbox,
		Billing: providers.Billing{DefaultMode: providers.BillingFreeTier, FreeTierAll: true, Note: "$200 one-time free compute credit."},
		Sandbox: &providers.SandboxSpec{
			Engine:        "daytona",
			Allowance:     &providers.SandboxAllowance{Metric: "credit_usd", Amount: 200, Period: "one_time"},
			Rates:         providers.SandboxRates{VCPUHourUSD: 0.0504, MemoryGiBHourUSD: 0.0162, DefaultVCPUs: 2, DefaultMemoryMiB: 2048},
			MaxConcurrent: 10, MaxVCPUs: 8, MaxMemoryMiB: 16384,
		},
	}

	fsAdapter := &fakeSandboxAdapter{def: freeDef}
	dtAdapter := &fakeSandboxAdapter{def: daytonaDef}
	accts := &fakeAccounts{
		accounts: []AccountInfo{
			{ID: "acc-daytona", UserID: "u1", DefinitionID: "daytona", Slug: "daytona", Label: "Daytona", BillingMode: providers.BillingFreeTier, Enabled: true, Status: "healthy", Definition: daytonaDef},
			{ID: "acc-free", UserID: "u1", DefinitionID: "freestyle", Slug: "freestyle", Label: "Freestyle", BillingMode: providers.BillingFreeTier, Enabled: true, Status: "healthy", Definition: freeDef},
		},
		adapters: map[string]providers.Adapter{
			"acc-free":    fsAdapter,
			"acc-daytona": dtAdapter,
		},
	}
	auth := &fakeKeyAuth{}
	h := &testHarness{
		db:        db,
		accounts:  accts,
		freestyle: fsAdapter,
		daytona:   dtAdapter,
		auth:      auth,
		now:       time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC),
	}
	h.svc = New(Options{
		DB:       db,
		Now:      func() time.Time { return h.now },
		Accounts: accts,
		Settings: &fakeSettings{},
		KeyAuth:  auth,
		KeyName:  func(_ context.Context, keyID string) string { return "key-" + keyID },
		Space: func(*http.Request) (Space, bool) {
			return Space{OwnerID: "u1", ActorID: "u1", IsOwner: true}, true
		},
	})
	return h
}

func enabledKey(id string) *routerkeys.Row {
	raw := `{"enabled":true}`
	return &routerkeys.Row{ID: id, UserID: "u1", Name: "key-" + id, Mode: routerkeys.ModeBoth, AllowFree: true, SandboxAccessJSON: &raw}
}

func TestRoutingPrefersMonthlyFreeThenFallsBackToOneTimeFree(t *testing.T) {
	h := newHarness(t)
	k1 := enabledKey("k1")

	// Even though Daytona is listed first, Freestyle's renewing monthly free
	// allowance must be chosen before Daytona's one-time free credit.
	res, err := h.svc.Start(context.Background(), k1, "req-1", StartInput{})
	if err != nil {
		t.Fatalf("start 1: %v", err)
	}
	if res.Sandbox.Provider != "freestyle" {
		t.Fatalf("provider = %q, want freestyle", res.Sandbox.Provider)
	}

	// Simulate Freestyle startup failure: must fall back to Daytona at start.
	h.freestyle.failStart = errors.New("upstream 503")
	res2, err := h.svc.Start(context.Background(), k1, "req-2", StartInput{})
	if err != nil {
		t.Fatalf("start 2 fallback: %v", err)
	}
	if res2.Sandbox.Provider != "daytona" {
		t.Fatalf("fallback provider = %q, want daytona", res2.Sandbox.Provider)
	}
	if len(res2.Trail) != 2 || res2.Trail[0].Outcome != "failed" || res2.Trail[1].Outcome != "ok" {
		t.Fatalf("unexpected trail: %+v", res2.Trail)
	}
}

func TestStickyAfterStartAndKeyIsolationAndConcurrencyCap(t *testing.T) {
	h := newHarness(t)
	k1 := enabledKey("k1")
	k2 := enabledKey("k2")
	kOff := &routerkeys.Row{ID: "k-off", UserID: "u1", Name: "off", Mode: routerkeys.ModeBoth, AllowFree: true}

	// Disabled key is forbidden.
	if _, err := h.svc.Start(context.Background(), kOff, "", StartInput{}); err == nil {
		t.Fatal("expected forbidden error for key without sandbox access")
	}

	// Lower global max concurrency to 1 and verify second start is rejected.
	one := 1
	if _, err := h.svc.UpdateRules(context.Background(), "u1", RulesPatch{MaxConcurrent: &one}); err != nil {
		t.Fatal(err)
	}
	started, err := h.svc.Start(context.Background(), k1, "", StartInput{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.Start(context.Background(), k2, "", StartInput{}); err == nil {
		t.Fatal("expected concurrency limit error across keys")
	}

	// Key 2 cannot see or exec Key 1's sandbox.
	if list, err := h.svc.ListForKey(context.Background(), k2, false); err != nil || len(list) != 0 {
		t.Fatalf("k2 list = %+v, %v", list, err)
	}
	if _, err := h.svc.Exec(context.Background(), k2, started.Sandbox.ID, providers.SandboxExecRequest{Command: "id"}); err == nil {
		t.Fatal("expected k2 exec on k1 sandbox to fail")
	}

	// Removing the provider account produces 410 Gone instead of falling back.
	delete(h.accounts.adapters, "acc-free")
	if _, err := h.svc.Exec(context.Background(), k1, started.Sandbox.ID, providers.SandboxExecRequest{Command: "id"}); err == nil {
		t.Fatal("expected error when sticky provider account is removed")
	}
}

func TestIdleReaperAndAllowanceAccrual(t *testing.T) {
	h := newHarness(t)
	k1 := enabledKey("k1")

	if _, err := h.svc.Start(context.Background(), k1, "", StartInput{VCPUs: 2, MemoryMiB: 2048, IdleTimeoutSec: 300}); err != nil {
		t.Fatal(err)
	}

	// Advance 2 minutes: still alive, usage accrued (2 vCPUs * 120s = 240 vCPU-sec).
	h.now = h.now.Add(2 * time.Minute)
	if err := h.svc.Reap(context.Background()); err != nil {
		t.Fatal(err)
	}
	overview, err := h.svc.OverviewFor(context.Background(), "u1")
	if err != nil {
		t.Fatal(err)
	}
	if len(overview.Running) != 1 {
		t.Fatalf("running = %d, want 1", len(overview.Running))
	}
	if overview.Running[0].AccruedVCPUHrs <= 0 {
		t.Fatalf("expected positive accrued vcpu hours, got %+v", overview.Running[0])
	}

	// Advance past 5m idle timeout: reaper stops and deletes upstream.
	h.now = h.now.Add(4 * time.Minute)
	if err := h.svc.Reap(context.Background()); err != nil {
		t.Fatal(err)
	}
	overview, err = h.svc.OverviewFor(context.Background(), "u1")
	if err != nil {
		t.Fatal(err)
	}
	if len(overview.Running) != 0 {
		t.Fatalf("running after idle reap = %d, want 0", len(overview.Running))
	}
	if len(h.freestyle.deleted) != 1 {
		t.Fatalf("expected upstream delete call, got %v", h.freestyle.deleted)
	}
}

func TestHTTPRoutesAndSharedMCP(t *testing.T) {
	h := newHarness(t)
	k1 := enabledKey("k1")
	h.auth.set(k1)

	mux := http.NewServeMux()
	h.svc.APIRoutes(mux)
	h.svc.ManageRoutes(mux)
	mcpSvc := mcp.New(nil)
	mcpSvc.KeyAuth = h.auth
	mcpSvc.Register(mcp.ProviderFunc{ProviderName: "sandbox", Fn: h.svc.RegisterMCP})
	mcpSvc.Routes(mux)
	ts := httptest.NewServer(mux)
	defer ts.Close()

	// HTTP: start, write file, read file, exec, stop.
	resp, err := http.Post(ts.URL+"/v1/sandboxes", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	var sbx SandboxView
	_ = json.NewDecoder(resp.Body).Decode(&sbx)
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated || !strings.HasPrefix(sbx.ID, "sbx_") {
		t.Fatalf("POST /v1/sandboxes = %d %+v", resp.StatusCode, sbx)
	}

	putReq, _ := http.NewRequest(http.MethodPut, ts.URL+"/v1/sandboxes/"+sbx.ID+"/files/app/main.py", bytes.NewReader([]byte("print(42)\n")))
	putResp, err := http.DefaultClient.Do(putReq)
	if err != nil {
		t.Fatal(err)
	}
	putResp.Body.Close()
	if putResp.StatusCode != http.StatusOK {
		t.Fatalf("PUT file = %d", putResp.StatusCode)
	}

	getResp, err := http.Get(ts.URL + "/v1/sandboxes/" + sbx.ID + "/files/app/main.py")
	if err != nil {
		t.Fatal(err)
	}
	var gotBuf bytes.Buffer
	_, _ = gotBuf.ReadFrom(getResp.Body)
	getResp.Body.Close()
	if getResp.StatusCode != http.StatusOK || gotBuf.String() != "print(42)\n" {
		t.Fatalf("GET file = %d %q", getResp.StatusCode, gotBuf.String())
	}

	execResp, err := http.Post(ts.URL+"/v1/sandboxes/"+sbx.ID+"/exec", "application/json", strings.NewReader(`{"command":"python main.py"}`))
	if err != nil {
		t.Fatal(err)
	}
	var execOut map[string]any
	_ = json.NewDecoder(execResp.Body).Decode(&execOut)
	execResp.Body.Close()
	if execResp.StatusCode != http.StatusOK || execOut["stdout"] != "ran:python main.py" {
		t.Fatalf("POST exec = %d %+v", execResp.StatusCode, execOut)
	}

	// MCP: verify all 6 sandbox tools are registered and callable.
	client := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(context.Background(), &sdk.StreamableClientTransport{Endpoint: ts.URL + "/v1/mcp"}, nil)
	if err != nil {
		t.Fatalf("mcp connect: %v", err)
	}
	defer session.Close()
	tools, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range tools.Tools {
		names = append(names, tool.Name)
	}
	sort.Strings(names)
	want := "sandbox_exec,sandbox_list,sandbox_read_file,sandbox_start,sandbox_stop,sandbox_write_file"
	if strings.Join(names, ",") != want {
		t.Fatalf("mcp tools = %q, want %q", strings.Join(names, ","), want)
	}

	stopRes, err := session.CallTool(context.Background(), &sdk.CallToolParams{
		Name:      "sandbox_stop",
		Arguments: map[string]any{"sandbox_id": sbx.ID},
	})
	if err != nil || stopRes.IsError {
		t.Fatalf("mcp sandbox_stop = %+v, %v", stopRes, err)
	}
}
