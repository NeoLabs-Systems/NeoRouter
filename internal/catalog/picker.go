package catalog

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neorouter/internal/modelpicker"
)

func (s *Service) PickerPreferences(userID string) (modelpicker.Preferences, error) {
	prefs := modelpicker.Preferences{Pinned: []string{}}
	if s.Settings == nil {
		return prefs, nil
	}
	raw, ok, err := s.Settings.UserSetting(userID, modelpicker.Setting)
	if err == nil && ok {
		err = json.Unmarshal(raw, &prefs)
	}
	return prefs, err
}

func (rt *Routes) pickerPreferences(w http.ResponseWriter, r *http.Request) {
	userID := rt.userID(r)
	if r.Method != http.MethodPut {
		prefs, err := rt.Svc.PickerPreferences(userID)
		if err != nil {
			rt.fail(w, r, err)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, prefs)
		return
	}
	body, err := readObject(w, r)
	if err != nil {
		rt.fail(w, r, err)
		return
	}
	show, ok := body["showAll"].(bool)
	pins, list := body["pinned"].([]any)
	if !ok || !list || len(pins) > 256 {
		rt.fail(w, r, invalid(validationIssue{"", "Expected showAll boolean and at most 256 pinned IDs"}))
		return
	}
	prefs := modelpicker.Preferences{ShowAll: show, Pinned: []string{}}
	seen := map[string]bool{}
	for _, v := range pins {
		id, ok := v.(string)
		if !ok || strings.TrimSpace(id) == "" || len(id) > 300 {
			rt.fail(w, r, invalid(validationIssue{"pinned", "Invalid model ID"}))
			return
		}
		if !seen[id] {
			prefs.Pinned = append(prefs.Pinned, id)
			seen[id] = true
		}
	}
	if rt.Svc.Settings == nil {
		rt.fail(w, r, errors.New("picker preference store unavailable"))
		return
	}
	if err = rt.Svc.Settings.SetUserSetting(userID, modelpicker.Setting, prefs); err != nil {
		rt.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, prefs)
}

func pickCatalog(entries []Entry, p modelpicker.Preferences) []Entry {
	allowed := make([]Entry, 0, len(entries))
	for _, e := range entries {
		if e.Enabled && e.AccountEnabled {
			allowed = append(allowed, e)
		}
	}
	return modelpicker.Select(allowed, p, func(e Entry) modelpicker.Candidate {
		return modelpicker.Candidate{ID: e.ID, AccountID: e.AccountID, Canonical: e.CanonicalID, Available: e.Available, Peer: e.DefinitionID == "neorouter_peer", Free: e.IsFree, Plan: e.IsPlan}
	})
}
