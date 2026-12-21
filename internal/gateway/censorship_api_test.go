package gateway

import (
	"net/http"
	"testing"

	"github.com/NeoLabs-Systems/neorouter/internal/censorship"
	"github.com/NeoLabs-Systems/neorouter/internal/routerkeys"
	"github.com/NeoLabs-Systems/neorouter/internal/routing"
)

// censorshipModels is a guarded model and an uncensored one on one free
// provider.
func censorshipModels(t *testing.T, f *fixture) {
	t.Helper()
	f.mockProvider("mock", "free_tier")
	f.model("mock", "ok-guarded", func(e *routing.Entry) { e.Censorship = censorship.Strict })
	f.model("mock", "ok-abliterated", func(e *routing.Entry) { e.Censorship = censorship.Uncensored })
}

func TestModelListShowsAndFiltersCensorship(t *testing.T) {
	f := newFixture(t, nil)
	censorshipModels(t, f)

	open := kindsKey(t, f, true, true, true)
	response := f.do(http.MethodGet, "/v1/models", open, nil, nil)
	levels := map[string]string{}
	for _, item := range getList(decode(t, response), "data") {
		model := asObj(item)
		levels[getString(model, "id")] = getString(getObj(model, "neorouter"), "censorship")
	}
	if levels["mock/ok-guarded"] != "strict" || levels["mock/ok-abliterated"] != "uncensored" {
		t.Fatalf("levels = %v", levels)
	}

	guarded := kindsKey(t, f, true, true, true, func(input *routerkeys.Input) {
		value := censorship.Standard
		input.MaxCensorship = routerkeys.Field[string]{Set: true, Value: &value}
	})
	for _, id := range modelIDs(t, f, guarded) {
		if id == "mock/ok-abliterated" {
			t.Fatalf("a key that allows up to standard lists %s", id)
		}
	}
}

func TestChatRequestNarrowsCensorship(t *testing.T) {
	f := newFixture(t, nil)
	censorshipModels(t, f)
	secret := kindsKey(t, f, true, true, true)
	ask := func(headers map[string]string, body *Obj) string {
		t.Helper()
		response := f.do(http.MethodPost, "/v1/chat/completions", secret, body, headers)
		if response.Code != http.StatusOK {
			t.Fatalf("status = %d: %s", response.Code, response.Body.String())
		}
		return response.Header().Get("X-NeoRouter-Model")
	}
	message := func(extra ...any) *Obj {
		return newObjOf(append([]any{"model", "auto", "messages", []any{newObjOf("role", "user", "content", "hi")}}, extra...)...)
	}
	// Each answer makes its model the conversation's favourite, so every
	// following request must be steered by its own range, not by that.
	if got := ask(map[string]string{"X-NeoRouter-Min-Censorship": "relaxed"}, message()); got != "mock/ok-abliterated" {
		t.Fatalf("min relaxed answered by %q", got)
	}
	if got := ask(nil, message("neorouter_max_censorship", "strict")); got != "mock/ok-guarded" {
		t.Fatalf("body max strict answered by %q", got)
	}
	if got := ask(nil, message("neorouter_min_censorship", "uncensored")); got != "mock/ok-abliterated" {
		t.Fatalf("body min uncensored answered by %q", got)
	}
	bad := f.do(http.MethodPost, "/v1/chat/completions", secret, message(), map[string]string{"X-NeoRouter-Max-Censorship": "spicy"})
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("unknown level = %d, want 400", bad.Code)
	}
}
