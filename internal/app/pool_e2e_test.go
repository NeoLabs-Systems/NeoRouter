package app

// End to end: two real NeoRouters (every domain wired as in production), each
// on its own HTTP server and database, form a pool, and one member's request
// runs on the other member's shared connection. The upstream model server is a
// fake OpenAI-compatible endpoint on loopback (a local, free Ollama connection).

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// poolNode is one running NeoRouter on a real HTTP server.
type poolNode struct {
	*signInApp
	server *httptest.Server
	// early is a key secret made before joining, when a test needs one.
	early string
}

// openPoolNode starts a NeoRouter reachable at its own public address.
func openPoolNode(t *testing.T) *poolNode {
	t.Helper()
	var handler atomic.Value
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.Load().(http.Handler).ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	cfg := testConfig(t)
	cfg.PublicURL = server.URL
	cfg.AllowPrivateProviderURLs = true
	a, err := Open(context.Background(), Options{
		StaticConfig: &cfg,
		Version:      "9.9.9",
		Getenv: func(name string) string {
			if name == "ANALYTICS_ENABLED" {
				return "false"
			}
			return ""
		},
	})
	if err != nil {
		t.Fatalf("app.Open: %v", err)
	}
	t.Cleanup(func() { _ = a.Close() })
	node := &poolNode{server: server, signInApp: &signInApp{App: a}}
	handler.Store(node.Handler)
	node.register(t)
	return node
}

// json sends one management call and decodes the answer, failing on an
// unexpected status.
func (n *poolNode) json(t *testing.T, method, target, body string, want int) map[string]any {
	t.Helper()
	response := n.call(t, method, target, body)
	if response.Code != want {
		t.Fatalf("%s %s = %d %s", method, target, response.Code, response.Body.String())
	}
	if response.Body.Len() == 0 {
		return nil
	}
	return decodeJSONBody(t, response)
}

// gateway sends one /v1 request over the node's real HTTP server.
func (n *poolNode) gateway(t *testing.T, method, path, secret, body string) (int, map[string]any) {
	t.Helper()
	request, err := http.NewRequest(method, n.server.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer "+secret)
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer response.Body.Close()
	decoded := map[string]any{}
	_ = json.NewDecoder(response.Body).Decode(&decoded)
	return response.StatusCode, decoded
}

// newKey creates a router key and returns its secret.
func (n *poolNode) newKey(t *testing.T, body string) (string, string) {
	t.Helper()
	created := n.json(t, http.MethodPost, "/api/v1/keys", body, http.StatusCreated)
	secret, _ := created["secret"].(string)
	key, _ := created["key"].(map[string]any)
	id, _ := key["id"].(string)
	if secret == "" || id == "" {
		t.Fatalf("key create carried no secret/id: %v", created)
	}
	return id, secret
}

// fakeModelServer is an OpenAI-compatible upstream with one model.
func fakeModelServer(t *testing.T, calls *atomic.Int64) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/models", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"object": "list", "data": []any{
			map[string]any{"id": "tiny-chat", "object": "model", "owned_by": "test"},
		}})
	})
	mux.HandleFunc("POST /v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		writeJSON(w, http.StatusOK, map[string]any{
			"id": "chatcmpl-1", "object": "chat.completion", "created": time.Now().Unix(), "model": "tiny-chat",
			"choices": []any{map[string]any{"index": 0, "finish_reason": "stop",
				"message": map[string]any{"role": "assistant", "content": "hello from the pool"}}},
			"usage": map[string]any{"prompt_tokens": 3, "completion_tokens": 4, "total_tokens": 7},
		})
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

// poolPair is a host sharing one connection and a member that joined it.
type poolPair struct {
	host, member *poolNode
	poolID       string
	upstream     *atomic.Int64
}

// formPool makes the host share a local connection and the member join.
func formPool(t *testing.T, beforeJoin func(member *poolNode)) *poolPair {
	t.Helper()
	calls := &atomic.Int64{}
	upstream := fakeModelServer(t, calls)
	host := openPoolNode(t)
	member := openPoolNode(t)
	if beforeJoin != nil {
		beforeJoin(member)
	}

	account := host.json(t, http.MethodPost, "/api/v1/providers/accounts",
		`{"definitionId":"ollama","label":"Home GPU","baseUrl":"`+upstream.URL+`/v1"}`, http.StatusCreated)
	accountID, _ := account["account"].(map[string]any)["id"].(string)
	if accountID == "" {
		t.Fatalf("no account id: %v", account)
	}

	created := host.json(t, http.MethodPost, "/api/v1/pools",
		`{"name":"Friends","selfName":"Host","sharedAccountIds":["`+accountID+`"]}`, http.StatusCreated)
	poolID, _ := created["poolId"].(string)
	invite := host.json(t, http.MethodPost, "/api/v1/pools/"+poolID+"/invites", ``, http.StatusCreated)
	link, _ := invite["link"].(string)
	if link == "" {
		t.Fatalf("no invite link: %v", invite)
	}
	joined := member.json(t, http.MethodPost, "/api/v1/pools/join",
		`{"link":"`+link+`","selfName":"Member"}`, http.StatusOK)
	memberPoolID, _ := joined["poolId"].(string)
	return &poolPair{host: host, member: member, poolID: memberPoolID, upstream: calls}
}

// partnerModels waits until the member sees the host's shared models.
func (p *poolPair) partnerModels(t *testing.T) int {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	var last map[string]any
	for time.Now().Before(deadline) {
		last = p.member.json(t, http.MethodGet, "/api/v1/pools", ``, http.StatusOK)
		for _, pool := range anyList(last["pools"]) {
			for _, partner := range anyList(pool.(map[string]any)["partners"]) {
				view := partner.(map[string]any)
				if models, _ := view["models"].(float64); models > 0 && view["state"] == "online" {
					return int(models)
				}
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	encoded, _ := json.MarshalIndent(last, "", "  ")
	t.Fatalf("the member never saw the host's models:\n%s", encoded)
	return 0
}

func anyList(value any) []any {
	list, _ := value.([]any)
	return list
}

const poolChat = `{"model":"auto","messages":[{"role":"user","content":"hi"}]}`

// A key made after joining a pool reaches the partner's shared connection.
func TestPoolMemberUsesPartnerCapacity(t *testing.T) {
	pair := formPool(t, nil)
	pair.partnerModels(t)

	_, secret := pair.member.newKey(t, `{"name":"Laptop","poolAccess":"pool"}`)
	status, body := pair.member.gateway(t, http.MethodPost, "/v1/chat/completions", secret, poolChat)
	if status != http.StatusOK {
		t.Fatalf("pool request = %d %v", status, body)
	}
	if pair.upstream.Load() != 1 {
		t.Fatalf("upstream calls = %d, want 1", pair.upstream.Load())
	}
}

// A key that existed before joining a pool, and one created later without
// choosing, both reach the pool: joining a pool is the opt-in.
func TestPoolReachableFromExistingAndDefaultKeys(t *testing.T) {
	pair := formPool(t, func(member *poolNode) {
		_, early := member.newKey(t, `{"name":"Before joining"}`)
		member.early = early
	})
	pair.partnerModels(t)

	_, later := pair.member.newKey(t, `{"name":"Default"}`)
	for name, secret := range map[string]string{"existing": pair.member.early, "default": later} {
		status, body := pair.member.gateway(t, http.MethodPost, "/v1/chat/completions", secret, poolChat)
		if status != http.StatusOK {
			t.Fatalf("%s key: pool request = %d %v", name, status, body)
		}
	}
}

// A key set to own connections says why the pool was skipped and how to change
// it; the pool page counts it and switches it on in one step.
func TestPoolOwnOnlyKeyIsExplainedAndSwitchable(t *testing.T) {
	pair := formPool(t, nil)
	pair.partnerModels(t)

	_, secret := pair.member.newKey(t, `{"name":"Private","poolAccess":"own"}`)
	status, body := pair.member.gateway(t, http.MethodPost, "/v1/chat/completions", secret, poolChat)
	if status != http.StatusServiceUnavailable {
		t.Fatalf("own-only key = %d %v, want 503", status, body)
	}
	message, _ := body["error"].(map[string]any)["message"].(string)
	if !strings.Contains(message, "this key uses only your own connections") || !strings.Contains(message, "Use the pool") {
		t.Fatalf("refusal does not explain the pool: %q", message)
	}

	summary := pair.member.json(t, http.MethodGet, "/api/v1/pools", ``, http.StatusOK)
	if count, _ := summary["keysWithoutPool"].(float64); count != 1 {
		t.Fatalf("keysWithoutPool = %v, want 1", summary["keysWithoutPool"])
	}
	switched := pair.member.json(t, http.MethodPost, "/api/v1/pools/keys/use-pool", ``, http.StatusOK)
	if count, _ := switched["keysWithoutPool"].(float64); count != 0 {
		t.Fatalf("after switching keysWithoutPool = %v, want 0", switched["keysWithoutPool"])
	}
	status, body = pair.member.gateway(t, http.MethodPost, "/v1/chat/completions", secret, poolChat)
	if status != http.StatusOK {
		t.Fatalf("switched key = %d %v", status, body)
	}
}
