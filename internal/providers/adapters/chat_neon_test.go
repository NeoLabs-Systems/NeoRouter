package adapters

import (
	"context"
	"net/http"
	"testing"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// neonAdapter is a Neon connection whose branch host is the fake upstream.
func neonAdapter(t *testing.T, upstream *chatProvider) *neon {
	t.Helper()
	return newNeon(chatDefinition(t, "neon"), chatDeps{baseURL: upstream.url(), secret: "nt_live_k"}.deps())
}

func TestNeonReachesTheBranchHost(t *testing.T) {
	const host = "br-winter-pond-aptw82ef-api.ai.c-2.us-east-2.aws.neon.tech"
	for _, given := range []string{host, "https://" + host, "https://" + host + "/", " https://" + host + "/v1 "} {
		options := map[string]any{"host": given}
		adapter := newNeon(chatDefinition(t, "neon"), chatDeps{secret: "k", options: options}.deps())
		if got := adapter.url(adapter.chatPath()); got != "https://"+host+"/v1/chat/completions" {
			t.Errorf("%q: chat goes to %s", given, got)
		}
		if options["host"] != given {
			t.Errorf("the account's own options were changed to %v", options["host"])
		}
	}
}

func TestNeonListsOnlyCallableModels(t *testing.T) {
	upstream := newChatProvider(t, func(w http.ResponseWriter, _ *http.Request, _ chatCall) {
		chatJSON(w, 200, `{"data":[
			{"id":"gpt-5-4-mini","name":"GPT-5.4 Mini","enabled":true,"context_length":400000,"dialects":["chat_completions","openai_responses"],
			 "architecture":{"input_modalities":["text","image"],"output_modalities":["text","image"]},"supported_parameters":["tools"],
			 "pricing":{"prompt":"0.00000075","completion":"0.0000045"}},
			{"id":"locked","enabled":false},
			{"id":"gpt-9","enabled":true,"dialects":["openai_responses"]},
			{"id":"gpt-5-3-codex","enabled":true},
			{"id":"gpt-5-5-pro","enabled":true},
			{"id":"kimi-k3-1-pro","enabled":true},
			{"id":"bge-large-en","enabled":true},
			{"id":"typesafeai-jev-1-14-0","enabled":true,"dialects":["systemone"]}]}`)
	})
	models, err := neonAdapter(t, upstream).ListModels(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if path := upstream.last(t).path; path != "/v1/models" {
		t.Errorf("path = %s", path)
	}
	want := []struct {
		id, kind string
	}{
		{"gpt-5-4-mini", providers.KindChat}, {"kimi-k3-1-pro", providers.KindChat},
		{"bge-large-en", providers.KindEmbedding}, {"typesafeai-jev-1-14-0", providers.KindModeration},
	}
	if len(models) != len(want) {
		t.Fatalf("models = %+v", models)
	}
	for i, model := range models {
		if model.ID != want[i].id || model.Kind != want[i].kind || model.Decision != (want[i].kind == providers.KindModeration) {
			t.Errorf("model %d = %s (%s, decision %v), want %+v", i, model.ID, model.Kind, model.Decision, want[i])
		}
	}
	if mini := models[0]; *mini.PriceIn != 0.75 || *mini.PriceOut != 4.5 || *mini.ContextWindow != 400000 || !*mini.Tools || !*mini.Vision {
		t.Errorf("mini = %+v", mini)
	}
}

func TestNeonWithoutCreditsAsksForPayment(t *testing.T) {
	upstream := newChatProvider(t, func(w http.ResponseWriter, _ *http.Request, _ chatCall) {
		chatJSON(w, 200, `{"data":[{"id":"gpt-5-4-mini","enabled":false}]}`)
	})
	if _, err := neonAdapter(t, upstream).ListModels(context.Background()); providers.KindOf(err) != providers.KindPayment {
		t.Fatalf("err = %v, want payment", err)
	}
}

func TestNeonAnswersInPlainText(t *testing.T) {
	const parts = `[{"type":"reasoning","summary":[{"type":"summary_text","text":"Hm."}]},{"type":"text","text":"Hello"}]`
	upstream := newChatProvider(t, func(w http.ResponseWriter, _ *http.Request, call chatCall) {
		if call.body["stream"] == true {
			chatSSE(w, []string{
				`{"id":"c","choices":[{"index":0,"delta":{"content":` + parts + `}}]}`,
				`{"id":"c","choices":[{"index":0,"delta":{"content":" there"}}]}`,
				`{"id":"c","choices":[],"usage":{"total_tokens":3}}`,
			}, true)
			return
		}
		chatJSON(w, 200, `{"id":"c","choices":[{"index":0,"message":{"role":"assistant","content":`+parts+`},"finish_reason":"stop"}]}`)
	})
	adapter := neonAdapter(t, upstream)
	request := chatRequest(t, `{"messages":[{"role":"user","content":"hi"}],"temperature":0.5}`)
	call := providers.Call{ModelID: "claude-opus-5-5"}
	member := func(body map[string]any, name string) map[string]any {
		return body["choices"].([]any)[0].(map[string]any)[name].(map[string]any)
	}

	result, err := adapter.Chat(context.Background(), request, call)
	if err != nil {
		t.Fatal(err)
	}
	if message := member(decodedChatResult(t, result.Body), "message"); message["content"] != "Hello" || message["reasoning_content"] != "Hm." {
		t.Errorf("message = %v", message)
	}
	if upstream.last(t).body["temperature"] != 0.5 {
		t.Error("temperature was dropped for a model Neon does not document as refusing it")
	}

	chunks := chatChunks(t, adapter.Stream(context.Background(), request, call))
	if len(chunks) != 3 {
		t.Fatalf("chunks = %v", chunks)
	}
	if delta := member(chunks[0], "delta"); delta["content"] != "Hello" || delta["reasoning_content"] != "Hm." {
		t.Errorf("delta = %v", delta)
	}
	if delta := member(chunks[1], "delta"); delta["content"] != " there" {
		t.Errorf("delta = %v", delta)
	}
}

func TestNeonDropsWhatGeminiRefuses(t *testing.T) {
	upstream := newChatProvider(t, func(w http.ResponseWriter, _ *http.Request, _ chatCall) {
		chatJSON(w, 200, `{"choices":[{"message":{"content":"ok"}}]}`)
	})
	request := chatRequest(t, `{"messages":[],"temperature":1,"reasoning_effort":"low","parallel_tool_calls":false}`)
	for model, sampling := range map[string]bool{"gemini-3-flash": true, "gemini-4-argon": false, "gemini-helium": false} {
		if _, err := neonAdapter(t, upstream).Chat(context.Background(), request, providers.Call{ModelID: model}); err != nil {
			t.Fatal(err)
		}
		body := upstream.last(t).body
		_, temperature := body["temperature"]
		_, effort := body["reasoning_effort"]
		_, parallel := body["parallel_tool_calls"]
		if temperature != sampling || effort != sampling || parallel {
			t.Errorf("%s was sent %v", model, body)
		}
	}
}

func TestNeonServesEmbeddingsAndDecisions(t *testing.T) {
	upstream := newChatProvider(t, func(w http.ResponseWriter, r *http.Request, _ chatCall) {
		if r.URL.Path == "/typesafe/v1/systemone" {
			chatJSON(w, 200, `{"answers":{"refund":{"type":"noul","noul":0.98}},"usage":{"input_tokens":3}}`)
			return
		}
		chatJSON(w, 200, `{"data":[{"index":0,"embedding":[0.1,0.2]}],"usage":{"prompt_tokens":1}}`)
	})
	adapter := neonAdapter(t, upstream)
	if !adapter.Supports(providers.CapEmbed) || !adapter.Supports(providers.CapDecide) || adapter.Supports(providers.CapGenerateImage) {
		t.Error("the declared media endpoints are not what the adapter supports")
	}
	if _, err := adapter.Embed(context.Background(), providers.EmbedRequest{Input: []string{"a"}}, providers.Call{ModelID: "bge-large-en"}); err != nil {
		t.Fatal(err)
	}
	if path := upstream.last(t).path; path != "/v1/embeddings" {
		t.Errorf("embeddings path = %s", path)
	}
	if _, err := adapter.Decide(context.Background(), providers.DecideRequest{State: "s", Questions: map[string]any{}}, providers.Call{ModelID: "typesafeai-jev-1-14-0"}); err != nil {
		t.Fatal(err)
	}
}
