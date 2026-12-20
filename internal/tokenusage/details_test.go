package tokenusage

import (
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/llm/transport"
)

func block(t *testing.T, raw string) *transport.Obj {
	t.Helper()
	parsed, err := transport.ParseOrdered([]byte(raw))
	obj, ok := parsed.(*transport.Obj)
	if err != nil || !ok {
		t.Fatalf("parse %s: %v", raw, err)
	}
	return obj
}

func reasoning(t *testing.T, details any) any {
	t.Helper()
	obj, ok := details.(*transport.Obj)
	if !ok {
		t.Fatalf("details = %#v", details)
	}
	value, _ := obj.Get("reasoning_tokens")
	return value
}

func TestCompletionDetailsReadsEveryShape(t *testing.T) {
	for name, raw := range map[string]string{
		"chat completions": `{"completion_tokens":9,"completion_tokens_details":{"reasoning_tokens":7}}`,
		"responses":        `{"output_tokens":9,"output_tokens_details":{"reasoning_tokens":7}}`,
		"both, chat wins":  `{"completion_tokens_details":{"reasoning_tokens":7},"output_tokens_details":{"reasoning_tokens":1}}`,
	} {
		t.Run(name, func(t *testing.T) {
			if got := reasoning(t, CompletionDetails(block(t, raw))); got != float64(7) {
				t.Errorf("reasoning_tokens = %#v", got)
			}
		})
	}
}

func TestCompletionDetailsAbsent(t *testing.T) {
	if CompletionDetails(nil) != nil {
		t.Error("nil block has details")
	}
	if got := CompletionDetails(block(t, `{"input_tokens":1,"output_tokens":2}`)); got != nil {
		t.Errorf("details = %#v", got)
	}
}

func TestReasoningDetails(t *testing.T) {
	if ReasoningDetails(0) != nil {
		t.Error("no thinking, no details")
	}
	if got := reasoning(t, ReasoningDetails(3)); got != float64(3) {
		t.Errorf("reasoning_tokens = %#v", got)
	}
}
