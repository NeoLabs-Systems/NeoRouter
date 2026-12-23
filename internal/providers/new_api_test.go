package providers

import "testing"

func TestNewAPIPricing(t *testing.T) {
	groups := []any{"Auto", "Pro"}
	ratios := map[string]any{"Auto": 1.0, "Pro": 1.5}
	price := func(expr string, ratios map[string]any) map[string]any {
		return newAPIPricing(map[string]any{"billing_mode": "tiered_expr", "billing_expr": expr, "enable_groups": groups}, ratios)
	}
	if got := price(`tier("base", p * 2 + c * 4)`, nil); got["input_per_m"] != 2.0 || got["output_per_m"] != 4.0 || got["cached_input_per_m"] != nil {
		t.Fatalf("plain = %v", got)
	}
	if got := price(`tier("base", p * 2 + c * 4)`, ratios); got["input_per_m"] != 3.0 || got["output_per_m"] != 6.0 {
		t.Fatalf("dearest group = %v", got)
	}
	for _, expr := range []string{
		"",
		`tier("base", p * 2)`,
		`tier("base", p * 2 + c * 4 + img * 3)`,
		`tier("base", p * 2 + c * -4)`,
		`tier("base", p * 2 + p * 2 + c * 4)`,
		`len < 1000 ? tier("a", p * 1 + c * 2) : tier("b", p * 2 + c * 4)`,
		`tier("base", p * 2 + c * 4) * 2`,
	} {
		if got := price(expr, nil); got != nil {
			t.Errorf("%q = %v, want no price", expr, got)
		}
	}
	if got := newAPIPricing(map[string]any{"billing_expr": `tier("a", p * 1 + c * 1)`}, nil); got != nil {
		t.Errorf("without tiered billing = %v, want no price", got)
	}
}
