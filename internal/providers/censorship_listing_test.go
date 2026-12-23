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
		{map[string]any{"group": "Abliterated"}, "uncensored"},
		{map[string]any{"group": map[string]any{"id": "g2", "name": "Abliterated"}}, "uncensored"},
		{map[string]any{"tags": []any{"chat", "uncensored"}}, "uncensored"},
		{map[string]any{"groups": []any{map[string]any{"slug": "abliterated"}}}, "uncensored"},
		// A stated level beats the group.
		{map[string]any{"censorship": "relaxed", "group": "Abliterated"}, "relaxed"},
		// Labels that say nothing certain about refusals.
		{map[string]any{"group": "Standard"}, ""},
		{map[string]any{"group": "Hermes"}, ""},
		{map[string]any{"tags": []any{"non-abliterated"}}, ""},
		{map[string]any{"group": 3.0, "tags": nil}, ""},
	}
	for _, tc := range cases {
		if got := parseModelCensorship(tc.raw); got != tc.want {
			t.Errorf("parseModelCensorship(%v) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestNormalizedModelCarriesItsGroupCensorship(t *testing.T) {
	model := NormalizeModel(map[string]any{"id": "renamed-model", "group": "Abliterated"}, ModelOverrides{})
	if model.Censorship != "uncensored" {
		t.Fatalf("censorship = %q, want uncensored from the group", model.Censorship)
	}
}
