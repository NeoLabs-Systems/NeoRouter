package providers

import "testing"

// The reasoning-effort quirk is the fix for Kourier's 400: DeepSeek V4.1 on
// Kourier accepts only low|high|xhigh|max (or an integer in chat_template_kwargs)
// and answers anything else - notably medium, which an Anthropic-style thinking
// budget translation emits - with a 400. Two of those in 15 minutes walk the
// model's incompatible cooldown to hours, which reads as an outage.
func TestKourierReasoningEffortQuirk(t *testing.T) {
	registry, err := Load(nil, nil)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	kourier, ok := registry.Get("kourier")
	if !ok {
		t.Fatal("kourier definition missing")
	}
	if len(kourier.Quirks.ReasoningEfforts) == 0 {
		t.Fatal("kourier declares no reasoningEfforts")
	}
	if !oneOfString(kourier.Quirks.ReasoningEffortFallback, kourier.Quirks.ReasoningEfforts...) {
		t.Fatalf("fallback %q is not one of %v", kourier.Quirks.ReasoningEffortFallback, kourier.Quirks.ReasoningEfforts)
	}
	for _, rejected := range []string{"medium", "minimal", "none"} {
		if oneOfString(rejected, kourier.Quirks.ReasoningEfforts...) {
			t.Fatalf("%q must not be accepted by kourier", rejected)
		}
	}
}

// An inconsistent declaration must fail validation at load time, not surface as
// upstream 400s at request time.
func TestReasoningEffortQuirkValidation(t *testing.T) {
	cases := []struct {
		name   string
		quirks Quirks
		ok     bool
	}{
		{"list only", Quirks{ReasoningEfforts: []string{"low", "high"}}, true},
		{"list with fallback", Quirks{ReasoningEfforts: []string{"low", "high"}, ReasoningEffortFallback: "high"}, true},
		{"fallback without list", Quirks{ReasoningEffortFallback: "high"}, false},
		{"fallback outside list", Quirks{ReasoningEfforts: []string{"low"}, ReasoningEffortFallback: "medium"}, false},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			issues := validateQuirks(testCase.quirks)
			if testCase.ok && len(issues) != 0 {
				t.Fatalf("unexpected issues: %v", issues)
			}
			if !testCase.ok && len(issues) == 0 {
				t.Fatal("expected a validation issue")
			}
		})
	}
}
