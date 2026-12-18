package catalog

import (
	"fmt"
	"net/http"
	"testing"
)

func TestModelPrivacyOverrideAcceptsAndPersistsScaleEndpoints(t *testing.T) {
	api := newTestRoutes(t)
	api.syncOne(t, ListedModel{ID: "test-model", Kind: "chat"})
	const path = "/api/v1/models/1"

	for _, score := range []int{10, 0} {
		t.Run(fmt.Sprint(score), func(t *testing.T) {
			body := fmt.Sprintf(`{"overrides":{"privacyScore":%d}}`, score)
			patched := api.do(t, http.MethodPatch, path, body)
			if patched.Code != http.StatusOK {
				t.Fatalf("patch = %d %s", patched.Code, patched.Body.String())
			}
			read := api.do(t, http.MethodGet, path, "")
			if read.Code != http.StatusOK {
				t.Fatalf("get = %d %s", read.Code, read.Body.String())
			}
			model := decodeBody(t, read)["model"].(map[string]any)
			if got := model["overrides"].(map[string]any)["privacyScore"]; got != float64(score) {
				t.Errorf("stored privacyScore = %v, want %d", got, score)
			}
		})
	}
	for _, score := range []string{"-1", "0.5", "11"} {
		body := fmt.Sprintf(`{"overrides":{"privacyScore":%s}}`, score)
		patched := api.do(t, http.MethodPatch, path, body)
		if patched.Code != http.StatusBadRequest {
			t.Errorf("score %s: patch = %d %s, want 400", score, patched.Code, patched.Body.String())
		}
	}
}
