package pools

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

const summaryJSON = `{"pools":[{"id":"p1","name":"Friends","isHost":true,"paused":false,"selfName":"Neo",
"relay":{"offered":true,"viaHost":false,"connected":null},"partners":[{"memberId":"m1","name":"Ada","isHost":false,"linkId":"l1","state":"ok","problem":null,"models":12,"balance":{"state":"even"}}],
"share":{"requestsPerDay":null},"sharedAccountIds":["a1"],"shareKinds":{"a1":["free"]},"invites":[{"id":"i1","expiresAt":"2027-01-01T00:00:00.000Z","createdAt":"x"}]}],
"privacy":{"keepSensitivePrivate":true},"shareable":[{"id":"a1","label":"Groq","definitionId":"groq","enabled":true,"freeModels":5},{"id":"a2","label":"Gemini","definitionId":"google"}],"maxPools":3}`

type seen struct {
	method, path string
	body         map[string]any
}

func fakeAPI(t *testing.T, calls *[]seen) context.Context {
	t.Helper()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(data, &body)
		*calls = append(*calls, seen{r.Method, r.URL.Path, body})
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/pools/p1/invites":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"i2","link":"https://host/pool/join#secret-token","expiresAt":"2027-01-02T00:00:00.000Z"}`))
		default:
			_, _ = w.Write([]byte(summaryJSON))
		}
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

func TestListPools(t *testing.T) {
	var calls []seen
	result, err := tool(t, "list_pools").Run(fakeAPI(t, &calls), map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	data := result.Data.(map[string]any)
	pools := data["pools"].([]map[string]any)
	if len(pools) != 1 || pools[0]["name"] != "Friends" || pools[0]["shared"].([]string)[0] != "Groq" {
		t.Fatalf("data = %+v", data)
	}
	if partner := pools[0]["partners"].([]map[string]any)[0]; partner["balance"] != "even" || partner["linkId"] != nil {
		t.Fatalf("partner = %+v", partner)
	}
	if len(result.UI) != 1 || result.UI[0].Rows[0][2] != "1" {
		t.Fatalf("ui = %+v", result.UI)
	}
}

func TestInviteShowsTheLinkOnlyToTheUser(t *testing.T) {
	var calls []seen
	result, err := tool(t, "create_pool_invite").Run(fakeAPI(t, &calls), map[string]any{"pool": "friends"})
	if err != nil {
		t.Fatal(err)
	}
	if last := calls[len(calls)-1]; last.method != http.MethodPost || last.path != "/api/v1/pools/p1/invites" {
		t.Fatalf("call = %+v", last)
	}
	data, _ := json.Marshal(result.Data)
	if strings.Contains(string(data), "secret-token") {
		t.Fatal("the invite link reached the model")
	}
	if result.UI[0].Type != "secret" || !strings.Contains(result.UI[0].Value, "secret-token") {
		t.Fatalf("ui = %+v", result.UI)
	}
}

func TestUpdateShareResolvesConnectionNames(t *testing.T) {
	var calls []seen
	args := map[string]any{"pool": "p1", "requestsPerDay": float64(500), "reserve": nil,
		"sharedAccountIds": []any{"gemini"}, "shareKinds": map[string]any{"Gemini": []any{"free", "plan"}}}
	if _, err := tool(t, "update_pool_share").Run(fakeAPI(t, &calls), args); err != nil {
		t.Fatal(err)
	}
	last := calls[len(calls)-1]
	if last.method != http.MethodPut || last.path != "/api/v1/pools/p1/share" {
		t.Fatalf("call = %+v", last)
	}
	if _, has := last.body["pool"]; has {
		t.Fatal("pool sent in the body")
	}
	if v, ok := last.body["reserve"]; !ok || v != nil {
		t.Fatalf("reserve = %v, want explicit null", v)
	}
	if ids := last.body["sharedAccountIds"].([]any); ids[0] != "a2" {
		t.Fatalf("ids = %v", ids)
	}
	if kinds := last.body["shareKinds"].(map[string]any); kinds["a2"] == nil {
		t.Fatalf("kinds = %v", kinds)
	}
}

func TestPartnerPauseUsesTheLink(t *testing.T) {
	var calls []seen
	if _, err := tool(t, "set_pool_partner_paused").Run(fakeAPI(t, &calls), map[string]any{"pool": "p1", "partner": "Ada", "paused": true}); err != nil {
		t.Fatal(err)
	}
	if last := calls[len(calls)-1]; last.path != "/api/v1/pools/partners/l1/paused" || last.body["paused"] != true {
		t.Fatalf("call = %+v", last)
	}
}
