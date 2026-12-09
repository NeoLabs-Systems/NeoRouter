package assistant

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/agent/host"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/tools"
	"github.com/NeoLabs-Systems/neorouter/internal/routerkeys"
	"github.com/NeoLabs-Systems/neorouter/internal/schema"
	"github.com/NeoLabs-Systems/neorouter/internal/teams"
)

// script is a fake router: each call answers with the next reply and records
// what the model was sent.
type script struct {
	mu      sync.Mutex
	replies []string
	sent    []string
}

func (s *script) complete(_ context.Context, row *routerkeys.Row, body []byte) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sent = append(s.sent, string(body))
	if len(s.replies) == 0 {
		return []byte(`{"choices":[{"message":{"role":"assistant","content":"(no more replies)"},"finish_reason":"stop"}]}`), nil
	}
	reply := s.replies[0]
	s.replies = s.replies[1:]
	return []byte(reply), nil
}

func toolCall(name, args string) string {
	data, _ := json.Marshal(args)
	return `{"choices":[{"message":{"role":"assistant","content":"","tool_calls":[{"id":"c1","type":"function","function":{"name":"` +
		name + `","arguments":` + string(data) + `}}]},"finish_reason":"tool_calls"}]}`
}

func say(text string) string {
	return `{"choices":[{"message":{"role":"assistant","content":"` + text + `"},"finish_reason":"stop"}]}`
}

type rig struct {
	t      *testing.T
	svc    *Service
	keys   *routerkeys.Keys
	model  *script
	mux    *http.ServeMux
	space  *teams.Space
	lastSq int
}

func newRig(t *testing.T, replies ...string) *rig {
	t.Helper()
	ctx := context.Background()
	db, err := dbx.Open(ctx, t.TempDir()+"/test.sqlite3", dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := schema.Ensure(ctx, db.W); err != nil {
		t.Fatal(err)
	}
	if _, err := db.W.Exec(`INSERT INTO users (id, username, email, password_hash, role) VALUES ('u', 'u', 'u@test.local', 'x', 'admin')`); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	keys := routerkeys.New(db)
	keys.Log = log
	keys.Space = func(ctx context.Context) (routerkeys.Space, bool) {
		space, ok := teams.SpaceFromContext(ctx)
		if !ok {
			return routerkeys.Space{}, false
		}
		return routerkeys.Space{OwnerID: space.OwnerID, ActorID: space.ActorID}, true
	}
	t.Cleanup(keys.Reset)
	model := &script{replies: replies}
	r := &rig{t: t, keys: keys, model: model, mux: http.NewServeMux(),
		space: &teams.Space{OwnerID: "u", ActorID: "u", IsOwner: true, Permissions: map[string]bool{"playground.use": true, "keys.host.View": true, "keys.create": true}}}
	keys.Routes(r.mux)
	r.svc = New(Options{DB: db, Keys: keys, Complete: model.complete, Tools: tools.Register, Log: log})
	r.svc.Routes(r.mux)
	r.svc.SetAPI(r)
	return r
}

// ServeHTTP is the API as the session and space middleware leave it.
func (r *rig) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.mux.ServeHTTP(w, req.WithContext(teams.ContextWithSpace(req.Context(), r.space)))
}

func (r *rig) do(method, target, body string) *httptest.ResponseRecorder {
	r.t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// settle polls the events until the run ends.
func (r *rig) settle() host.View {
	r.t.Helper()
	var all host.View
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		w := r.do(http.MethodGet, "/api/v1/assistant/events?after="+itoa(r.lastSq), "")
		var got host.View
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			r.t.Fatalf("events: %d %s", w.Code, w.Body.String())
		}
		all.Events = append(all.Events, got.Events...)
		r.lastSq = got.Seq
		all.Pending, all.Running, all.Seq = got.Pending, got.Running, got.Seq
		if !got.Running {
			return all
		}
	}
	r.t.Fatal("run did not end")
	return all
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

func types(v host.View) string {
	var out []string
	for _, event := range v.Events {
		name := event.Type
		if event.Element != nil {
			name += ":" + event.Element.Type
		}
		out = append(out, name)
	}
	return strings.Join(out, " ")
}

func TestCreateKeyWaitsForApprovalAndShowsTheSecretOnce(t *testing.T) {
	r := newRig(t,
		toolCall("create_key", `{"name":"Cursor","budgetUsd":"5","budgetPeriod":"Monthly"}`),
		say("Done. Paste the key into Cursor."),
	)
	if w := r.do(http.MethodPost, "/api/v1/assistant/messages", `{"text":"Make me an API key for Cursor with 5 dollars a month"}`); w.Code != http.StatusAccepted {
		t.Fatalf("message: %d %s", w.Code, w.Body.String())
	}
	first := r.settle()
	if got := types(first); got != "user approval end" || first.Pending == nil {
		t.Fatalf("events = %q, pending = %v", got, first.Pending)
	}
	if rows := first.Pending.Rows; len(rows) != 3 || rows[1].Label != "Budget (USD)" || rows[2].Value != "monthly" {
		t.Fatalf("approval rows = %+v", rows)
	}
	if keys, _ := r.keys.List("u"); len(keys) != 1 { // only the assistant's own key
		t.Fatalf("keys before approval = %d", len(keys))
	}

	if w := r.do(http.MethodPost, "/api/v1/assistant/approvals/"+first.Pending.ID, `{"approve":true}`); w.Code != http.StatusAccepted {
		t.Fatalf("approve: %d %s", w.Code, w.Body.String())
	}
	second := r.settle()
	if got := types(second); got != "decision tool.start tool.end ui:secret ui:link message end" {
		t.Fatalf("events = %q", got)
	}
	secret := second.Events[3].Element.Value
	if !strings.HasPrefix(secret, "nrt_") {
		t.Fatalf("secret = %q", secret)
	}
	for _, body := range r.model.sent {
		if strings.Contains(body, secret) {
			t.Fatal("the model was sent the key secret")
		}
	}
	if !strings.Contains(r.model.sent[0], `"model":"auto:smart"`) {
		t.Fatalf("model request = %s", r.model.sent[0])
	}

	var again host.View
	_ = json.Unmarshal(r.do(http.MethodGet, "/api/v1/assistant", "").Body.Bytes(), &again)
	for _, event := range again.Events {
		if event.Element != nil && event.Element.Value != "" {
			t.Fatal("the secret was delivered twice")
		}
	}

	rows, err := r.keys.List("u")
	if err != nil || len(rows) != 2 {
		t.Fatalf("keys = %d, %v", len(rows), err)
	}
	system := 0
	for _, row := range rows {
		if row.System != nil {
			system++
			if row.AllowPaid || !row.AllowFree || !row.AllowPlan {
				t.Fatalf("assistant key = %+v, want free and plan only", row)
			}
		}
	}
	if system != 1 {
		t.Fatalf("system keys = %d", system)
	}
}

func TestDeclineAndNewChat(t *testing.T) {
	r := newRig(t, toolCall("create_key", `{"name":"x"}`), say("Okay, I left it."))
	r.do(http.MethodPost, "/api/v1/assistant/messages", `{"text":"new key"}`)
	first := r.settle()
	r.do(http.MethodPost, "/api/v1/assistant/approvals/"+first.Pending.ID, `{"approve":false}`)
	second := r.settle()
	if got := types(second); got != "decision message end" {
		t.Fatalf("events = %q", got)
	}
	if w := r.do(http.MethodPost, "/api/v1/assistant/approvals/"+first.Pending.ID, `{"approve":true}`); w.Code != http.StatusNotFound {
		t.Fatalf("second answer = %d, want 404", w.Code)
	}
	if w := r.do(http.MethodDelete, "/api/v1/assistant", ""); w.Code != http.StatusNoContent {
		t.Fatalf("reset = %d", w.Code)
	}
	var fresh host.View
	_ = json.Unmarshal(r.do(http.MethodGet, "/api/v1/assistant", "").Body.Bytes(), &fresh)
	if len(fresh.Events) != 0 || fresh.Pending != nil {
		t.Fatalf("after reset = %+v", fresh)
	}
}
