package providers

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

// fake is the management API with canned answers; it records what was called.
type fake struct {
	mux   *http.ServeMux
	calls []string
}

func newFake() *fake {
	f := &fake{mux: http.NewServeMux()}
	f.mux.HandleFunc("GET /api/v1/providers/accounts", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"accounts":[{"id":"a1","label":"Groq","providerName":"Groq","definitionId":"groq","billingMode":"free_tier","status":"healthy","enabled":true,"keyPreview":"gsk_…abcd","models":{"total":12,"free":12,"enabled":12},"privacy":{"score":4}}]}`)
	})
	f.mux.HandleFunc("GET /api/v1/providers/definitions", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"definitions":[
			{"id":"groq","label":"Groq","category":"free","capabilities":["chat"],"billing":{"freeTierAvailable":true}},
			{"id":"cerebras","label":"Cerebras","category":"free","keyUrl":"https://cloud.cerebras.ai","capabilities":["chat"],"billing":{"freeTierAvailable":true,"hasAlwaysFreeModels":true}},
			{"id":"openai","label":"OpenAI","category":"paid","keyUrl":"https://platform.openai.com/api-keys","capabilities":["chat","image"],"billing":{}},
			{"id":"ollama","label":"Ollama","category":"local","keyOptional":true,"capabilities":["chat"],"billing":{"freeTierAvailable":true},"privacy":{"score":10,"source":"local"}},
			{"id":"brave","label":"Brave","category":"search","billing":{}}]}`)
	})
	f.mux.HandleFunc("GET /api/v1/models", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"models":[
			{"ref":7,"id":"groq/llama-70b","modelId":"llama-70b","providerSlug":"groq","isFree":true,"enabled":true,"available":true,"intelligence":40,"privacyScore":4,"contextWindow":131072,"tools":true},
			{"ref":8,"id":"openai/gpt-x","modelId":"gpt-x","providerSlug":"openai","isFree":false,"enabled":true,"available":true,"intelligence":70,"priceIn":2,"priceOut":8,"privacyScore":7}]}`)
	})
	f.mux.HandleFunc("PATCH /api/v1/models/{ref}", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		f.calls = append(f.calls, "PATCH "+r.URL.Path+" "+string(body))
		io.WriteString(w, `{"model":{"ref":7,"id":"groq/llama-70b","enabled":false}}`)
	})
	return f
}

func run(t *testing.T, f *fake, name string, args map[string]any) agent.Result {
	t.Helper()
	r := agent.NewRegistry()
	Register(r)
	tool, ok := r.Tool(name)
	if !ok {
		t.Fatalf("no tool %s", name)
	}
	ctx := kit.With(context.Background(), f.mux, httptest.NewRequest(http.MethodGet, "/", nil))
	result, err := tool.Run(ctx, args)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return result
}

func TestListProvidersHidesCredentials(t *testing.T) {
	result := run(t, newFake(), "list_providers", nil)
	data := result.Data.([]map[string]any)
	if len(data) != 1 || data[0]["privacy"] != 4.0 || data[0]["billing"] != "free_tier" {
		t.Fatalf("data = %+v", data)
	}
	if strings.Contains(kit.Show(data[0]), "gsk_") {
		t.Fatal("key preview leaked")
	}
	if len(result.UI) != 1 || result.UI[0].Type != "table" || result.UI[0].Rows[0][1] != "free" {
		t.Fatalf("ui = %+v", result.UI)
	}
}

func TestRecommendSkipsConnectedAndRanksForTheNeed(t *testing.T) {
	result := run(t, newFake(), "recommend_providers", map[string]any{"need": "free"})
	list := result.Data.(map[string]any)["suggestions"].([]map[string]any)
	if len(list) != 2 || list[0]["id"] != "cerebras" || list[1]["id"] != "ollama" {
		t.Fatalf("suggestions = %+v", list)
	}
	if list[0]["getKey"] != "https://cloud.cerebras.ai" {
		t.Fatalf("getKey = %v", list[0]["getKey"])
	}
	if last := result.UI[len(result.UI)-1]; last.Type != "link" || last.Target != "providers" {
		t.Fatalf("ui = %+v", result.UI)
	}
	private := run(t, newFake(), "recommend_providers", map[string]any{"need": "private"})
	if got := private.Data.(map[string]any)["suggestions"].([]map[string]any); len(got) != 1 || got[0]["id"] != "ollama" {
		t.Fatalf("private = %+v", got)
	}
}

func TestListModelsFiltersAndSorts(t *testing.T) {
	result := run(t, newFake(), "list_models", map[string]any{"minPrivacy": 5.0})
	models := result.Data.(map[string]any)["models"].([]map[string]any)
	if len(models) != 1 || models[0]["id"] != "openai/gpt-x" || models[0]["priceIn"] != 2.0 {
		t.Fatalf("models = %+v", models)
	}
	free := run(t, newFake(), "list_models", map[string]any{"freeOnly": true, "sort": "price"})
	if got := free.Data.(map[string]any)["models"].([]map[string]any); len(got) != 1 || got[0]["id"] != "groq/llama-70b" {
		t.Fatalf("free = %+v", got)
	}
}

func TestSetModelEnabledPatchesByRef(t *testing.T) {
	f := newFake()
	result := run(t, f, "set_model_enabled", map[string]any{"model": "groq/llama-70b", "enabled": false})
	if len(f.calls) != 1 || f.calls[0] != `PATCH /api/v1/models/7 {"enabled":false}` {
		t.Fatalf("calls = %v", f.calls)
	}
	if result.Summary != "groq/llama-70b off" {
		t.Fatalf("summary = %q", result.Summary)
	}
}
