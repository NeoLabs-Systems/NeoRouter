package gateway

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExtractCensorship(t *testing.T) {
	t.Run("headers", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
		req.Header.Set("X-NeoRouter-Min-Censorship", "Relaxed")
		req.Header.Set("X-NeoRouter-Max-Censorship", "uncensored")
		got, err := extractCensorship(req, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got.Min != "relaxed" || got.Max != "uncensored" {
			t.Fatalf("got = %+v", got)
		}
	})

	t.Run("body fields are read and stripped", func(t *testing.T) {
		body := newObjOf("model", "auto", "neorouter_max_censorship", "standard", "neorouter_min_censorship", nil)
		got, err := extractCensorship(nil, body)
		if err != nil {
			t.Fatal(err)
		}
		if got.Min != "" || got.Max != "standard" {
			t.Fatalf("got = %+v", got)
		}
		for _, key := range []string{"neorouter_max_censorship", "neorouter_min_censorship"} {
			if _, still := body.Get(key); still {
				t.Fatalf("%s was not stripped", key)
			}
		}
	})

	t.Run("the narrower of header and body wins", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
		req.Header.Set("X-NeoRouter-Max-Censorship", "relaxed")
		body := newObjOf("neorouter_max_censorship", "strict")
		got, err := extractCensorship(req, body)
		if err != nil {
			t.Fatal(err)
		}
		if got.Max != "strict" {
			t.Fatalf("got = %+v, want max strict", got)
		}
	})

	t.Run("invalid values return 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
		req.Header.Set("X-NeoRouter-Min-Censorship", "spicy")
		if _, err := extractCensorship(req, nil); err == nil {
			t.Fatal("expected an error for an unknown header level")
		}
		if _, err := extractCensorship(nil, newObjOf("neorouter_max_censorship", float64(2))); err == nil {
			t.Fatal("expected an error for a number in the body")
		}
	})
}
