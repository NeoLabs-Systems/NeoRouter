package updates

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/cli/release"
)

func TestPublicReleaseList(t *testing.T) {
	f := newFixture(t)
	f.service.PublicRoutes(f.mux)
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	f.service.Now = func() time.Time { return now }

	calls, failing := 0, true
	github := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path != "/repos/"+Repo+"/releases" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if failing {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		_, _ = w.Write([]byte(`[{"tag_name":"v0.2.3","body":"notes","prerelease":false,"published_at":"2026-12-01T00:00:00Z",
			"assets":[{"name":"neorouter-cli-linux-x64","size":5,"browser_download_url":"https://example.com/x"}]}]`))
	}))
	defer github.Close()
	f.service.Releases = &release.Client{APIBase: github.URL, AllowHTTP: true}

	get := func() *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		f.mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/public/releases", nil))
		return rec
	}
	expect := func(step string, status, wantCalls int) *httptest.ResponseRecorder {
		t.Helper()
		rec := get()
		if rec.Code != status || calls != wantCalls {
			t.Fatalf("%s: status %d after %d GitHub calls, want %d after %d: %s", step, rec.Code, calls, status, wantCalls, rec.Body)
		}
		return rec
	}

	expect("GitHub refuses", http.StatusBadGateway, 1)
	expect("the failure is remembered", http.StatusBadGateway, 1)

	failing = false
	now = now.Add(releaseListRetry)
	rec := expect("it recovers", http.StatusOK, 2)
	var releases []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &releases); err != nil {
		t.Fatal(err)
	}
	if len(releases) != 1 || releases[0]["tag_name"] != "v0.2.3" || releases[0]["body"] != nil {
		t.Fatalf("releases = %v", releases)
	}
	asset := releases[0]["assets"].([]any)[0].(map[string]any)
	if asset["name"] != "neorouter-cli-linux-x64" || asset["browser_download_url"] != "https://example.com/x" {
		t.Fatalf("asset = %v", asset)
	}
	expect("the list is kept", http.StatusOK, 2)

	failing = true
	now = now.Add(releaseListTTL)
	expect("an old list outlives a failed load", http.StatusOK, 3)
}
