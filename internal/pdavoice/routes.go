package pdavoice

import (
	"encoding/base64"
	"net/http"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

// Space is the request's resolved space, matching internal/extensions.Space.
type Space struct {
	OwnerID string
	ActorID string
}

// Routes registers the session-scoped endpoints for the Subnautica PDA Voice
// extension panel.
func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/extensions/"+ExtensionID+"/status", s.handleStatus)
	mux.HandleFunc("POST /api/v1/extensions/"+ExtensionID+"/preview", s.handlePreview)
}

// AdminRoutes registers the admin-only voice installation endpoints; mount
// behind the admin guard.
func (s *Service) AdminRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/admin/extensions/"+ExtensionID+"/voices/{lang}/install", s.handleInstall)
	mux.HandleFunc("DELETE /api/v1/admin/extensions/"+ExtensionID+"/voices/{lang}", s.handleRemove)
}

func (s *Service) space(r *http.Request) (Space, error) {
	if s.Space != nil {
		if sp, ok := s.Space(r); ok && sp.ActorID != "" {
			return sp, nil
		}
	}
	return Space{}, httpserver.New(http.StatusUnauthorized, "AUTHENTICATION_REQUIRED", "A valid session is required.")
}

func (s *Service) handleStatus(w http.ResponseWriter, r *http.Request) {
	if _, err := s.space(r); err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, s.Status(r.Context()))
}

func (s *Service) handleInstall(w http.ResponseWriter, r *http.Request) {
	sp, err := s.space(r)
	if err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	snap, err := s.InstallVoice(r.Context(), sp.ActorID, r.PathValue("lang"))
	if err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, snap)
}

func (s *Service) handleRemove(w http.ResponseWriter, r *http.Request) {
	if _, err := s.space(r); err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	snap, err := s.RemoveVoice(r.Context(), r.PathValue("lang"))
	if err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, snap)
}

func (s *Service) handlePreview(w http.ResponseWriter, r *http.Request) {
	sp, err := s.space(r)
	if err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	active := s.Active == nil || s.Active(r.Context(), sp.OwnerID)
	admin := s.IsAdmin != nil && s.IsAdmin(r.Context(), sp.ActorID)
	if !active && !admin {
		httpserver.WriteError(w, r, s.log(), httpserver.New(http.StatusForbidden, "EXTENSION_OFF",
			"The Subnautica PDA Voice extension is turned off."))
		return
	}
	var in struct {
		Lang  string   `json:"lang"`
		Text  string   `json:"text"`
		Speed *float64 `json:"speed"`
	}
	if err := httpserver.ReadJSONManagement(w, r, &in, 16<<10); err != nil {
		return
	}
	spec, ok := VoiceSpecByLang(in.Lang)
	if !ok {
		httpserver.WriteError(w, r, s.log(), httpserver.New(http.StatusBadRequest, "VALIDATION_ERROR",
			"lang: Expected 'en' or 'de'"))
		return
	}
	text := strings.TrimSpace(in.Text)
	if text == "" {
		text = spec.SampleText
	}
	speed := float32(1.0)
	if in.Speed != nil && *in.Speed > 0 {
		speed = float32(*in.Speed)
	}
	wav, err := s.Synthesize(r.Context(), spec.Lang, text, speed)
	if err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"audio":  base64.StdEncoding.EncodeToString(wav),
		"mime":   "audio/wav",
		"format": "wav",
		"model":  AccountSlug + "/" + spec.ModelID,
	})
}
