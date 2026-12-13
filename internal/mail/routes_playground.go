package mail

import (
	"net/http"

	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

// PlaygroundRoutes registers the dashboard's Email mode under
// /api/v1/playground/mail. Each request names one of the person's keys
// (?keyId=) and runs exactly as that key would on /v1/mail, so the playground
// shows what the key may really do.
func (s *Service) PlaygroundRoutes(mux *http.ServeMux) {
	const base = "/api/v1/playground/mail/mailboxes"
	mux.Handle("GET "+base, s.asKey(s.apiMailboxes))
	mux.Handle("GET "+base+"/{id}/folders", s.asKey(s.apiFolders))
	mux.Handle("GET "+base+"/{id}/messages", s.asKey(s.apiSearch))
	mux.Handle("GET "+base+"/{id}/messages/{mid}", s.asKey(s.apiRead))
	mux.Handle("GET "+base+"/{id}/messages/{mid}/attachments/{index}", s.asKey(s.apiAttachment))
	mux.Handle("POST "+base+"/{id}/send", s.asKey(s.apiSend))
	mux.Handle("POST "+base+"/{id}/messages/{mid}/reply", s.asKey(s.apiReply))
	mux.Handle("PATCH "+base+"/{id}/messages/{mid}", s.asKey(s.apiUpdate))
	mux.Handle("DELETE "+base+"/{id}/messages/{mid}", s.asKey(s.apiDelete))
}

// asKey runs a /v1 mail handler for the signed-in person as one of their own
// keys, behind the playground permission and with the management error shape.
func (s *Service) asKey(handler func(*keyCall) error) http.Handler {
	serve := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		space, err := s.space(r)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		keyID := r.URL.Query().Get("keyId")
		if keyID == "" || s.KeyRow == nil {
			s.fail(w, r, httpserver.New(http.StatusBadRequest, "INVALID_REQUEST", "keyId is required."))
			return
		}
		row, err := s.KeyRow(space.OwnerID, keyID)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if row.RevokedAt != nil {
			s.fail(w, r, httpserver.New(http.StatusBadRequest, "KEY_REVOKED", "This router key is revoked."))
			return
		}
		if !s.active(r.Context(), space.OwnerID) {
			s.fail(w, r, errMailOff)
			return
		}
		if err := handler(&keyCall{w: w, r: r, caller: CallerOf(row)}); err != nil {
			s.fail(w, r, err)
		}
	})
	return s.guardManage("playground.use", serve)
}
