package mail

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/kit"
)

const boxes = `{"mailboxes":[{"id":"m1","name":"Work","emailAddress":"me@gmail.com","enabled":true,"lastCheckedAt":"2026-12-01T00:00:00Z","lastError":null,"imapHost":"imap.gmail.com","imapPort":993}]}`

const presets = `{"presets":[{"id":"gmail","name":"Gmail","imapHost":"imap.gmail.com","imapPort":993,"imapSecurity":"tls","smtpHost":"smtp.gmail.com","smtpPort":465,"smtpSecurity":"tls","domains":["gmail.com"],"appPasswordUrl":"https://myaccount.google.com/apppasswords"},{"id":"custom","name":"Other","domains":null}]}`

// fake records every request body so the test can check no password is sent.
func fake(t *testing.T, bodies *[]string) context.Context {
	mux := http.NewServeMux()
	record := func(r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		*bodies = append(*bodies, r.Method+" "+r.URL.Path+" "+string(data))
	}
	mux.HandleFunc("GET /api/v1/mail/mailboxes", func(w http.ResponseWriter, r *http.Request) { record(r); io.WriteString(w, boxes) })
	mux.HandleFunc("GET /api/v1/mail/presets", func(w http.ResponseWriter, r *http.Request) { record(r); io.WriteString(w, presets) })
	mux.HandleFunc("PATCH /api/v1/mail/mailboxes/{id}", func(w http.ResponseWriter, r *http.Request) {
		record(r)
		io.WriteString(w, `{"mailbox":{"id":"m1","name":"Work","smtpPort":587}}`)
	})
	mux.HandleFunc("POST /api/v1/mail/mailboxes", func(w http.ResponseWriter, r *http.Request) {
		record(r)
		t.Error("the assistant must never create a mailbox")
	})
	return kit.With(context.Background(), mux, httptest.NewRequest(http.MethodGet, "/", nil))
}

func run(t *testing.T, ctx context.Context, name string, args map[string]any) agent.Result {
	t.Helper()
	r := agent.NewRegistry()
	Register(r)
	tl, ok := r.Tool(name)
	if !ok {
		t.Fatalf("no tool %s", name)
	}
	res, err := tl.Run(ctx, args)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestNoToolTakesAPassword(t *testing.T) {
	r := agent.NewRegistry()
	Register(r)
	for _, name := range []string{"list_mailboxes", "prepare_mailbox", "update_mailbox", "test_mailbox", "delete_mailbox"} {
		tl, _ := r.Tool(name)
		props := tl.Params["properties"].(map[string]any)
		for prop := range props {
			if strings.Contains(strings.ToLower(prop), "password") {
				t.Fatalf("%s takes %s", name, prop)
			}
		}
	}
}

func TestListPrepareAndUpdate(t *testing.T) {
	var bodies []string
	ctx := fake(t, &bodies)
	res := run(t, ctx, "list_mailboxes", nil)
	if res.Summary != "1 mailboxes" || res.UI[0].Rows[0][2] != "ok" {
		t.Fatalf("list = %+v", res)
	}
	res = run(t, ctx, "prepare_mailbox", map[string]any{"emailAddress": "jo@gmail.com"})
	if res.UI[1].Type != "link" || res.UI[1].Target != "extensions/mail" || res.UI[0].Facts[1].Value != "Gmail" {
		t.Fatalf("prepare = %+v", res.UI)
	}
	res = run(t, ctx, "prepare_mailbox", map[string]any{"emailAddress": "jo@example.org"})
	if res.Summary != "Other" {
		t.Fatalf("unknown domain = %+v", res)
	}
	// conform drops unknown arguments in the loop; the tool itself must not
	// forward one either.
	run(t, ctx, "update_mailbox", map[string]any{"mailbox": "me@gmail.com", "smtpPort": float64(587), "password": "hunter2"})
	last := bodies[len(bodies)-1]
	if !strings.HasPrefix(last, "PATCH /api/v1/mail/mailboxes/m1 ") || !strings.Contains(last, `"smtpPort":587`) {
		t.Fatalf("patch = %s", last)
	}
	for _, body := range bodies {
		if strings.Contains(body, "password") || strings.Contains(body, "hunter2") {
			t.Fatalf("a password was sent: %s", body)
		}
	}
}
