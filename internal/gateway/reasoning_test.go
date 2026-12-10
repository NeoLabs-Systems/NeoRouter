package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// gemmaReply is what Gemma 4 sent through auto routing in production: its
// reasoning channel inline in the content, which an agent then delivered.
const gemmaReply = "<|channel>thought\nThe user only reacted with a thumbs up. Nothing needs saying, so the final answer must be exactly [NO RESPONSE].<channel|>[NO RESPONSE]"

// reasoningProvider adds a model whose answers carry inline reasoning.
func reasoningProvider(f *fixture, text string) {
	f.t.Helper()
	id := f.account("gemma", "free_tier")
	adapter := f.adapters[id]
	usage := func() *Obj {
		return newObjOf("prompt_tokens", float64(4), "completion_tokens", float64(30), "total_tokens", float64(34))
	}
	adapter.chat = func(ctx context.Context, request *Obj, call providers.Call) (*providers.ChatResult, error) {
		return &providers.ChatResult{Body: json.RawMessage(marshal(BuildResponse(ResponseOptions{
			Model:   call.ModelID,
			Message: newObjOf("role", "assistant", "content", text),
			Usage:   usage(),
		})))}, nil
	}
	adapter.stream = func(ctx context.Context, request *Obj, call providers.Call, yield func(*Obj) bool) error {
		if !yield(BuildChunk("chunk-0", call.ModelID, 1, newObjOf("role", "assistant", "content", ""), nil, nil)) {
			return nil
		}
		for start := 0; start < len(text); start += 5 {
			end := min(start+5, len(text))
			if !yield(BuildChunk("chunk-1", call.ModelID, 1, newObjOf("content", text[start:end]), nil, nil)) {
				return nil
			}
		}
		yield(BuildChunk("chunk-2", call.ModelID, 1, newObj(), "stop", usage()))
		return nil
	}
	f.model("gemma", "gemma-4")
}

func chatBody(stream bool) *Obj {
	return newObjOf(
		"model", "gemma/gemma-4",
		"stream", stream,
		"messages", []any{newObjOf("role", "user", "content", "👍")},
	)
}

// sseData returns the JSON payloads of an SSE body.
func sseData(t *testing.T, body string) []*Obj {
	t.Helper()
	var out []*Obj
	for _, line := range strings.Split(body, "\n") {
		payload, ok := strings.CutPrefix(line, "data: ")
		if !ok || payload == "[DONE]" {
			continue
		}
		object, err := parseObject(json.RawMessage(payload))
		if err != nil {
			t.Fatalf("bad SSE payload %q: %v", payload, err)
		}
		out = append(out, object)
	}
	return out
}

func TestInlineReasoningIsSplitForChatClients(t *testing.T) {
	f := newFixture(t, nil)
	reasoningProvider(f, gemmaReply)
	secret := freeKey(t, f)

	plain := f.chat(secret, chatBody(false))
	if plain.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", plain.Code, plain.Body.String())
	}
	message := getObj(asObj(firstItem(getList(decode(t, plain), "choices"))), "message")
	if content := getString(message, "content"); content != "[NO RESPONSE]" {
		t.Errorf("content = %q", content)
	}
	if reasoning := getString(message, "reasoning_content"); !strings.Contains(reasoning, "thumbs up") || strings.Contains(reasoning, "channel") {
		t.Errorf("reasoning_content = %q", reasoning)
	}

	streamed := f.chat(secret, chatBody(true))
	if streamed.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", streamed.Code, streamed.Body.String())
	}
	var content, reasoning strings.Builder
	for _, chunk := range sseData(t, streamed.Body.String()) {
		delta := getObj(asObj(firstItem(getList(chunk, "choices"))), "delta")
		content.WriteString(getString(delta, "content"))
		reasoning.WriteString(getString(delta, "reasoning_content"))
	}
	if content.String() != "[NO RESPONSE]" {
		t.Errorf("streamed content = %q", content.String())
	}
	if !strings.Contains(reasoning.String(), "thumbs up") || strings.Contains(reasoning.String(), "channel") {
		t.Errorf("streamed reasoning = %q", reasoning.String())
	}
}

func TestInlineReasoningBecomesThinkingForAnthropicClients(t *testing.T) {
	f := newFixture(t, nil)
	reasoningProvider(f, gemmaReply)
	secret := freeKey(t, f)
	request := func(stream bool) *Obj {
		return newObjOf(
			"model", "gemma/gemma-4",
			"max_tokens", float64(100),
			"stream", stream,
			"messages", []any{newObjOf("role", "user", "content", "👍")},
		)
	}

	plain := f.do(http.MethodPost, "/v1/messages", secret, request(false), nil)
	if plain.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", plain.Code, plain.Body.String())
	}
	var thinking, text string
	for _, item := range getList(decode(t, plain), "content") {
		block := asObj(item)
		switch getString(block, "type") {
		case "thinking":
			thinking += getString(block, "thinking")
		case "text":
			text += getString(block, "text")
		}
	}
	if text != "[NO RESPONSE]" || !strings.Contains(thinking, "thumbs up") {
		t.Errorf("text = %q, thinking = %q", text, thinking)
	}

	streamed := f.do(http.MethodPost, "/v1/messages", secret, request(true), nil)
	thinking, text = "", ""
	for _, event := range sseData(t, streamed.Body.String()) {
		delta := getObj(event, "delta")
		switch getString(delta, "type") {
		case "thinking_delta":
			thinking += getString(delta, "thinking")
		case "text_delta":
			text += getString(delta, "text")
		}
	}
	if text != "[NO RESPONSE]" || !strings.Contains(thinking, "thumbs up") {
		t.Errorf("streamed text = %q, thinking = %q", text, thinking)
	}
}

func TestInlineReasoningIsKeptOutOfResponsesText(t *testing.T) {
	f := newFixture(t, nil)
	reasoningProvider(f, gemmaReply)
	secret := freeKey(t, f)
	plain := f.do(http.MethodPost, "/v1/responses", secret, newObjOf("model", "gemma/gemma-4", "input", "👍"), nil)
	if plain.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", plain.Code, plain.Body.String())
	}
	if text := getString(decode(t, plain), "output_text"); text != "[NO RESPONSE]" {
		t.Errorf("output_text = %q", text)
	}
	streamed := f.do(http.MethodPost, "/v1/responses", secret, newObjOf("model", "gemma/gemma-4", "stream", true, "input", "👍"), nil)
	var text strings.Builder
	for _, event := range sseData(t, streamed.Body.String()) {
		if getString(event, "type") == "response.output_text.delta" {
			text.WriteString(getString(event, "delta"))
		}
	}
	if text.String() != "[NO RESPONSE]" {
		t.Errorf("streamed output_text = %q", text.String())
	}
}

func TestReasoningOnlyAnswerIsNoAnswer(t *testing.T) {
	f := newFixture(t, nil)
	reasoningProvider(f, "<think>I could say many things.</think>")
	secret := freeKey(t, f)
	for _, stream := range []bool{false, true} {
		response := f.chat(secret, chatBody(stream))
		if response.Code == http.StatusOK {
			t.Errorf("stream=%v: reasoning alone was delivered as an answer: %s", stream, response.Body.String())
		}
	}
}

func TestChunkSplitter(t *testing.T) {
	chunk := func(content string, finish any) *Obj {
		return BuildChunk("c", "m", 1, newObjOf("content", content), finish, nil)
	}
	run := func(parts []string, finishLast bool) (content, reasoning string) {
		var splitter chunkSplitter
		read := func(c *Obj) {
			delta := getObj(asObj(firstItem(getList(c, "choices"))), "delta")
			content += getString(delta, "content")
			reasoning += getString(delta, "reasoning_content")
		}
		for i, part := range parts {
			var finish any
			if finishLast && i == len(parts)-1 {
				finish = "stop"
			}
			c := chunk(part, finish)
			splitter.apply(c)
			read(c)
		}
		if tail := splitter.tail(chunk("", nil)); tail != nil {
			read(tail)
		}
		return content, reasoning
	}
	cases := []struct {
		name      string
		parts     []string
		finish    bool
		content   string
		reasoning string
	}{
		{"think split over chunks", []string{"<thi", "nk>pla", "n</th", "ink>Hi", " there"}, true, "Hi there", "plan"},
		{"no finish reason", []string{"<think>plan</think>Hel", "lo <"}, false, "Hello <", "plan"},
		{"plain answer", []string{"Hello ", "world"}, true, "Hello world", ""},
		{"html stays", []string{"Use <b>bold</b>"}, true, "Use <b>bold</b>", ""},
		{"harmony", []string{"<|channel|>analysis<|message|>check<|end|><|start|>assistant<|channel|>final<|message|>Done"}, true, "Done", "check"},
	}
	for _, tc := range cases {
		content, reasoning := run(tc.parts, tc.finish)
		if content != tc.content || reasoning != tc.reasoning {
			t.Errorf("%s: content = %q, reasoning = %q", tc.name, content, reasoning)
		}
	}
}

func TestSplitMessageKeepsReasoningField(t *testing.T) {
	message := newObjOf("role", "assistant", "content", "<think>inline</think>Answer", "reasoning", "field")
	splitMessageReasoning(message)
	if getString(message, "content") != "Answer" || getString(message, "reasoning") != "field\n\ninline" {
		t.Errorf("message = %s", marshal(message))
	}
	if message.Has("reasoning_content") {
		t.Errorf("added a second reasoning field: %s", marshal(message))
	}
}
