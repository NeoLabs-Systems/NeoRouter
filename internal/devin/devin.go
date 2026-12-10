// Package devin holds Devin's own protocol: the browser sign-in that produces a
// session token, the short-lived user JWT minted from it, model discovery, the
// seat's quota, and the Connect-framed protobuf chat stream.
package devin

import (
	"os"
	"strings"
)

// APIURL returns the Devin web-API base URL (the sign-in's token exchange).
func APIURL() string {
	if v := strings.TrimSpace(os.Getenv("DEVIN_API_URL")); v != "" {
		return strings.TrimRight(v, "/")
	}
	return "https://api.devin.ai"
}

// Host returns the Connect transport base URL.
func Host() string {
	if v := strings.TrimSpace(os.Getenv("DEVIN_HOST")); v != "" {
		return strings.TrimRight(v, "/")
	}
	return "https://server.codeium.com"
}

// WebappURL returns the base URL of the browser page that approves a sign-in.
func WebappURL() string {
	if v := strings.TrimSpace(os.Getenv("DEVIN_WEBAPP_URL")); v != "" {
		return strings.TrimRight(v, "/")
	}
	return "https://app.devin.ai"
}

// PasteRedirectURI is the address Devin sends the browser back to. Devin only
// accepts a loopback callback, and nothing listens there: the person pastes the
// address the browser shows back into NeoRouter.
const PasteRedirectURI = "http://127.0.0.1:59653/callback"

const sessionTokenPrefix = "devin-session-token$"

// NormalizeSessionToken ensures the session-token prefix the backend expects.
func NormalizeSessionToken(apiKey string) string {
	if strings.HasPrefix(apiKey, sessionTokenPrefix) {
		return apiKey
	}
	return sessionTokenPrefix + apiKey
}
