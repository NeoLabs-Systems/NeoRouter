package devin

// The stream folder is hand-written wire code, so it is tested against the exact
// deltas Devin emits rather than through a fake transport: a client's view of a
// completion is the contract here, and every chunk shape in it is asserted.

import (
	"encoding/json"
	"strings"
	"testing"
)

// fold runs a list of deltas through the folder and returns the chunks it emits,
// decoded.
func fold(t *testing.T, modelID string, deltas []Delta) []map[string]any {
	t.Helper()
	state := &streamState{
		id:          "chatcmpl-test",
		created:     1,
		toolIndex:   map[string]int{},
		lastToolIdx: -1,
	}
	var chunks []map[string]any
	for _, raw := range state.apply(deltas, modelID) {
		var decoded map[string]any
		if err := json.Unmarshal(raw, &decoded); err != nil {
			t.Fatalf("chunk is not JSON: %v", err)
		}
		chunks = append(chunks, decoded)
	}
	return chunks
}

// deltaOf is the delta object of one chunk.
func deltaOf(t *testing.T, chunk map[string]any) map[string]any {
	t.Helper()
	choices, ok := chunk["choices"].([]any)
	if !ok || len(choices) != 1 {
		t.Fatalf("chunk has no single choice: %v", chunk)
	}
	choice, ok := choices[0].(map[string]any)
	if !ok {
		t.Fatalf("choice is not an object: %v", choices[0])
	}
	delta, ok := choice["delta"].(map[string]any)
	if !ok {
		t.Fatalf("choice has no delta: %v", choice)
	}
	return delta
}

// finishOf is the finish_reason of one chunk, nil when unset.
func finishOf(t *testing.T, chunk map[string]any) any {
	t.Helper()
	choices := chunk["choices"].([]any)
	choice := choices[0].(map[string]any)
	return choice["finish_reason"]
}

// TestTextOpensTheTurnWithARole proves the first text delta is preceded by a role
// chunk, and that only the first is.
func TestTextOpensTheTurnWithARole(t *testing.T) {
	chunks := fold(t, "swe-2", []Delta{
		{Type: "thinking", Text: "considering"},
		{Type: "text", Text: "Hello"},
		{Type: "text", Text: " world"},
	})
	if len(chunks) != 4 {
		t.Fatalf("chunks = %d, want 4 (thinking, role, text, text)", len(chunks))
	}
	// Thinking comes first and carries no role: a reasoning-only prefix must not
	// look like an empty answer.
	if got := deltaOf(t, chunks[0])["reasoning_content"]; got != "considering" {
		t.Fatalf("reasoning_content = %v", got)
	}
	if _, ok := deltaOf(t, chunks[0])["role"]; ok {
		t.Fatal("the thinking chunk carried a role")
	}
	// The role opener is emitted immediately before the first content.
	if got := deltaOf(t, chunks[1])["role"]; got != "assistant" {
		t.Fatalf("role = %v", got)
	}
	if got := deltaOf(t, chunks[2])["content"]; got != "Hello" {
		t.Fatalf("content = %v", got)
	}
	if got := deltaOf(t, chunks[3])["content"]; got != " world" {
		t.Fatalf("content = %v", got)
	}
	// Only one role chunk was sent.
	roles := 0
	for _, chunk := range chunks {
		if _, ok := deltaOf(t, chunk)["role"]; ok {
			roles++
		}
	}
	if roles != 1 {
		t.Fatalf("role chunks = %d, want 1", roles)
	}
}

// TestNoRoleChunkWhenNothingIsSaid proves a stream with no content and no stop
// emits nothing at all, rather than an empty completion.
func TestNoRoleChunkWhenNothingIsSaid(t *testing.T) {
	chunks := fold(t, "swe-2", []Delta{{Type: "thinking", Text: ""}})
	if len(chunks) != 0 {
		t.Fatalf("chunks = %d, want 0", len(chunks))
	}
}

// TestToolFragmentsStitchByID proves a tool call opened by an id collects its
// argument fragments under one index, and that a second call gets the next one.
func TestToolFragmentsStitchByID(t *testing.T) {
	chunks := fold(t, "swe-2", []Delta{
		{Type: "tool", ID: "call_a", Name: "read_file", ArgsJSON: `{"pa`},
		{Type: "tool", ArgsJSON: `th":"x"}`},
		{Type: "tool", ID: "call_b", Name: "list_dir", ArgsJSON: `{}`},
		{Type: "stop"},
	})
	if len(chunks) != 4 {
		t.Fatalf("chunks = %d, want 4", len(chunks))
	}
	index := func(chunk map[string]any) float64 {
		calls := deltaOf(t, chunk)["tool_calls"].([]any)
		return calls[0].(map[string]any)["index"].(float64)
	}
	if got := index(chunks[0]); got != 0 {
		t.Fatalf("first call index = %v, want 0", got)
	}
	// The fragment with no id continues the last call, so it stays at index 0.
	if got := index(chunks[1]); got != 0 {
		t.Fatalf("fragment index = %v, want 0", got)
	}
	args := deltaOf(t, chunks[1])["tool_calls"].([]any)[0].(map[string]any)["function"].(map[string]any)["arguments"]
	if args != `th":"x"}` {
		t.Fatalf("fragment arguments = %v", args)
	}
	if got := index(chunks[2]); got != 1 {
		t.Fatalf("second call index = %v, want 1", got)
	}
	// A turn that called tools finishes as tool_calls, not stop.
	if got := finishOf(t, chunks[3]); got != "tool_calls" {
		t.Fatalf("finish_reason = %v, want tool_calls", got)
	}
}

// TestStopWithoutToolsFinishesAsStop proves a plain answer ends as stop.
func TestStopWithoutToolsFinishesAsStop(t *testing.T) {
	chunks := fold(t, "swe-2", []Delta{
		{Type: "text", Text: "done"},
		{Type: "stop"},
	})
	last := chunks[len(chunks)-1]
	if got := finishOf(t, last); got != "stop" {
		t.Fatalf("finish_reason = %v, want stop", got)
	}
}

// TestStopIsSentOnce proves a stop delta after a usage delta does not finish the
// completion twice, which would give a client two terminal chunks.
func TestStopIsSentOnce(t *testing.T) {
	chunks := fold(t, "swe-2", []Delta{
		{Type: "text", Text: "hi"},
		{Type: "usage", Input: 10, Output: 2, CacheRead: 4},
		{Type: "stop"},
	})
	finishes := 0
	for _, chunk := range chunks {
		if finishOf(t, chunk) != nil {
			finishes++
		}
	}
	if finishes != 1 {
		t.Fatalf("terminal chunks = %d, want 1", finishes)
	}
	// The usage-carrying chunk reports the counts and the cache detail.
	var usage map[string]any
	for _, chunk := range chunks {
		if value, ok := chunk["usage"].(map[string]any); ok {
			usage = value
		}
	}
	if usage == nil {
		t.Fatal("no chunk carried usage")
	}
	if usage["prompt_tokens"].(float64) != 10 || usage["completion_tokens"].(float64) != 2 || usage["total_tokens"].(float64) != 12 {
		t.Fatalf("usage = %v", usage)
	}
	details := usage["prompt_tokens_details"].(map[string]any)
	if details["cached_tokens"].(float64) != 4 {
		t.Fatalf("cached_tokens = %v", details)
	}
}

// TestEmptyTextIsDropped proves an empty text delta never produces a chunk.
func TestEmptyTextIsDropped(t *testing.T) {
	chunks := fold(t, "swe-2", []Delta{{Type: "text", Text: ""}, {Type: "text", Text: "x"}})
	for _, chunk := range chunks {
		if content, ok := deltaOf(t, chunk)["content"]; ok && content == "" {
			// The role opener legitimately carries an empty content string.
			if _, isRole := deltaOf(t, chunk)["role"]; !isRole {
				t.Fatal("an empty text delta produced a content chunk")
			}
		}
	}
}

// TestStreamFailureIsClassified proves a trailer error becomes a classified
// error rather than a silent empty answer.
func TestStreamFailureIsClassified(t *testing.T) {
	cases := []struct{ message, want string }{
		{"internal error: backend unavailable", "server"},
		{"unauthenticated", "auth"},
		{"rate limit exceeded", "rate_limit"},
	}
	for _, testCase := range cases {
		err := streamFailure(testCase.message)
		typed, ok := err.(*Error)
		if !ok {
			t.Fatalf("error is not an *Error: %T", err)
		}
		if typed.Kind != testCase.want {
			t.Fatalf("%q classified %q, want %q", testCase.message, typed.Kind, testCase.want)
		}
		if !strings.Contains(err.Error(), testCase.message) {
			t.Fatalf("error lost its message: %v", err)
		}
	}
}

// TestToolTurnFinishesAsToolCallsWhenUsageComesFirst proves a usage delta that
// arrives before the stop does not end a tool-calling turn as stop: an agent
// loop would then never run the tools.
func TestToolTurnFinishesAsToolCallsWhenUsageComesFirst(t *testing.T) {
	chunks := fold(t, "swe-2", []Delta{
		{Type: "tool", ID: "call_1", Name: "lookup", ArgsJSON: `{"q":1}`},
		{Type: "usage", Input: 5, Output: 3},
		{Type: "stop"},
	})
	last := chunks[len(chunks)-1]
	if got := finishOf(t, last); got != "tool_calls" {
		t.Fatalf("finish_reason = %v, want tool_calls", got)
	}
	if _, ok := last["usage"].(map[string]any); !ok {
		t.Fatalf("the finish chunk lost the usage: %v", last)
	}
}

// connectStream frames chat payloads the way the backend sends them.
func connectStream(payloads ...[]byte) *strings.Reader {
	var framed []byte
	for _, payload := range payloads {
		framed = append(framed, FrameConnect(payload)...)
	}
	return strings.NewReader(string(framed))
}

// TestStreamCutOffIsTruncated proves a stream that ends with no stop or usage
// is reported as cut off instead of passing as a complete answer.
func TestStreamCutOffIsTruncated(t *testing.T) {
	var texts []string
	var failure error
	for chunk, err := range Chunks(connectStream(stringField(3, "half an ans")), "swe-2") {
		if err != nil {
			failure = err
			break
		}
		var decoded map[string]any
		_ = json.Unmarshal(chunk, &decoded)
		if content, ok := deltaOf(t, decoded)["content"].(string); ok {
			texts = append(texts, content)
		}
	}
	typed, ok := failure.(*Error)
	if !ok || typed.Kind != ErrTruncated {
		t.Fatalf("error = %v, want a truncated *Error", failure)
	}
	if strings.Join(texts, "") != "half an ans" {
		t.Fatalf("texts = %q", texts)
	}
}

// TestStreamEndingWithUsageFinishes proves usage as the last frame is a
// complete turn.
func TestStreamEndingWithUsageFinishes(t *testing.T) {
	usage := message(7, concat(varintField(2, 4), varintField(3, 2)))
	var finish any
	for chunk, err := range Chunks(connectStream(stringField(3, "done"), usage), "swe-2") {
		if err != nil {
			t.Fatalf("stream failed: %v", err)
		}
		var decoded map[string]any
		_ = json.Unmarshal(chunk, &decoded)
		if choices, _ := decoded["choices"].([]any); len(choices) == 1 {
			if reason := finishOf(t, decoded); reason != nil {
				finish = reason
			}
		}
	}
	if finish != "stop" {
		t.Fatalf("finish_reason = %v, want stop", finish)
	}
}
