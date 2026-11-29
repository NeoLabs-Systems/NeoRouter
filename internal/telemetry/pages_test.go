package telemetry

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	neoanalytics "github.com/NeoLabs-Systems/neolabs-go/telemetry"
)

// pagesFor builds the middleware over two page directories and a static
// handler that answers 404 for everything.
func pagesFor(t *testing.T, env map[string]string) http.Handler {
	t.Helper()
	dir := t.TempDir()
	web := filepath.Join(dir, "web")
	landing := filepath.Join(dir, "landing")
	for path, body := range map[string]string{
		filepath.Join(web, "index.html"):     `<head><base href="/"></head>app`,
		filepath.Join(landing, "index.html"): `<head></head>landing`,
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	pages := &Pages{
		Client:     newClient(t, env),
		WebDir:     func() string { return web },
		LandingDir: func() string { return landing },
	}
	return pages.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
}

func fetch(h http.Handler, method, target string, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, target, strings.NewReader(body)))
	return rec
}

// TestPagesInjectScriptWhenEnabled: both pages carry the script tag, the app
// page its base href and the cookie notice, and the script and relay answer.
func TestPagesInjectScriptWhenEnabled(t *testing.T) {
	_, endpoint := newSink(t)
	h := pagesFor(t, map[string]string{"NEOANALYTICS_ENDPOINT": endpoint})

	app := fetch(h, http.MethodGet, "/app/", "")
	body := app.Body.String()
	if app.Code != http.StatusOK || !strings.Contains(body, neoanalytics.ScriptTag) ||
		!strings.Contains(body, `<base href="/app/">`) || !strings.Contains(body, "/js/cookie-notice.js") {
		t.Fatalf("/app/ = %d %s", app.Code, body)
	}
	if got := app.Header().Get("Cache-Control"); got != "private, no-cache" {
		t.Fatalf("/app/ Cache-Control = %q", got)
	}
	if landing := fetch(h, http.MethodGet, "/", ""); !strings.Contains(landing.Body.String(), neoanalytics.ScriptTag) {
		t.Fatalf("/ = %s", landing.Body)
	}
	if strings.Contains(body, "data.neo.eu.com") {
		t.Fatalf("the page names NeoAnalytics: %s", body)
	}
	if got := fetch(h, http.MethodGet, "/app/missing.js", "").Code; got != http.StatusNotFound {
		t.Fatalf("/app/missing.js = %d, want 404", got)
	}
	script := fetch(h, http.MethodGet, neoanalytics.ScriptPath, "")
	if script.Code != http.StatusOK || !strings.Contains(script.Header().Get("Content-Type"), "javascript") {
		t.Fatalf("script = %d %v", script.Code, script.Header())
	}
	relay := fetch(h, http.MethodPost, neoanalytics.RelayPath, `{"events":[{"name":"web_views","props":{"page":"app"}}]}`)
	if relay.Code != http.StatusNoContent {
		t.Fatalf("relay = %d", relay.Code)
	}
	if got := fetch(h, http.MethodPost, "/app/", "").Code; got != http.StatusNotFound {
		t.Fatalf("POST /app/ = %d, want the static handler's 404", got)
	}
}

// TestPagesWithoutScriptWhenDisabled: ANALYTICS_ENABLED=false keeps the script
// tag off the pages and leaves the telemetry paths to the static handler.
func TestPagesWithoutScriptWhenDisabled(t *testing.T) {
	h := pagesFor(t, map[string]string{"ANALYTICS_ENABLED": "false"})

	app := fetch(h, http.MethodGet, "/app/", "")
	body := app.Body.String()
	if app.Code != http.StatusOK || strings.Contains(body, neoanalytics.ScriptPath) {
		t.Fatalf("/app/ = %d %s", app.Code, body)
	}
	// The app page is still this server's: base href and cookie notice.
	if !strings.Contains(body, `<base href="/app/">`) || !strings.Contains(body, "/js/cookie-notice.js") {
		t.Fatalf("/app/ = %s", body)
	}
	if got := fetch(h, http.MethodGet, "/", "").Code; got != http.StatusNotFound {
		t.Fatalf("/ = %d, want the static handler's answer", got)
	}
	for _, req := range [][2]string{{http.MethodGet, neoanalytics.ScriptPath}, {http.MethodPost, neoanalytics.RelayPath}} {
		if got := fetch(h, req[0], req[1], "{}").Code; got != http.StatusNotFound {
			t.Fatalf("%s %s = %d, want 404", req[0], req[1], got)
		}
	}
}
