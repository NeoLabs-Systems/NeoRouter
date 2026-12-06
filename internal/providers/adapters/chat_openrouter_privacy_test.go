package adapters

import (
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/llm/transport"
)

func TestOpenRouterPrivacyInjection(t *testing.T) {
	orAdapter := newOpenAICompatible(chatDefinition(t, "openrouter"), chatDeps{baseURL: "https://openrouter.ai/api/v1", secret: "k"}.deps())
	otherAdapter := newOpenAICompatible(chatDefinition(t, "custom_openai"), chatDeps{baseURL: "http://127.0.0.1:9/v1", secret: "k"}.deps())

	intPtr := func(v int) *int { return &v }

	t.Run("minPrivacy >= 3 injects data_collection deny without zdr", func(t *testing.T) {
		canonical := transport.NewObj().Set("messages", []any{}).Set("provider", transport.NewObj().Set("allow_fallbacks", false))
		body := orAdapter.buildBody(canonical, "openai/gpt-4o", false, intPtr(4))
		raw, ok := body.Get("provider")
		if !ok {
			t.Fatal("expected provider object in OpenRouter body")
		}
		p := raw.(*transport.Obj)
		if v, _ := p.Get("data_collection"); v != "deny" {
			t.Fatalf("data_collection = %v, want deny", v)
		}
		if _, hasZDR := p.Get("zdr"); hasZDR {
			t.Fatal("did not expect zdr at minPrivacy=4")
		}
		if v, _ := p.Get("allow_fallbacks"); v != false {
			t.Fatalf("existing provider.allow_fallbacks was lost: %v", v)
		}
	})

	t.Run("minPrivacy >= 7 injects both data_collection deny and zdr true", func(t *testing.T) {
		canonical := transport.NewObj().Set("messages", []any{})
		body := orAdapter.buildBody(canonical, "openai/gpt-4o", false, intPtr(8))
		raw, ok := body.Get("provider")
		if !ok {
			t.Fatal("expected provider object in OpenRouter body")
		}
		p := raw.(*transport.Obj)
		if v, _ := p.Get("data_collection"); v != "deny" {
			t.Fatalf("data_collection = %v, want deny", v)
		}
		if v, _ := p.Get("zdr"); v != true {
			t.Fatalf("zdr = %v, want true", v)
		}
	})

	t.Run("non-openrouter providers are untouched", func(t *testing.T) {
		canonical := transport.NewObj().Set("messages", []any{})
		body := otherAdapter.buildBody(canonical, "my-model", false, intPtr(9))
		if _, hasProvider := body.Get("provider"); hasProvider {
			t.Fatal("unexpected provider field injected for non-openrouter provider")
		}
	})
}
