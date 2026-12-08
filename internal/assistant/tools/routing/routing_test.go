package routing

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/kit"
)

// fakeAPI answers the routing and accounts routes with canned JSON and records
// what was sent.
type fakeAPI struct {
	mux  *http.ServeMux
	sent map[string]map[string]any
}

func newFakeAPI() *fakeAPI {
	f := &fakeAPI{mux: http.NewServeMux(), sent: map[string]map[string]any{}}
	reply := func(pattern, body string, status int) {
		f.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			if r.Body != nil {
				var got map[string]any
				if data, _ := io.ReadAll(r.Body); len(data) > 0 {
					_ = json.Unmarshal(data, &got)
				}
				f.sent[pattern] = got
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_, _ = io.WriteString(w, body)
		})
	}
	reply("GET /api/v1/routing/groups", `{"groups":[{"id":"g1","name":"coding","accounts":["a1"],"models":["groq/*"],"profile":"smart","minIntelligence":null,"fallback":null,"plans":[{"accountId":"a1","name":"Claude Pro","usedShare":0.4,"resetAt":null}]}]}`, 200)
	reply("POST /api/v1/routing/groups", `{"group":{"id":"g2","name":"cheap","accounts":["a1"],"models":[],"profile":null,"minIntelligence":null,"fallback":null}}`, 201)
	reply("PUT /api/v1/routing/groups/{id}", `{"group":{"id":"g1","name":"coding","accounts":["a1"],"models":["groq/*"],"profile":"fast","minIntelligence":null,"fallback":null}}`, 200)
	reply("GET /api/v1/providers/accounts", `{"accounts":[{"id":"a1","label":"My Groq","providerName":"Groq","billingMode":"free_tier","enabled":true,"status":"ok"}]}`, 200)
	reply("GET /api/v1/routing/profiles", `{"profiles":[{"id":"smart","slug":"smart","name":"Smartest","preset":true,"weights":{"intelligence":0.6,"speed":0.05,"reliability":0.3,"cost":0.05},"constraints":{}},{"id":"custom_1","slug":"cheap","name":"Cheap","preset":false,"weights":{"intelligence":0.2,"speed":0.2,"reliability":0.2,"cost":0.4},"constraints":{"adaptive":true,"exploration":0.08,"includeProviders":[],"excludeProviders":["openai"],"excludeModels":[]}}]}`, 200)
	reply("PATCH /api/v1/routing/profiles/{id}", `{"profile":{"id":"custom_1","slug":"cheap","name":"Cheap","weights":{"intelligence":0.2,"speed":0.5,"reliability":0.2,"cost":0.4},"constraints":{}}}`, 200)
	return f
}

func (f *fakeAPI) ctx() context.Context {
	return kit.With(context.Background(), f.mux, httptest.NewRequest(http.MethodGet, "/", nil))
}

func tool(t *testing.T, name string) *agent.Tool {
	t.Helper()
	r := agent.NewRegistry()
	Register(r)
	found, ok := r.Tool(name)
	if !ok {
		t.Fatalf("no tool %s", name)
	}
	return found
}

func TestListGroupsIsCompactAndHasATable(t *testing.T) {
	api := newFakeAPI()
	result, err := tool(t, "list_routing_groups").Run(api.ctx(), nil)
	if err != nil {
		t.Fatal(err)
	}
	data := result.Data.([]map[string]any)
	if len(data) != 1 || data[0]["name"] != "coding" || data[0]["fallback"] != nil {
		t.Fatalf("data = %+v", data)
	}
	if _, has := data[0]["minIntelligence"]; has {
		t.Fatal("nulls should be dropped")
	}
	if plans := data[0]["plans"].([]map[string]any); plans[0]["used"] != "40%" {
		t.Fatalf("plans = %+v", plans)
	}
	if len(result.UI) != 1 || result.UI[0].Type != "table" || result.UI[0].Rows[0][2] != "smart" {
		t.Fatalf("ui = %+v", result.UI)
	}
}

func TestCreateGroupResolvesAccountLabels(t *testing.T) {
	api := newFakeAPI()
	g := tool(t, "create_routing_group")
	if !g.Write || g.Confirm == nil {
		t.Fatal("create must wait for approval")
	}
	result, err := g.Run(api.ctx(), map[string]any{"name": "cheap", "accounts": []any{"my groq"}})
	if err != nil {
		t.Fatal(err)
	}
	sent := api.sent["POST /api/v1/routing/groups"]
	if accounts := sent["accounts"].([]any); len(accounts) != 1 || accounts[0] != "a1" {
		t.Fatalf("sent = %+v", sent)
	}
	if models := sent["models"].([]any); len(models) != 0 {
		t.Fatalf("models = %+v", models)
	}
	if result.UI[1].Target != "groups" {
		t.Fatalf("ui = %+v", result.UI)
	}
}

func TestUpdateGroupKeepsWhatItDoesNotChange(t *testing.T) {
	api := newFakeAPI()
	if _, err := tool(t, "update_routing_group").Run(api.ctx(), map[string]any{"group": "coding", "profile": "fast"}); err != nil {
		t.Fatal(err)
	}
	sent := api.sent["PUT /api/v1/routing/groups/{id}"]
	if sent["name"] != "coding" || sent["profile"] != "fast" || len(sent["models"].([]any)) != 1 {
		t.Fatalf("sent = %+v", sent)
	}
	if _, has := sent["plans"]; has {
		t.Fatal("plans are not a setting")
	}
}

func TestUpdateStyleMergesWeightsAndRefusesPresets(t *testing.T) {
	api := newFakeAPI()
	update := tool(t, "update_routing_style")
	if _, err := update.Run(api.ctx(), map[string]any{"style": "Cheap", "speed": 0.5}); err != nil {
		t.Fatal(err)
	}
	sent := api.sent["PATCH /api/v1/routing/profiles/{id}"]
	weights := sent["weights"].(map[string]any)
	if weights["speed"] != 0.5 || weights["cost"] != 0.4 {
		t.Fatalf("weights = %+v", weights)
	}
	if _, has := sent["constraints"]; has {
		t.Fatal("limits were not changed, so none should be sent")
	}
	if _, err := update.Run(api.ctx(), map[string]any{"style": "smart", "speed": 1.0}); err == nil {
		t.Fatal("a built-in style must not change")
	}
	if _, err := update.Run(api.ctx(), map[string]any{"style": "custom_1", "kindFree": 1.0}); err != nil {
		t.Fatal(err)
	}
	sent = api.sent["PATCH /api/v1/routing/profiles/{id}"]
	constraints := sent["constraints"].(map[string]any)
	if kinds := constraints["kinds"].(map[string]any); kinds["free"] != 1.0 || kinds["paid"] != 0.0 {
		t.Fatalf("kinds = %+v", kinds)
	}
	if excluded := constraints["excludeProviders"].([]any); len(excluded) != 1 {
		t.Fatalf("existing limits lost: %+v", constraints)
	}
}
