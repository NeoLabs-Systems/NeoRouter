package teams

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/kit"
)

const summaryJSON = `{"memberOf":null,"members":[{"user":{"id":"u2","username":"ada","displayName":"Ada"},"permissions":["activity.view","keys.view","providers.view","mail.view","routing.view","processing.view"],"joinedAt":"x"}],
"invites":[{"id":"i1","label":"Bob","permissions":["keys.view"],"singleUse":true,"useCount":0,"expiresAt":null,"createdAt":"x","status":"active"}],
"permissions":["activity.view"],"presets":{"view":["activity.view","keys.view","providers.view","mail.view","routing.view","processing.view"],"keys":["keys.view","keys.create"],"full":["activity.view"]}}`

type seen struct {
	method, path string
	body         map[string]any
}

func fakeAPI(calls *[]seen) context.Context {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(data, &body)
		*calls = append(*calls, seen{r.Method, r.URL.Path, body})
		if r.Method == http.MethodPost && r.URL.Path == "/api/v1/teams/invites" {
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"invite":{"id":"i2","label":"Cy","permissions":["keys.view","keys.create"]},"link":"https://x/invite#tok-secret"}`))
			return
		}
		_, _ = w.Write([]byte(summaryJSON))
	})
	return kit.With(context.Background(), handler, httptest.NewRequest(http.MethodGet, "/", nil))
}

func tool(t *testing.T, name string) *agent.Tool {
	r := agent.NewRegistry()
	Register(r)
	found, ok := r.Tool(name)
	if !ok {
		t.Fatalf("no tool %s", name)
	}
	return found
}

func TestGetTeam(t *testing.T) {
	var calls []seen
	result, err := tool(t, "get_team").Run(fakeAPI(&calls), map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	members := result.Data.(map[string]any)["members"].([]map[string]any)
	if len(members) != 1 || members[0]["id"] != "u2" {
		t.Fatalf("members = %+v", members)
	}
	if len(result.UI) != 2 || result.UI[0].Rows[0][1] != "view" {
		t.Fatalf("ui = %+v", result.UI)
	}
}

func TestInviteWithPresetKeepsTheLinkFromTheModel(t *testing.T) {
	var calls []seen
	result, err := tool(t, "create_team_invite").Run(fakeAPI(&calls), map[string]any{"label": "Cy", "preset": "keys", "singleUse": true})
	if err != nil {
		t.Fatal(err)
	}
	last := calls[len(calls)-1]
	if last.method != http.MethodPost || last.path != "/api/v1/teams/invites" {
		t.Fatalf("call = %+v", last)
	}
	if got := last.body["permissions"].([]any); len(got) != 2 || got[1] != "keys.create" {
		t.Fatalf("permissions = %v", got)
	}
	if _, has := last.body["preset"]; has {
		t.Fatal("preset sent to the API")
	}
	data, _ := json.Marshal(result.Data)
	if strings.Contains(string(data), "tok-secret") {
		t.Fatal("the invite link reached the model")
	}
	if result.UI[0].Type != "secret" || !strings.Contains(result.UI[0].Value, "tok-secret") {
		t.Fatalf("ui = %+v", result.UI)
	}
}

func TestSetPermissionsByName(t *testing.T) {
	var calls []seen
	if _, err := tool(t, "set_member_permissions").Run(fakeAPI(&calls), map[string]any{"member": "ada", "permissions": []any{"keys.view"}}); err != nil {
		t.Fatal(err)
	}
	if last := calls[len(calls)-1]; last.method != http.MethodPut || last.path != "/api/v1/teams/members/u2/permissions" {
		t.Fatalf("call = %+v", last)
	}
}
