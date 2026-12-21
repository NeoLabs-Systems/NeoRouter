package gateway

import (
	"net/http"
	"strings"

	"github.com/NeoLabs-Systems/neorouter/internal/censorship"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

const (
	headerMinCensorship  = "X-NeoRouter-Min-Censorship"
	headerMaxCensorship  = "X-NeoRouter-Max-Censorship"
	bodyMinCensorshipKey = "neorouter_min_censorship"
	bodyMaxCensorshipKey = "neorouter_max_censorship"
)

// extractCensorship reads an optional per-request censorship range from the
// X-NeoRouter-Min-Censorship / X-NeoRouter-Max-Censorship headers and the
// neorouter_min_censorship / neorouter_max_censorship body fields. Bodies are
// read in order (the client's own body, before translation drops unknown
// fields, then the canonical request) and the fields are deleted so they never
// reach a provider. The narrowest range wins; the key's own range narrows it
// again while routing.
func extractCensorship(req *http.Request, bodies ...*Obj) (censorship.Range, error) {
	var fromHeader censorship.Range
	if req != nil {
		var err error
		if fromHeader.Min, err = censorshipHeader(req, headerMinCensorship); err != nil {
			return censorship.Range{}, err
		}
		if fromHeader.Max, err = censorshipHeader(req, headerMaxCensorship); err != nil {
			return censorship.Range{}, err
		}
	}
	out := fromHeader
	for _, body := range bodies {
		if body == nil {
			continue
		}
		var fromBody censorship.Range
		var err error
		if fromBody.Min, err = censorshipBody(body, bodyMinCensorshipKey); err != nil {
			return censorship.Range{}, err
		}
		if fromBody.Max, err = censorshipBody(body, bodyMaxCensorshipKey); err != nil {
			return censorship.Range{}, err
		}
		out = censorship.Narrow(out, fromBody)
	}
	return out, nil
}

func censorshipHeader(req *http.Request, name string) (string, error) {
	raw := strings.TrimSpace(req.Header.Get(name))
	if raw == "" {
		return "", nil
	}
	level := censorship.Normalize(raw)
	if level == "" {
		return "", censorshipError(name)
	}
	return level, nil
}

func censorshipBody(canonical *Obj, key string) (string, error) {
	raw, present := canonical.Get(key)
	if !present {
		return "", nil
	}
	canonical.Delete(key)
	if raw == nil {
		return "", nil
	}
	text, ok := raw.(string)
	if !ok {
		return "", censorshipError(key)
	}
	level := censorship.Normalize(text)
	if level == "" {
		return "", censorshipError(key)
	}
	return level, nil
}

func censorshipError(name string) error {
	return httpserver.New(http.StatusBadRequest, "VALIDATION_ERROR",
		name+" must be one of strict, standard, relaxed or uncensored.")
}
