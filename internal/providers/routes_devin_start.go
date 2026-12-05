package providers

// The Devin sign-in route: starting the browser flow.
//
// Finishing it is not a route here — Devin redirects the browser straight to
// /api/v1/providers/devin/callback, which this server answers without a session.

import (
	"net/http"

	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neorouter/internal/devin"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

// devinStartBody is a started Devin sign-in: the link to open.
type devinStartBody struct {
	Status string `json:"status"`
	// AuthURL is where the person approves the sign-in.
	AuthURL string `json:"authUrl"`
	// State names this sign-in; it is carried in the link and returned by Devin.
	State string `json:"state"`
	// RedirectURI is the address Devin will send the browser back to. It is this
	// server, so the sign-in finishes on its own.
	RedirectURI string `json:"redirectUri"`
	// ExpiresInSeconds is how long the link is good for.
	ExpiresInSeconds int `json:"expiresInSeconds"`
}

// devinStart begins a Devin sign-in and returns the link to open.
//
// Everything the callback will need — the PKCE verifier and the space the
// connection belongs to — is sealed into the state by the sign-in service, so no
// record of this request is kept here and the callback can land on any instance
// that shares the key.
func (rt *routes) devinStart(w http.ResponseWriter, r *http.Request) {
	space, err := rt.space(r)
	if err != nil {
		httpserver.WriteError(w, r, rt.Log, err)
		return
	}
	var body struct {
		AccountID string `json:"accountId"`
	}
	if err := httpserver.ReadJSONManagement(w, r, &body, httpserver.DefaultJSONBodyLimit); err != nil {
		return
	}
	if rt.DevinAuthorize == nil {
		httpserver.WriteError(w, r, rt.Log, signInUnavailable("Devin"))
		return
	}
	login, err := rt.DevinAuthorize.Begin(space.OwnerID, space.ActorID, body.AccountID)
	if err != nil {
		// The usual cause is a missing or loopback NEOROUTER_PUBLIC_URL: Devin
		// has to be given an address it can send the browser to.
		httpserver.WriteError(w, r, rt.Log, httpserver.New(http.StatusServiceUnavailable,
			"SIGN_IN_NOT_CONFIGURED", err.Error()))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, devinStartBody{
		Status:           "pending",
		AuthURL:          login.AuthURL,
		State:            login.State,
		RedirectURI:      login.RedirectURI,
		ExpiresInSeconds: int(devin.LoginTTL.Seconds()),
	})
}
