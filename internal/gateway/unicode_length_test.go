package gateway

import (
	"strings"
	"testing"
)

func TestPlaygroundLengthsUseUTF16CodeUnits(t *testing.T) {
	body := newObjOf("keyId", "fixture", "model", strings.Repeat("ä", 300),
		"messages", []any{newObjOf("role", "user", "content", "Grüße")})
	if _, err := validatePlayground(body); err != nil {
		t.Fatalf("300 BMP code units rejected: %v", err)
	}
	body.Set("model", strings.Repeat("界", 301))
	if _, err := validatePlayground(body); err == nil {
		t.Fatal("301 BMP code units were accepted")
	}
	body.Set("model", strings.Repeat("💡", 150))
	if _, err := validatePlayground(body); err != nil {
		t.Fatalf("300 supplementary code units rejected: %v", err)
	}
	body.Set("model", strings.Repeat("💡", 151))
	if _, err := validatePlayground(body); err == nil {
		t.Fatal("302 supplementary code units were accepted")
	}
}

func TestEstimatedInputCountsGermanLettersAsCodeUnits(t *testing.T) {
	request := newObjOf("messages", []any{newObjOf("role", "user", "content", "ääüüßßöö")})
	if got := EstimateInputTokens(request); got != 6 {
		t.Fatalf("estimate = %d, want 2 estimated content tokens plus 4 message overhead", got)
	}
}
