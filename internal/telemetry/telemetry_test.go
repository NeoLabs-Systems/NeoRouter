package telemetry

import (
	"context"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	neoanalytics "github.com/NeoLabs-Systems/neolabs-go/telemetry"
	"github.com/NeoLabs-Systems/neolabs-go/telemetry/manifest"
	"github.com/NeoLabs-Systems/neorouter"
	"github.com/NeoLabs-Systems/neorouter/internal/routing"
	"github.com/NeoLabs-Systems/neorouter/internal/schema"
	"github.com/NeoLabs-Systems/neorouter/internal/usage"
)

// sink is a stand-in NeoAnalytics that keeps the batches it receives.
type sink struct {
	mu      sync.Mutex
	batches []neoanalytics.Batch
	got     chan struct{}
}

func newSink(t *testing.T) (*sink, string) {
	t.Helper()
	s := &sink{got: make(chan struct{}, 16)}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var b neoanalytics.Batch
		if err := json.Unmarshal(raw, &b); err != nil {
			t.Errorf("bad batch: %v", err)
		}
		s.mu.Lock()
		s.batches = append(s.batches, b)
		s.mu.Unlock()
		w.WriteHeader(http.StatusAccepted)
		select {
		case s.got <- struct{}{}:
		default:
		}
	}))
	t.Cleanup(srv.Close)
	return s, srv.URL
}

func (s *sink) events() []neoanalytics.Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []neoanalytics.Event
	for _, b := range s.batches {
		out = append(out, b.Events...)
	}
	return out
}

func newClient(t *testing.T, env map[string]string) *neoanalytics.Client {
	t.Helper()
	c, err := New(Options{
		Version: "0.2.2-beta.9",
		DataDir: t.TempDir(),
		Getenv:  func(k string) string { return env[k] },
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

// TestManifestParses: neoanalytics.yaml is valid and declares every event and step
// this package reports, with the kind it is reported as.
func TestManifestParses(t *testing.T) {
	m, err := manifest.Parse(neorouter.Manifest)
	if err != nil {
		t.Fatalf("neoanalytics.yaml: %v", err)
	}
	if m.App != "neorouter" || m.Name != "NeoRouter" {
		t.Fatalf("app = %q %q", m.App, m.Name)
	}
	kinds := map[string]string{
		EventGatewayRequests:   manifest.KindCounter,
		EventRequestDuration:   manifest.KindCounter,
		EventRequestAttempts:   manifest.KindCounter,
		EventProviderAttempts:  manifest.KindCounter,
		EventProviderErrors:    manifest.KindError,
		EventRequestProcessing: manifest.KindCounter,
		EventSetup:             manifest.KindSnapshot,
		EventFeaturesInUse:     manifest.KindSnapshot,
		EventOnboarding:        manifest.KindLifecycle,
	}
	for name, kind := range kinds {
		e, ok := m.Events[name]
		if !ok {
			t.Fatalf("event %s is not declared", name)
		}
		if e.Kind != kind {
			t.Fatalf("event %s is a %s, reported as a %s", name, e.Kind, kind)
		}
		if e.Source != manifest.SourceServer {
			t.Fatalf("event %s may come from a browser", name)
		}
	}
	for _, step := range []string{StepAdminCreated, StepProviderConnected, StepKeyCreated, StepFirstRequest} {
		if err := m.Check(manifest.KindLifecycle, EventOnboarding, map[string]string{"step": step}, false); err != nil {
			t.Fatalf("step %s: %v", step, err)
		}
	}
	// Every routing error class but a client abort is a declared class.
	for _, kind := range []routing.Kind{routing.KindAuth, routing.KindRateLimit, routing.KindQuotaExhausted, routing.KindPayment,
		routing.KindContextLength, routing.KindBadRequest, routing.KindNotFound, routing.KindServer, routing.KindTimeout,
		routing.KindNetwork, routing.KindEmpty, routing.KindInvalidOutput, routing.KindTruncated} {
		if err := m.Check(manifest.KindError, EventProviderErrors, map[string]string{"class": string(kind)}, false); err != nil {
			t.Fatalf("class %s: %v", kind, err)
		}
	}
	if c := newClient(t, map[string]string{"ANALYTICS_ENABLED": "false"}); c.Enabled() {
		t.Fatal("ANALYTICS_ENABLED=false left reporting on")
	}
}

// TestEventNamesInCodeAreDeclared walks the server's source: every Event
// constant handed to a telemetry call is declared in the manifest.
func TestEventNamesInCodeAreDeclared(t *testing.T) {
	m, err := manifest.Parse(neorouter.Manifest)
	if err != nil {
		t.Fatal(err)
	}
	consts := eventConstants(t)
	if len(consts) == 0 {
		t.Fatal("no Event constants found")
	}
	for name, value := range consts {
		if _, ok := m.Events[value]; !ok {
			t.Fatalf("%s = %q is not declared in neoanalytics.yaml", name, value)
		}
	}
	root := filepath.Join("..", "..")
	used := 0
	for _, dir := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				return err
			}
			ast.Inspect(file, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || len(call.Args) == 0 {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				switch sel.Sel.Name {
				case "Count", "Step", "Error", "Snapshot":
				default:
					return true
				}
				name := ""
				switch arg := call.Args[0].(type) {
				case *ast.Ident:
					name = arg.Name
				case *ast.SelectorExpr:
					name = arg.Sel.Name
				case *ast.BasicLit:
					if strings.Contains(path, filepath.Join("internal", "telemetry")) {
						value, _ := strconv.Unquote(arg.Value)
						if _, ok := m.Events[value]; !ok {
							t.Errorf("%s: event %q is not declared", path, value)
						}
					}
					return true
				}
				if !strings.HasPrefix(name, "Event") {
					return true
				}
				value, ok := consts[name]
				if !ok {
					t.Errorf("%s: %s is not an event of internal/telemetry", path, name)
					return true
				}
				used++
				if _, ok := m.Events[value]; !ok {
					t.Errorf("%s: %s = %q is not declared", path, name, value)
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if used == 0 {
		t.Fatal("found no telemetry calls")
	}
}

// eventConstants reads the Event* constants of this package.
func eventConstants(t *testing.T) map[string]string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "telemetry.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		for _, spec := range gen.Specs {
			vs := spec.(*ast.ValueSpec)
			for i, name := range vs.Names {
				if !strings.HasPrefix(name.Name, "Event") || i >= len(vs.Values) {
					continue
				}
				if lit, ok := vs.Values[i].(*ast.BasicLit); ok {
					out[name.Name], _ = strconv.Unquote(lit.Value)
				}
			}
		}
	}
	return out
}

// TestReporterOnlySendsDeclaredValues drives the reporter through every kind
// of request and attempt and checks the client dropped nothing: whatever the
// gateway records maps onto a declared value.
func TestReporterOnlySendsDeclaredValues(t *testing.T) {
	s, endpoint := newSink(t)
	c := newClient(t, map[string]string{"NEOANALYTICS_ENDPOINT": endpoint})
	r := &Reporter{Client: c, Provider: func(id string) string {
		if id == "groq" {
			return "groq"
		}
		return "custom"
	}}
	str := func(v string) *string { return &v }
	num := func(v int64) *int64 { return &v }
	capabilities := []string{"", "chat", "embedding", "image", "speech", "transcription", "moderation", "video", "search", "weather", "live", "rerank"}
	formats := []string{"openai_chat", "anthropic_messages", "openai_responses", "openai", "pcm", "web_search_tool"}
	models := []string{"", "auto", "auto:fast", "auto-free", "auto-plan:best", "auto-paid", "auto-pool", "auto-free-pool:fast", "pool:team", "groq/llama-3.3-70b", "My Secret Model"}
	failures := []usage.Entry{
		{Status: "success", LatencyMS: num(420), Attempts: 1},
		{Status: "success", LatencyMS: num(45_000), Attempts: 3, Stream: true, RedactedCount: 2, KeptPrivate: str("sensitive"), CompressionSavedTokens: 10},
		{Status: "success", ErrorCode: str("client_closed"), Attempts: 2},
		{Status: "error", ErrorCode: str("NO_MODEL_AVAILABLE"), HTTPStatus: num(503), Attempts: 0},
		{Status: "error", ErrorCode: str("TOKEN_LIMIT_REACHED"), HTTPStatus: num(429)},
		{Status: "error", ErrorCode: str("MODEL_NOT_ALLOWED"), HTTPStatus: num(403)},
		{Status: "error", ErrorCode: str("timeout"), HTTPStatus: num(502), Attempts: 7},
		{Status: "error", ErrorCode: str("client_closed"), HTTPStatus: num(499)},
	}
	for _, capability := range capabilities {
		for _, format := range formats {
			for _, model := range models {
				for _, entry := range failures {
					entry.Capability, entry.APIFormat, entry.RequestedModel = capability, format, model
					r.Request(entry)
				}
			}
		}
	}
	for _, kind := range []routing.Kind{"", routing.KindAuth, routing.KindRateLimit, routing.KindQuotaExhausted, routing.KindPayment,
		routing.KindContextLength, routing.KindBadRequest, routing.KindNotFound, routing.KindServer, routing.KindTimeout,
		routing.KindNetwork, routing.KindEmpty, routing.KindInvalidOutput, routing.KindTruncated, routing.KindAborted} {
		r.Attempt(&routing.Entry{DefinitionID: "groq"}, kind)
		r.Attempt(&routing.Entry{DefinitionID: "custom_openai"}, kind)
		r.Attempt(nil, kind)
	}
	if dropped := c.Status().Dropped; len(dropped) != 0 {
		t.Fatalf("dropped events: %v", dropped)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c.Start(ctx)
	waitFor(t, s, func(events []neoanalytics.Event) bool {
		return countOf(events, EventGatewayRequests) > 0
	})
	for _, e := range s.events() {
		for _, v := range e.Props {
			if strings.Contains(strings.ToLower(v), "secret") || strings.Contains(v, "llama") {
				t.Fatalf("a model name left the server: %+v", e)
			}
		}
	}
}

// TestSnapshotsAndOnboarding: the hourly snapshots carry bands read from the
// database, and the steps the database shows are sent once.
func TestSnapshotsAndOnboarding(t *testing.T) {
	ctx := context.Background()
	db, err := dbx.Open(ctx, filepath.Join(t.TempDir(), "neorouter.db"), dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := schema.Ensure(ctx, db.W); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		`INSERT INTO users (id, username, email, password_hash, role) VALUES ('u1', 'admin', 'a@example.com', 'x', 'admin')`,
		`INSERT INTO users (id, username, email, password_hash, role) VALUES ('u2', 'second', 'b@example.com', 'x', 'user')`,
		`INSERT INTO provider_accounts (id, user_id, definition_id, slug, label, billing_mode) VALUES ('a1', 'u1', 'groq', 'groq', 'Groq', 'free_tier')`,
		`INSERT INTO router_keys (id, user_id, name, prefix, key_hash, mode) VALUES ('k1', 'u1', 'Key', 'nr_1', 'h1', 'free_only')`,
		`INSERT INTO router_keys (id, user_id, name, prefix, key_hash, mode) VALUES ('k2', 'u1', 'Key 2', 'nr_2', 'h2', 'both')`,
	} {
		if _, err := db.W.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	s, endpoint := newSink(t)
	c := newClient(t, map[string]string{"NEOANALYTICS_ENDPOINT": endpoint})
	Snapshots(c, db.R, func(context.Context) bool { return true })
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	c.Start(runCtx)
	waitFor(t, s, func(events []neoanalytics.Event) bool {
		return countOf(events, EventSetup) > 0 && countOf(events, EventFeaturesInUse) > 0
	})
	events := s.events()
	for _, e := range events {
		switch e.Name {
		case EventSetup:
			want := neoanalytics.Props{"users": "2-5", "teams": "0", "connections": "1-2", "providers": "1-2", "api_keys": "2-5", "free_only_keys": "1-2"}
			for k, v := range want {
				if e.Props[k] != v {
					t.Fatalf("setup %s = %q, want %q (%v)", k, e.Props[k], v, e.Props)
				}
			}
		case EventFeaturesInUse:
			if e.Props["privacy_filter"] != "true" || e.Props["local_models"] != "false" || e.Props["pools"] != "false" {
				t.Fatalf("features = %v", e.Props)
			}
		}
	}
	steps := map[string]bool{}
	for _, e := range events {
		if e.Name == EventOnboarding {
			steps[e.Props["step"]] = true
		}
	}
	if !steps[StepAdminCreated] || !steps[StepProviderConnected] || !steps[StepKeyCreated] || steps[StepFirstRequest] {
		t.Fatalf("onboarding steps = %v", steps)
	}
	if dropped := c.Status().Dropped; len(dropped) != 0 {
		t.Fatalf("dropped: %v", dropped)
	}
}

func countOf(events []neoanalytics.Event, name string) int {
	n := 0
	for _, e := range events {
		if e.Name == name {
			n++
		}
	}
	return n
}

func waitFor(t *testing.T, s *sink, done func([]neoanalytics.Event) bool) {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for !done(s.events()) {
		select {
		case <-s.got:
		case <-deadline:
			t.Fatalf("NeoAnalytics received %d events, not the expected ones: %+v", len(s.events()), s.events())
		}
	}
}

func TestChannel(t *testing.T) {
	for version, want := range map[string]string{"0.2.2-beta.9": "beta", "1.0.0": "stable", "": "dev", "0.3.0-dev": "dev"} {
		if got := Channel(version); got != want {
			t.Fatalf("Channel(%q) = %q, want %q", version, got, want)
		}
	}
}

func TestModelChoiceNamesPoolScopes(t *testing.T) {
	for model, want := range map[string]string{
		"auto-free-pool":      "auto_free_pool",
		"auto-free-pool:fast": "auto_free_pool",
		"auto-pool":           "auto_pool",
		"auto-pool:smart":     "auto_pool",
	} {
		if got := modelChoice(model); got != want {
			t.Errorf("modelChoice(%q) = %q, want %q", model, got, want)
		}
	}
}
