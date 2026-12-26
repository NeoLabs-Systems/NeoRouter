package sandbox

import (
	"net/http"

	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

// PlaygroundRoutes registers the dashboard's Sandboxes mode under
// /api/v1/playground/sandboxes. Each request names one of the person's keys
// (?keyId=) and runs exactly as that key would on /v1/sandboxes, so the
// playground exercises real key permissions, routing, fallback, and auto-stop.
func (s *Service) PlaygroundRoutes(mux *http.ServeMux) {
	const base = "/api/v1/playground/sandboxes"
	mux.Handle("GET "+base, s.asKey(s.apiList))
	mux.Handle("POST "+base, s.asKey(s.apiStart))
	mux.Handle("GET "+base+"/{id}", s.asKey(s.apiGet))
	mux.Handle("POST "+base+"/{id}/exec", s.asKey(s.apiExec))
	mux.Handle("GET "+base+"/{id}/files/{path...}", s.asKey(s.apiReadFile))
	mux.Handle("PUT "+base+"/{id}/files/{path...}", s.asKey(s.apiWriteFile))
	mux.Handle("DELETE "+base+"/{id}", s.asKey(s.apiStop))
}

// asKey runs a /v1/sandboxes handler for the signed-in person as one of their
// own keys, behind playground.use and with the management error shape.
func (s *Service) asKey(handler func(*keyCall) error) http.Handler {
	serve := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		space, err := s.resolveSpace(r)
		if err != nil {
			httpserver.WriteError(w, r, s.log, err)
			return
		}
		keyID := r.URL.Query().Get("keyId")
		if keyID == "" || s.KeyRow == nil {
			httpserver.WriteError(w, r, s.log, httpserver.New(http.StatusBadRequest, "INVALID_REQUEST", "keyId is required."))
			return
		}
		row, err := s.KeyRow(space.OwnerID, keyID)
		if err != nil {
			httpserver.WriteError(w, r, s.log, err)
			return
		}
		if row.RevokedAt != nil {
			httpserver.WriteError(w, r, s.log, httpserver.New(http.StatusBadRequest, "KEY_REVOKED", "This router key is revoked."))
			return
		}
		if !s.active(r.Context(), space.OwnerID) {
			httpserver.WriteError(w, r, s.log, errSandboxOff)
			return
		}
		if !row.AllowSandboxes() {
			httpserver.WriteError(w, r, s.log, httpserver.New(http.StatusForbidden, "SANDBOX_FORBIDDEN", "This router key is not allowed to use sandboxes."))
			return
		}
		if err := handler(&keyCall{w: w, r: r, key: row}); err != nil {
			httpserver.WriteError(w, r, s.log, err)
		}
	})
	return s.guardManage("playground.use", serve)
}
