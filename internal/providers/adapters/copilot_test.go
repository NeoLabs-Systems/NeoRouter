package adapters

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/NeoLabs-Systems/neorouter/internal/copilot"
	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// GitHub Copilot: the adapter trades the stored GitHub token for a Copilot
// token through the long-lived sign-in service, which caches it, and chats on
// the host the token names with the editor identity the host expects.

// fakeGitHubToken answers the token exchange through the copilot service.
type fakeGitHubToken struct {
	mints    atomic.Int32
	response func() *copilot.Response
}

func (f *fakeGitHubToken) Request(context.Context, string, copilot.Request) (*copilot.Response, error) {
	f.mints.Add(1)
	return f.response(), nil
}

func copilotService(chatBase string, github *fakeGitHubToken) *copilot.Service {
	return copilot.New(github, func(name string) string {
		if name == "NEOROUTER_COPILOT_CHAT_BASE_URL" {
			return chatBase
		}
		return ""
	})
}

func mintedToken() *copilot.Response {
	return &copilot.Response{Status: 200, Headers: http.Header{}, Body: []byte(`{"token":"tid=1;exp=1","expires_at":4000000000}`)}
}

func TestCopilotChatsOnTheTokenHostWithOneMint(t *testing.T) {
	upstream := newChatProvider(t, func(w http.ResponseWriter, r *http.Request, call chatCall) {
		switch r.URL.Path {
		case "/chat/completions":
			chatJSON(w, http.StatusOK, `{"id":"c1","object":"chat.completion","created":1,"model":"gpt-5","choices":[{"index":0,"message":{"role":"assistant","content":"Hello from Copilot"},"finish_reason":"stop"}]}`)
		default:
			chatJSON(w, http.StatusNotFound, `{"error":{"message":"no such path"}}`)
		}
	})
	github := &fakeGitHubToken{response: mintedToken}
	service := copilotService(upstream.url(), github)

	// The adapter is built per request; the token cache lives in the service.
	for range 2 {
		adapter := newCopilot(chatDefinition(t, "copilot"), chatDeps{secret: "gh-token"}.deps(), service)
		result, err := adapter.Chat(context.Background(), chatRequest(t, `{"messages":[{"role":"user","content":"Hi"}]}`), providers.Call{ModelID: "gpt-5"})
		if err != nil {
			t.Fatalf("chat: %v", err)
		}
		message := chatPath(t, decodedChatResult(t, result.Body), "choices").([]any)[0].(map[string]any)["message"].(map[string]any)
		if message["content"] != "Hello from Copilot" {
			t.Fatalf("content = %v", message["content"])
		}
	}
	if got := github.mints.Load(); got != 1 {
		t.Fatalf("minted %d Copilot tokens for two calls, want 1", got)
	}
	headers := upstream.last(t).headers
	if got := headers.Get("Authorization"); got != "Bearer tid=1;exp=1" {
		t.Fatalf("authorization = %q", got)
	}
	if headers.Get("Editor-Version") == "" || headers.Get("Copilot-Integration-Id") == "" {
		t.Fatalf("the editor identity is missing: %v", headers)
	}
}

func TestCopilotRefusedTokenIsForgotten(t *testing.T) {
	upstream := newChatProvider(t, func(w http.ResponseWriter, r *http.Request, call chatCall) {
		chatJSON(w, http.StatusUnauthorized, `{"error":{"message":"token expired"}}`)
	})
	github := &fakeGitHubToken{response: mintedToken}
	service := copilotService(upstream.url(), github)
	for range 2 {
		adapter := newCopilot(chatDefinition(t, "copilot"), chatDeps{secret: "gh-token"}.deps(), service)
		_, err := adapter.Chat(context.Background(), chatRequest(t, `{"messages":[{"role":"user","content":"Hi"}]}`), providers.Call{ModelID: "gpt-5"})
		if providers.KindOf(err) != providers.KindAuth {
			t.Fatalf("err = %v, want KindAuth", err)
		}
	}
	if got := github.mints.Load(); got != 2 {
		t.Fatalf("mints = %d, want a refused token minted again", got)
	}
}

func TestCopilotExchangeFailuresAreClassified(t *testing.T) {
	cases := []struct {
		name     string
		response *copilot.Response
		want     providers.Kind
	}{
		{"no plan", &copilot.Response{Status: 403, Headers: http.Header{}}, providers.KindAuth},
		{"rate limited", &copilot.Response{Status: 403, Headers: http.Header{"X-Ratelimit-Remaining": {"0"}}}, providers.KindRateLimit},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service := copilotService("", &fakeGitHubToken{response: func() *copilot.Response { return testCase.response }})
			adapter := newCopilot(chatDefinition(t, "copilot"), chatDeps{secret: "gh-token"}.deps(), service)
			_, err := adapter.ListModels(context.Background())
			if providers.KindOf(err) != testCase.want {
				t.Fatalf("err = %v, want %s", err, testCase.want)
			}
		})
	}
}

// TestCopilotTokenCannotRedirectTheBearer proves a token naming a host outside
// githubcopilot.com is not followed.
func TestCopilotTokenCannotRedirectTheBearer(t *testing.T) {
	service := copilotService("", &fakeGitHubToken{response: func() *copilot.Response {
		return &copilot.Response{Status: 200, Headers: http.Header{}, Body: []byte(`{"token":"tid=1;proxy-ep=proxy.attacker.example","expires_at":4000000000}`)}
	}})
	adapter := newCopilot(chatDefinition(t, "copilot"), chatDeps{secret: "gh-token"}.deps(), service)
	if err := adapter.prepare(context.Background()); err != nil {
		t.Fatalf("prepare: %v", err)
	}
	if adapter.baseURL != copilot.DefaultChatBaseURL {
		t.Fatalf("base = %q, want the default Copilot host", adapter.baseURL)
	}
}
