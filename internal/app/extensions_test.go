package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The running server lists every extension, mounts its endpoints and refuses
// them while it is off.
func TestExtensionsAreListedMountedAndSwitchedOff(t *testing.T) {
	a := openSignInApp(t, nil, nil)
	a.register(t)

	listed := a.call(t, http.MethodGet, "/api/v1/extensions", "")
	if listed.Code != http.StatusOK {
		t.Fatalf("list = %d %s", listed.Code, listed.Body)
	}
	var ids []string
	for _, item := range decodeJSONBody(t, listed)["extensions"].([]any) {
		ids = append(ids, item.(map[string]any)["id"].(string))
	}
	const want = "benchmarks compression mail privacy_filter privacy_shield sandboxes subnautica_voice weather"
	if got := strings.Join(ids, " "); got != want {
		t.Fatalf("extensions = %q, want %q", got, want)
	}

	created := a.call(t, http.MethodPost, "/api/v1/keys", `{"name":"ext","allowSandboxes":true}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("create key = %d %s", created.Code, created.Body)
	}
	secret := decodeJSONBody(t, created)["secret"].(string)
	weather := func() *httptest.ResponseRecorder {
		return a.callAs(t, http.MethodPost, "/v1/weather", `{"location":"Berlin"}`, secret)
	}
	endpoints := map[string]func() *httptest.ResponseRecorder{
		"benchmarks": func() *httptest.ResponseRecorder {
			return a.call(t, http.MethodGet, "/api/v1/discovery/benchmarks", "")
		},
		"weather": weather,
	}
	for id, call := range endpoints {
		if out := call(); out.Code == http.StatusForbidden || out.Code == http.StatusNotFound && strings.Contains(out.Body.String(), `"NOT_FOUND"`) {
			t.Fatalf("%s while on = %d %s", id, out.Code, out.Body)
		}
		off := a.call(t, http.MethodPatch, "/api/v1/admin/extensions/"+id, `{"availability":"off"}`)
		if off.Code != http.StatusOK {
			t.Fatalf("switch %s off = %d %s", id, off.Code, off.Body)
		}
		if out := call(); out.Code != http.StatusForbidden || !strings.Contains(out.Body.String(), "EXTENSION_OFF") {
			t.Fatalf("%s while off = %d %s", id, out.Code, out.Body)
		}
	}

	// The shield cannot be taken away, and its endpoints are mounted.
	if out := a.call(t, http.MethodPatch, "/api/v1/admin/extensions/privacy_shield", `{"availability":"off"}`); out.Code != http.StatusBadRequest {
		t.Fatalf("switching the shield off = %d %s", out.Code, out.Body)
	}
	on := a.call(t, http.MethodPatch, "/api/v1/extensions/privacy_shield", `{"enabled":true}`)
	if on.Code != http.StatusOK {
		t.Fatalf("turn the shield on = %d %s", on.Code, on.Body)
	}
	settings := a.call(t, http.MethodGet, "/api/v1/processing/settings", "")
	if settings.Code != http.StatusOK || !strings.Contains(settings.Body.String(), `"privacy":{"enabled":true`) {
		t.Fatalf("processing settings = %d %s", settings.Code, settings.Body)
	}
}
