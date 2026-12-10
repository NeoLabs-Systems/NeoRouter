package devin

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// Poster sends one request body to a URL and returns the answer body.
//
// The caller supplies it so every Devin call goes through NeoRouter's provider
// HTTP layer: the proxy pool, the private-network guard and the context's
// cancel all apply, and a refusal comes back as that layer's classified error
// rather than a status this package would have to read itself. A Poster
// returns an error for any answer that is not 2xx.
type Poster func(ctx context.Context, rawURL string, body []byte, headers http.Header) ([]byte, error)

// protoHeaders are the headers of a unary Connect call with a protobuf body.
func protoHeaders() http.Header {
	return http.Header{
		"Content-Type":             {"application/proto"},
		"Connect-Protocol-Version": {"1"},
		"Accept":                   {"*/*"},
	}
}

// joinURL appends a path to a base URL, or to the default transport host when
// the base is empty.
func joinURL(base, path string) string {
	if strings.TrimSpace(base) == "" {
		base = Host()
	}
	return strings.TrimRight(base, "/") + path
}

// serverBase checks a host the JWT mint names for chat traffic. Only an https
// address is followed; anything else is ignored and the default host serves,
// so a mint answer can never point the router at a plain-text or local address.
func serverBase(raw string) string {
	raw = strings.TrimRight(strings.TrimSpace(raw), "/")
	if raw == "" {
		return ""
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil {
		return ""
	}
	return raw
}

// errNoPoster is the failure of a call made without an HTTP layer.
var errNoPoster = fmt.Errorf("the Devin connection has no HTTP client")
