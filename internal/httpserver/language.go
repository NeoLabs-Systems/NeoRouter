package httpserver

import (
	"net/http"
	"strings"
)

// Language is the UI language of a request: ?lang=de|en, else Accept-Language,
// else English.
func Language(r *http.Request) string {
	return PickLanguage(r.URL.Query().Get("lang"), r.Header.Get("Accept-Language"))
}

// PickLanguage is Language from its two inputs.
func PickLanguage(lang, acceptLanguage string) string {
	if lang == "de" || lang == "en" {
		return lang
	}
	lower := strings.ToLower(strings.TrimSpace(acceptLanguage))
	if strings.HasPrefix(lower, "de") && (len(lower) == 2 || !isWordByte(lower[2])) {
		return "de"
	}
	return "en"
}

// isWordByte reports whether a byte continues a word (for /^de\b/i).
func isWordByte(value byte) bool {
	return value == '_' || (value >= '0' && value <= '9') || (value >= 'a' && value <= 'z') ||
		(value >= 'A' && value <= 'Z')
}
