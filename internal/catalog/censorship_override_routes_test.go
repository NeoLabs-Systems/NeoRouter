package catalog

import (
	"net/http"
	"testing"
)

func TestModelCensorshipRatingFromNameListingAndOverride(t *testing.T) {
	api := newTestRoutes(t)
	api.syncOne(t, ListedModel{ID: "qwen4-35b-a3b-abliterated-value", Kind: "chat"})
	const path = "/api/v1/models/1"

	rating := func() map[string]any {
		t.Helper()
		read := api.do(t, http.MethodGet, path, "")
		if read.Code != http.StatusOK {
			t.Fatalf("get = %d %s", read.Code, read.Body.String())
		}
		return decodeBody(t, read)["model"].(map[string]any)["censorship"].(map[string]any)
	}
	if got := rating(); got["level"] != "uncensored" || got["source"] != "name" || got["guess"] != nil {
		t.Fatalf("name rating = %v, want uncensored from the name", got)
	}

	patched := api.do(t, http.MethodPatch, path, `{"overrides":{"censorship":"strict"}}`)
	if patched.Code != http.StatusOK {
		t.Fatalf("patch = %d %s", patched.Code, patched.Body.String())
	}
	if got := rating(); got["level"] != "strict" || got["source"] != "manual" {
		t.Fatalf("manual rating = %v, want strict from the owner", got)
	}

	if cleared := api.do(t, http.MethodPatch, path, `{"overrides":{"censorship":null}}`); cleared.Code != http.StatusOK {
		t.Fatalf("clear = %d %s", cleared.Code, cleared.Body.String())
	}
	if got := rating(); got["level"] != "uncensored" {
		t.Fatalf("cleared rating = %v, want the name rating back", got)
	}

	for _, body := range []string{`{"overrides":{"censorship":"wild"}}`, `{"overrides":{"censorship":2}}`} {
		if res := api.do(t, http.MethodPatch, path, body); res.Code != http.StatusBadRequest {
			t.Errorf("%s: patch = %d %s, want 400", body, res.Code, res.Body.String())
		}
	}
}

func TestModelCensorshipFromListingAndGuess(t *testing.T) {
	api := newTestRoutes(t)
	api.syncOne(t, ListedModel{ID: "plain-model", Kind: "chat"})
	read := api.do(t, http.MethodGet, "/api/v1/models/1", "")
	got := decodeBody(t, read)["model"].(map[string]any)["censorship"].(map[string]any)
	if got["level"] != "standard" || got["source"] != "guess" || got["guess"] != true {
		t.Fatalf("unrated model = %v, want a guessed standard", got)
	}

	listed := newTestRoutes(t)
	listed.syncOne(t, ListedModel{ID: "hermes-strict-edition", Kind: "chat", Censorship: "strict"})
	read = listed.do(t, http.MethodGet, "/api/v1/models/1", "")
	got = decodeBody(t, read)["model"].(map[string]any)["censorship"].(map[string]any)
	if got["level"] != "strict" || got["source"] != "provider_listing" {
		t.Fatalf("listed model = %v, want strict from the listing", got)
	}
}
