package telemetry

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	neoanalytics "github.com/NeoLabs-Systems/neolabs-go/telemetry"
)

// Pages serves the telemetry script and relay and the two HTML pages this
// server renders itself: the web app's entry page (with its base href and the
// cookie notice) and, while reporting is on, the landing page with the script
// tag. Wrap the static client handler with its Middleware.
type Pages struct {
	Client *neoanalytics.Client
	// WebDir is the built Flutter client (served at /app).
	WebDir func() string
	// LandingDir is the landing site (served at /).
	LandingDir func() string
	// Log records an unexpected page read failure; nil ignores it.
	Log func(err error)
}

var (
	// appPagePath matches the web app's pages, never its assets.
	appPagePath = regexp.MustCompile(`^/app(?:/.*)?$`)
	// assetExtension matches a path whose last segment carries a file suffix.
	assetExtension = regexp.MustCompile(`(?i)\.[a-z0-9]+$`)
	// indexHTMLSuffix strips the SPA entry point before the asset test.
	indexHTMLSuffix = regexp.MustCompile(`(?i)/index\.html$`)
)

// cookieNoticeTag is the storage and statistics notice the web app shares with
// the landing page.
const cookieNoticeTag = `<script defer src="/js/cookie-notice.js"></script>`

// Middleware answers the telemetry paths and rewrites the two pages; everything
// else goes to next untouched. While reporting is off the telemetry paths fall
// through to next, which answers them as missing files.
func (p *Pages) Middleware(next http.Handler) http.Handler {
	telemetry := p.Client.Handler()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if neoanalytics.Handles(r.URL.Path) {
			if p.Client.Enabled() {
				telemetry.ServeHTTP(w, r)
				return
			}
		} else if (r.Method == http.MethodGet || r.Method == http.MethodHead) && p.servePage(w, r) {
			return
		}
		next.ServeHTTP(w, r)
	})
}

// servePage rewrites a page this server owns. It reports false when the request
// is not a page the middleware handles, so the static handler serves it.
func (p *Pages) servePage(w http.ResponseWriter, r *http.Request) bool {
	path := r.URL.Path
	appPage := appPagePath.MatchString(path) && !assetExtension.MatchString(indexHTMLSuffix.ReplaceAllString(path, ""))
	landingPage := path == "/" || path == "/index.html"
	enabled := p.Client.Enabled()
	if !appPage && (!landingPage || !enabled) {
		return false
	}
	dir := dirOf(p.LandingDir)
	if appPage {
		dir = dirOf(p.WebDir)
	}
	page, err := readPage(dir)
	if err != nil {
		// A missing page is the static handler's 404; anything else is worth a
		// log line but still not this middleware's answer.
		if p.Log != nil && !os.IsNotExist(err) {
			p.Log(err)
		}
		return false
	}
	if appPage {
		page = strings.Replace(page, `<base href="/">`, `<base href="/app/">`, 1)
		if !strings.Contains(page, "/js/cookie-notice.js") {
			page = insertBeforeHeadEnd(page, cookieNoticeTag)
		}
	}
	page = p.Client.InjectScript(page)
	// Like every web file: revalidated on each load, so a new release or a
	// changed setting is picked up.
	h := w.Header()
	h.Set("Cache-Control", "private, no-cache")
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Length", strconv.Itoa(len(page)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write([]byte(page))
	}
	return true
}

func dirOf(fn func() string) string {
	if fn == nil {
		return ""
	}
	return fn()
}

// readPage reads the index.html of dir.
func readPage(dir string) (string, error) {
	if dir == "" {
		return "", os.ErrNotExist
	}
	raw, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// insertBeforeHeadEnd puts tag and a newline before the first </head>, matched
// case-insensitively.
func insertBeforeHeadEnd(page, tag string) string {
	at := strings.Index(strings.ToLower(page), "</head>")
	if at < 0 {
		return page
	}
	return page[:at] + tag + "\n" + page[at:]
}
