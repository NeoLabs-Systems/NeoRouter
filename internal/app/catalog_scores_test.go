package app

import (
	"net/http"
	"testing"
)

func TestCatalogScoresUseCurrentEntryBeforeRouting(t *testing.T) {
	h := openSignInApp(t, nil, nil)
	h.register(t)
	const account = `INSERT INTO provider_accounts
		(id, user_id, definition_id, slug, label, billing_mode, enabled, status)
		SELECT 'scores', id, 'openai', 'scores', 'Scores', 'paid', 1, 'healthy' FROM users`
	if _, err := h.DB.W.Exec(account); err != nil {
		t.Fatal(err)
	}
	const models = `INSERT INTO models
		(id, account_id, model_id, canonical_id, capability, is_free, available)
		VALUES (11, 'scores', 'fixture-free', 'fixture-free', 'chat', 1, 1),
		       (12, 'scores', 'fixture-paid', 'fixture-paid', 'chat', 0, 1)`
	if _, err := h.DB.W.Exec(models); err != nil {
		t.Fatal(err)
	}
	if _, err := h.DB.W.Exec(`INSERT INTO model_metadata (canonical_id, speed_tps) VALUES ('fixture-free', 1000000)`); err != nil {
		t.Fatal(err)
	}
	const paidPath = "/api/v1/models/12"
	check := func(method, path, req string, want float64) {
		t.Helper()
		rec := h.call(t, method, path, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s %s = %d: %s", method, path, rec.Code, rec.Body)
		}
		model := decodeJSONBody(t, rec)["model"].(map[string]any)
		if got := model["costScore"]; got != want {
			t.Errorf("%s %s costScore = %v, want %v", method, path, got, want)
		}
	}

	// There hasn't been any inference. The dashboard still knows which entry is
	// free, and the other model remains unknown until its price is specified.
	rec := h.call(t, http.MethodGet, "/api/v1/models", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list = %d: %s", rec.Code, rec.Body)
	}
	entries := decodeJSONBody(t, rec)["models"].([]any)
	if len(entries) != 2 {
		t.Fatalf("list has %d models, want 2", len(entries))
	}
	free := entries[0].(map[string]any)
	if got := free["costScore"]; got != 1.0 {
		t.Errorf("free model costScore on cold list = %v, want 1", got)
	}
	if got := free["speedScore"]; got != 1.0 {
		t.Errorf("free model speedScore on cold list = %v, want 1 from its catalog prior", got)
	}
	check(http.MethodGet, paidPath, "", 0.3)
	check(http.MethodPatch, paidPath, `{"overrides":{"priceIn":120,"priceOut":120}}`, 0)
	check(http.MethodGet, paidPath, "", 0)
}
