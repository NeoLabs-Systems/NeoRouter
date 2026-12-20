package processing

import (
	"strings"
	"testing"
)

func TestMinifyKeepsLargeJSONIntegers(t *testing.T) {
	input := "{\n  \"orderId\": 9007199254740993, \n  \"ordered\": true\n}"
	turn := map[string]any{"role": "tool", "content": input}
	settings := DefaultCompression()
	settings.Level = "lossless"
	result := Compress(Canonical{"messages": []map[string]any{turn}}, settings, "")
	got, _ := result.Canonical.Messages()[0]["content"].(string)
	want := `{"orderId":9007199254740993,"ordered":true}`
	if got != want || result.Stats.Engines["jsonMinify"] == 0 {
		t.Fatalf("lossless output %q, want %q; stats %+v", got, want, result.Stats)
	}
}

func TestJSONTableKeepsLargeIntegers(t *testing.T) {
	row := `{"veryLongTitle":"A", "veryLongIntegerField":9007199254740993}`
	payload := "[" + strings.Join([]string{row, row, row, row}, ",") + "]"
	got := jsonTables(payload)
	if strings.Count(got, "9007199254740993") != 4 || !strings.Contains(got, "columns") {
		t.Fatalf("table changed input integers or did not table: %s", got)
	}
}

func TestJSONMinifyDoesNotDropTrailingText(t *testing.T) {
	for _, input := range []string{`{"orderId":1} note`, `[1] [2]`} {
		if got := jsonMinify(input); got != input {
			t.Errorf("%q -> %q", input, got)
		}
	}
}
