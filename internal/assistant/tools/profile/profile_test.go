package profile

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

const meBody = `{"user":{"id":"u1","username":"neo","email":"neo@example.org","emailVerified":true,"displayName":"Neo","role":"admin"},
"twoFactor":{"enabled":true,"recoveryCodesRemaining":7},"pendingEmail":null}`

func setup(t *testing.T, patched *string) (context.Context, *agent.Registry) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/auth/me", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, meBody) })
	mux.HandleFunc("GET /api/v1/settings/security-keys", func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, `{"credentials":[{"id":"a"},{"id":"b"}]}`)
	})
	mux.HandleFunc("PATCH /api/v1/auth/profile", func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		*patched = string(data)
		io.WriteString(w, `{"user":{"username":"neo","displayName":"Thomas"}}`)
	})
	r := agent.NewRegistry()
	Register(r)
	return kit.With(context.Background(), mux, httptest.NewRequest(http.MethodGet, "/", nil)), r
}

func TestProfileReadUpdateAndSecurity(t *testing.T) {
	var patched string
	ctx, r := setup(t, &patched)
	get, _ := r.Tool("get_profile")
	res, err := get.Run(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	data := res.Data.(map[string]any)
	if _, leaked := data["id"]; leaked || data["twoFactor"] != true || data["email"] != "neo@example.org" {
		t.Fatalf("profile = %v", data)
	}
	update, _ := r.Tool("update_profile")
	if !update.Write {
		t.Fatal("update must wait for approval")
	}
	if _, err := update.Run(ctx, map[string]any{"displayName": "Thomas"}); err != nil {
		t.Fatal(err)
	}
	if patched != `{"displayName":"Thomas"}` {
		t.Fatalf("patch = %s", patched)
	}
	security, _ := r.Tool("account_security")
	res, err = security.Run(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Data.(map[string]any)["passkeys"] != 2 || res.UI[1].Target != "settings" {
		t.Fatalf("security = %+v", res)
	}
	for _, tl := range []string{"get_profile", "update_profile", "account_security"} {
		tool, _ := r.Tool(tl)
		for prop := range tool.Params["properties"].(map[string]any) {
			if strings.Contains(prop, "assword") || prop == "email" {
				t.Fatalf("%s takes %s", tl, prop)
			}
		}
	}
}
