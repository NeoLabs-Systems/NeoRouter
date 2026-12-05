package providers

// Finishing a Devin sign-in from the address the browser came back to.
//
// Devin only ever redirects to http://127.0.0.1/callback on the machine that
// opened the link, so a router reached over the network never receives that
// callback. The person copies the address out of the browser and posts it here.
//
// The route needs a session because it creates a connection: the sealed state
// names the space, but a paste is a request, not a browser redirect, so the usual
// guard applies.

import (
	"net/http"

	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

// devinFinishBody is the finish call: the callback address the browser showed.
type devinFinishBody struct {
	// Callback is the whole address, or just its query string.
	Callback string `json:"callback"`
	// AccountID re-keys an existing connection instead of creating one.
	AccountID string `json:"accountId"`
}

// devinFinish trades a pasted callback address for a connected seat.
//
// The token is proved before it is stored: a session token that cannot mint a JWT
// belongs to a seat without API access, and saving it would leave a connection
// that fails on every call.
func (rt *routes) devinFinish(w http.ResponseWriter, r *http.Request) {
	space, err := rt.space(r)
	if err != nil {
		httpserver.WriteError(w, r, rt.Log, err)
		return
	}
	var body devinFinishBody
	if err := httpserver.ReadJSONManagement(w, r, &body, httpserver.DefaultJSONBodyLimit); err != nil {
		return
	}
	if rt.DevinAuthorize == nil {
		httpserver.WriteError(w, r, rt.Log, signInUnavailable("Devin"))
		return
	}
	pending, token, err := rt.DevinAuthorize.Finish(r.Context(), body.Callback, "", "")
	if err != nil {
		httpserver.WriteError(w, r, rt.Log, httpserver.New(http.StatusBadRequest, "INVALID_SECRET", err.Error()))
		return
	}
	// The state carries the space it was started in; refuse one that was started
	// somewhere else rather than writing into that space from this session.
	if pending.OwnerID != "" && pending.OwnerID != space.OwnerID {
		httpserver.WriteError(w, r, rt.Log, httpserver.New(http.StatusForbidden, "FORBIDDEN",
			"That Devin sign-in was started in another space."))
		return
	}
	if rt.Devin != nil {
		if _, sessionErr := rt.Devin.FreshSession(r.Context(), token); sessionErr != nil {
			httpserver.WriteError(w, r, rt.Log, httpserver.New(http.StatusBadRequest, "INVALID_SECRET",
				"That Devin token was issued but the API would not accept it. The seat may not have API access."))
			return
		}
	}
	accountID := pending.AccountID
	if accountID == "" {
		accountID = body.AccountID
	}
	if accountID == "" {
		created, createErr := rt.Create(r.Context(), space.OwnerID,
			definitionInput("devin", token, "plan"), space.ActorID, nil)
		if createErr != nil {
			httpserver.WriteError(w, r, rt.Log, createErr)
			return
		}
		accountID = created.Account.ID
	} else {
		if _, updateErr := rt.Update(r.Context(), space.OwnerID, accountID, secretInput(token), nil); updateErr != nil {
			httpserver.WriteError(w, r, rt.Log, updateErr)
			return
		}
	}
	rt.syncNewAccount(r.Context(), accountID)
	fresh, err := rt.Get(r.Context(), space.OwnerID, accountID)
	if err != nil {
		httpserver.WriteError(w, r, rt.Log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, copilotPollBody{Status: "done", Account: fresh})
}
