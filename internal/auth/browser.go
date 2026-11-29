package auth

import (
	"net/http"

	"github.com/NeoLabs-Systems/neolabs-go/landing"
)

// browserCookie keeps a copy of the web client's session token so the landing
// page can tell a signed-in visitor and send them to the app
// (landing.RedirectSignedIn). Only SignedIn reads it: the API takes bearer
// tokens from the Authorization header alone.
var browserCookie = landing.TokenCookie{Name: "neorouter.sid"}

// SignedIn reports whether r carries the browser cookie of a live session whose
// account exists and is enabled.
func (s *Service) SignedIn(r *http.Request) bool {
	token := browserCookie.Token(r)
	return token != "" && s.AuthenticateToken(r.Context(), token) != nil
}

// browserSessionHandler stores the caller's session token in the browser
// cookie. The web client calls it after signing in and on every start.
func (s *Service) browserSessionHandler(w http.ResponseWriter, r *http.Request) {
	ttl := s.cfg().SessionTTL
	if ttl <= 0 {
		ttl = defaultSessionTTL
	}
	browserCookie.Set(w, r, bearerToken(r), s.now().Add(ttl))
	w.WriteHeader(http.StatusNoContent)
}

// clearBrowserSessionHandler removes the browser cookie; it needs no session,
// so a client whose session already ended can still drop it.
func (s *Service) clearBrowserSessionHandler(w http.ResponseWriter, r *http.Request) {
	browserCookie.Clear(w, r)
	w.WriteHeader(http.StatusNoContent)
}
