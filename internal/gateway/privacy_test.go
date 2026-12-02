package gateway

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExtractMinPrivacy(t *testing.T) {
	t.Run("header only", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
		req.Header.Set("X-NeoRouter-Min-Privacy", "8")
		got, err := extractMinPrivacy(req, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got == nil || *got != 8 {
			t.Fatalf("got = %v, want 8", got)
		}
	})

	t.Run("body field extracted and stripped", func(t *testing.T) {
		body := newObjOf("model", "auto", "neorouter_min_privacy", float64(7))
		got, err := extractMinPrivacy(nil, body)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got == nil || *got != 7 {
			t.Fatalf("got = %v, want 7", got)
		}
		if _, stillThere := body.Get("neorouter_min_privacy"); stillThere {
			t.Fatal("neorouter_min_privacy was not stripped from canonical body")
		}
	})

	t.Run("stricter of header and body wins", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
		req.Header.Set("X-NeoRouter-Min-Privacy", "5")
		body := newObjOf("neorouter_min_privacy", float64(9))
		got, err := extractMinPrivacy(req, body)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got == nil || *got != 9 {
			t.Fatalf("got = %v, want 9", got)
		}
	})

	t.Run("invalid values return 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
		req.Header.Set("X-NeoRouter-Min-Privacy", "11")
		if _, err := extractMinPrivacy(req, nil); err == nil {
			t.Fatal("expected error for header 11")
		}
		body := newObjOf("neorouter_min_privacy", float64(4.5))
		if _, err := extractMinPrivacy(nil, body); err == nil {
			t.Fatal("expected error for fractional body value")
		}
	})
}
