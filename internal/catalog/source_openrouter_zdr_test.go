package catalog

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOpenRouterZDRFetch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[
			{"model_id":"openai/gpt-4o","provider_name":"OpenAI","safety_retention":false},
			{"model_id":"anthropic/claude-3.5-sonnet","provider_name":"Anthropic","safety_retention":true},
			{"model_id":"anthropic/claude-3.5-sonnet","provider_name":"Amazon Bedrock","safety_retention":false}
		]}`))
	}))
	defer srv.Close()

	got, err := (openRouterZDRSource{baseURL: srv.URL, client: srv.Client()}).fetch(context.Background())
	if err != nil {
		t.Fatalf("fetch failed: %v", err)
	}
	if !got["openai/gpt-4o"].HasStrictZDR || got["openai/gpt-4o"].HasSafetyRetention {
		t.Fatalf("openai/gpt-4o = %+v, want strict ZDR only", got["openai/gpt-4o"])
	}
	if !got["anthropic/claude-3.5-sonnet"].HasStrictZDR || !got["anthropic/claude-3.5-sonnet"].HasSafetyRetention {
		t.Fatalf("anthropic/claude-3.5-sonnet = %+v, want both strict and safety", got["anthropic/claude-3.5-sonnet"])
	}
}
