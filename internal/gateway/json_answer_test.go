package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// jsonAnswerProvider answers "prose-*" models with a sentence, "fenced-*" with
// JSON in a code fence and every other model with a bare JSON object, both
// plainly and as a stream.
func jsonAnswerProvider(f *fixture, models ...string) {
	f.t.Helper()
	id := f.account("mock", "free_tier")
	adapter := f.adapters[id]
	answer := func(modelID string) string {
		switch {
		case strings.HasPrefix(modelID, "prose-"):
			return "Sure! Here is a summary of the conversation."
		case strings.HasPrefix(modelID, "fenced-"):
			return "```json\n{\"ok\":true}\n```"
		}
		return `{"ok":true}`
	}
	usage := newObjOf("prompt_tokens", float64(4), "completion_tokens", float64(6), "total_tokens", float64(10))
	adapter.chat = func(ctx context.Context, request *Obj, call providers.Call) (*providers.ChatResult, error) {
		message := newObjOf("role", "assistant", "content", answer(call.ModelID))
		return &providers.ChatResult{Body: json.RawMessage(marshal(BuildResponse(ResponseOptions{Model: call.ModelID, Message: message, Usage: usage})))}, nil
	}
	adapter.stream = func(ctx context.Context, request *Obj, call providers.Call, yield func(*Obj) bool) error {
		text := answer(call.ModelID)
		half := len(text) / 2
		for _, chunk := range []*Obj{
			BuildChunk("chunk-1", call.ModelID, 1, newObjOf("role", "assistant", "content", text[:half]), nil, nil),
			BuildChunk("chunk-2", call.ModelID, 1, newObjOf("content", text[half:]), nil, nil),
			BuildChunk("chunk-3", call.ModelID, 1, newObj(), "stop", usage),
		} {
			if !yield(chunk) {
				return nil
			}
		}
		return nil
	}
	for _, modelID := range models {
		f.model("mock", modelID)
	}
}

func jsonRequest(model string, stream bool) *Obj {
	return newObjOf(
		"model", model,
		"stream", stream,
		"response_format", newObjOf("type", "json_object"),
		"messages", []any{newObjOf("role", "user", "content", "summarise this as JSON")},
	)
}

func TestAProseAnswerToAJSONRequestIsAFailedAttempt(t *testing.T) {
	for _, stream := range []bool{false, true} {
		f := newFixture(t, nil)
		jsonAnswerProvider(f, "prose-a")
		secret := freeKey(t, f)
		response := f.chat(secret, jsonRequest("mock/prose-a", stream))
		if response.Code != http.StatusBadGateway {
			t.Fatalf("stream=%v: status = %d: %s", stream, response.Code, response.Body.String())
		}
		trail := getList(getObj(getObj(decode(t, response), "error"), "details"), "trail")
		if outcome := getString(asObj(firstItem(trail)), "outcome"); outcome != string(providers.KindInvalidOutput) {
			t.Errorf("stream=%v: outcome = %q", stream, outcome)
		}
	}
}

func TestAutoMovesPastAModelThatAnswersAJSONRequestWithProse(t *testing.T) {
	for _, stream := range []bool{false, true} {
		f := newFixture(t, nil)
		jsonAnswerProvider(f, "prose-a", "good-b")
		secret := freeKey(t, f)
		response := f.chat(secret, jsonRequest("auto", stream))
		if response.Code != http.StatusOK {
			t.Fatalf("stream=%v: status = %d: %s", stream, response.Code, response.Body.String())
		}
		if model := response.Header().Get("X-NeoRouter-Model"); model != "mock/good-b" {
			t.Errorf("stream=%v: answered by %q (trail %q)", stream, model, response.Header().Get("X-NeoRouter-Trail"))
		}
		if stream && !strings.Contains(response.Body.String(), `\"ok\"`) {
			t.Errorf("stream body lacks the answer: %s", response.Body.String())
		}
		if stream && strings.Contains(response.Body.String(), "Sure!") {
			t.Errorf("the rejected answer leaked into the stream: %s", response.Body.String())
		}
	}
}

func TestJSONInACodeFenceIsAccepted(t *testing.T) {
	for _, stream := range []bool{false, true} {
		f := newFixture(t, nil)
		jsonAnswerProvider(f, "fenced-a")
		secret := freeKey(t, f)
		response := f.chat(secret, jsonRequest("mock/fenced-a", stream))
		if response.Code != http.StatusOK {
			t.Fatalf("stream=%v: status = %d: %s", stream, response.Code, response.Body.String())
		}
	}
}

func TestProseIsFineWhenJSONWasNotAskedFor(t *testing.T) {
	f := newFixture(t, nil)
	jsonAnswerProvider(f, "prose-a")
	secret := freeKey(t, f)
	response := f.chat(secret, newObjOf(
		"model", "mock/prose-a",
		"stream", true,
		"messages", []any{newObjOf("role", "user", "content", "hi")},
	))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", response.Code, response.Body.String())
	}
}

func TestLooksLikeJSON(t *testing.T) {
	for text, want := range map[string]bool{
		`{"a":1}`:                             true,
		`  [1,2] `:                            true,
		"```json\n{\"a\":1}\n```":             true,
		"Here it is: {\"a\":1} hope it helps": true,
		"":                                    false,
		"   ":                                 false,
		"Sure! Here is a summary.":            false,
		`{"a":`:                               false,
	} {
		if got := LooksLikeJSON(text); got != want {
			t.Errorf("LooksLikeJSON(%q) = %v", text, got)
		}
	}
}
