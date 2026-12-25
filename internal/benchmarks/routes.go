// Package benchmarks is NeoRouter's Benchmarks page: the public measurements of
// the models, ranked, and the endpoint behind it.
//
// The measured results come from the catalog domain's metadata projection, so
// this package declares the narrow Catalog interface it needs and internal/app
// adapts the catalog to it.
package benchmarks

import (
	"net/http"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neorouter/internal/extensions"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

const (
	// PageSize is the default page length.
	PageSize = 24
	// MaxPageSize is the largest page a caller may ask for.
	MaxPageSize = 50
)

// Permission gates the endpoint on a teammate permission (a session and
// providers.view). internal/app supplies the auth and teams middleware.
// Without one the endpoint is open, which only tests want.
type Permission func(permission string, next http.Handler) http.Handler

// ExtensionID is the stable id on the Extensions page and API.
const ExtensionID = "benchmarks"

// Extension is the Benchmarks page as the extension registry knows it: shown to
// everyone unless an admin says otherwise, and each person may leave it out.
func (b *Leaderboard) Extension() *extensions.Extension {
	return &extensions.Extension{
		ID:      ExtensionID,
		Scope:   extensions.Server,
		Default: extensions.Everyone,
		Routes:  b.Routes,
	}
}

// Routes registers the endpoint.
func (b *Leaderboard) Routes(mux *http.ServeMux) {
	var handler http.Handler = http.HandlerFunc(b.handleList)
	if b.Guard != nil {
		handler = b.Guard(handler)
	}
	if b.Permission != nil {
		handler = b.Permission("providers.view", handler)
	}
	mux.Handle("GET /api/v1/discovery/benchmarks", handler)
}

func (b *Leaderboard) handleList(w http.ResponseWriter, r *http.Request) {
	options, err := parseQuery(r)
	if err != nil {
		httpserver.WriteError(w, r, nil, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, b.List(options))
}

// invalidQuery is the route's answer to any query the schema rejects.
func invalidQuery() error {
	return httpserver.New(http.StatusBadRequest, "INVALID_QUERY", "Invalid benchmark filters.")
}

// parseQuery applies the query rules: bounded strings, an enumerated free flag,
// and integer bounds on the page window.
func parseQuery(r *http.Request) (ListOptions, error) {
	values := r.URL.Query()
	for _, key := range []string{"query", "capability", "source", "free", "offset", "limit", "compare"} {
		if len(values[key]) > 1 {
			return ListOptions{}, invalidQuery() // an array is not the string the schema wants
		}
	}
	out := ListOptions{Capability: "chat", Limit: PageSize}
	var err error
	if out.Query, err = boundedString(values.Get("query"), 200); err != nil {
		return ListOptions{}, err
	}
	if out.Capability, err = boundedString(values.Get("capability"), 50); err != nil {
		return ListOptions{}, err
	}
	if out.Capability == "" && !values.Has("capability") {
		out.Capability = "chat"
	}
	if out.Source, err = boundedString(values.Get("source"), 80); err != nil {
		return ListOptions{}, err
	}
	switch free := values.Get("free"); free {
	case "", "0":
	case "1":
		out.Free = true
	default:
		return ListOptions{}, invalidQuery()
	}
	// An absent parameter takes its default; a present one is coerced, so an
	// empty limit is 0 and out of range, exactly like z.coerce.number().
	if values.Has("offset") {
		offset, ok := coerceInt(values.Get("offset"), 0, 1000000)
		if !ok {
			return ListOptions{}, invalidQuery()
		}
		out.Offset = offset
	}
	if values.Has("limit") {
		limit, ok := coerceInt(values.Get("limit"), 1, MaxPageSize)
		if !ok {
			return ListOptions{}, invalidQuery()
		}
		out.Limit = limit
	}
	compare, err := boundedString(values.Get("compare"), 1000)
	if err != nil {
		return ListOptions{}, err
	}
	for _, id := range strings.Split(compare, ",") {
		if id != "" {
			out.Compare = append(out.Compare, id)
		}
	}
	return out, nil
}

// boundedString applies z.string().max(n); a missing value is the empty string.
func boundedString(value string, max int) (string, error) {
	if len(utf16.Encode([]rune(value))) > max {
		return "", invalidQuery()
	}
	return value, nil
}

// coerceInt applies z.coerce.number().int().min(min).max(max): the query text
// is converted to a number, then must be a whole number inside the bounds.
func coerceInt(raw string, min, max int) (int, bool) {
	text := strings.TrimSpace(raw)
	value := 0.0
	if text != "" {
		parsed, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return 0, false
		}
		value = parsed
	}
	if value != float64(int64(value)) {
		return 0, false
	}
	integer := int64(value)
	if integer < int64(min) || integer > int64(max) {
		return 0, false
	}
	return int(integer), true
}
