package processing

import (
	"strings"
	"testing"
)

func TestLosslessCompressionPreservesFencedUnicode(t *testing.T) {
	// The zero-width joiner and non-joining mark are part of these strings.
	first := "```python\nprint(\"woman\U0001F469\u200d\U0001F52C\")   \n\n\n\n```"
	second := "```text\nsource\u200cvalue\n```"
	before := "Example\u200b    \n\n\n\n" + first + "\n\n\n\n" + second + "\n\n\n\nDone   "
	want := "Example\n\n" + first + "\n\n" + second + "\n\nDone"

	settings := DefaultCompression()
	settings.Level = "lossless"
	input := Canonical{"messages": []any{map[string]any{"role": "user", "content": before}}}
	result := Compress(input, settings, "")
	got := result.Canonical.Messages()[0]["content"].(string)
	if !strings.Contains(got, first) || !strings.Contains(got, second) {
		t.Fatalf("lossless compression changed fenced content: %q", got)
	}
	if got != want {
		t.Fatalf("outside-fence cleanup = %q, want %q", got, want)
	}
	if result.Stats.Engines["whitespace"] <= 0 {
		t.Fatalf("whitespace cleanup saved no tokens: %+v", result.Stats)
	}
	if content := input.Messages()[0]["content"]; content != before {
		t.Fatal("compression changed the original request")
	}
}
