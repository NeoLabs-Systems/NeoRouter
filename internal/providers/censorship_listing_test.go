package providers

import "testing"

func TestParseModelCensorship(t *testing.T) {
	cases := []struct {
		raw  map[string]any
		want string
	}{
		{map[string]any{"censorship": "Uncensored"}, "uncensored"},
		{map[string]any{"content_policy": "strict"}, "strict"},
		{map[string]any{"policy": map[string]any{"censorship_level": "relaxed"}}, "relaxed"},
		{map[string]any{"censorship": "spicy"}, ""},
		{map[string]any{}, ""},
	}
	for _, tc := range cases {
		if got := parseModelCensorship(tc.raw); got != tc.want {
			t.Errorf("parseModelCensorship(%v) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}
