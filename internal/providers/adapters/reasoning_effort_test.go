package adapters

import (
	"context"
	"testing"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// The reasoning_effort quirk: a provider that publishes the efforts it accepts
// must not see one it rejects. Kourier's DeepSeek V4.1 takes only
// low|high|xhigh|max and answers 400 to anything else - notably "medium", which
// an Anthropic-style thinking-budget translation emits. Two 400s in 15 minutes
// walk that model's incompatible cooldown to hours, which reads as an outage.
func TestOpenAICompatibleReasoningEffortQuirk(t *testing.T) {
	upstream := openAIFake(t)
	def := chatDefinition(t, "custom_openai")
	def.Quirks.ReasoningEfforts = []string{"low", "high", "xhigh", "max"}
	def.Quirks.ReasoningEffortFallback = "high"
	adapter := newOpenAICompatible(def, chatDeps{baseURL: upstream.url() + "/v1", secret: "k"}.deps())

	for _, testCase := range []struct {
		requested string
		want      string
	}{
		{"medium", "high"},  // outside the list -> the declared fallback
		{"minimal", "high"}, // same
		{"low", "low"},      // accepted -> untouched
		{"xhigh", "xhigh"},  // accepted -> untouched
	} {
		request := chatRequest(t, `{"messages":[{"role":"user","content":"hi"}],"reasoning_effort":"`+testCase.requested+`"}`)
		if _, err := adapter.Chat(context.Background(), request, providers.Call{ModelID: "ok-model"}); err != nil {
			t.Fatalf("chat with %q: %v", testCase.requested, err)
		}
		if got := upstream.last(t).body["reasoning_effort"]; got != testCase.want {
			t.Errorf("reasoning_effort %q went out as %v, want %q", testCase.requested, got, testCase.want)
		}
	}
}

// Without a declared list the field is the caller's own and goes out untouched.
func TestOpenAICompatibleReasoningEffortUntouchedWithoutQuirk(t *testing.T) {
	upstream := openAIFake(t)
	adapter := newOpenAICompatible(chatDefinition(t, "custom_openai"), chatDeps{baseURL: upstream.url() + "/v1", secret: "k"}.deps())
	request := chatRequest(t, `{"messages":[{"role":"user","content":"hi"}],"reasoning_effort":"medium"}`)
	if _, err := adapter.Chat(context.Background(), request, providers.Call{ModelID: "ok-model"}); err != nil {
		t.Fatalf("chat: %v", err)
	}
	if got := upstream.last(t).body["reasoning_effort"]; got != "medium" {
		t.Errorf("reasoning_effort = %v, want the caller's medium", got)
	}
}
