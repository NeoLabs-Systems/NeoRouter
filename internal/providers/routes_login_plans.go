package providers

// The two plan sign-ins that are not device-code OAuth: GitHub Copilot
// (github.com/login/device) and Devin (a session token pasted from the app).
//
// Copilot follows the same start/poll shape as ChatGPT and Nous, because GitHub
// itself runs a device flow; the only difference is that the GitHub access token
// is not the credential Copilot answers to, so the poll mints a Copilot token
// once to prove the seat works before the connection is stored. Devin has no
// device flow at all: its session token is copied out of the Devin app, so the
// route is a single verify-and-store call.

import (
	"net/http"

	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neorouter/internal/copilot"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

// copilotStartBody is the device code a Copilot sign-in begins with.
type copilotStartBody struct {
	Status          string `json:"status"`
	DeviceCode      string `json:"deviceCode"`
	UserCode        string `json:"userCode"`
	VerificationURL string `json:"verificationUrl"`
	Interval        int    `json:"interval"`
	ExpiresIn       int    `json:"expiresIn"`
}

// copilotPollBody is the answer of a Copilot poll: pending, or the connection.
type copilotPollBody struct {
	Status string `json:"status"`
	// Interval is set once GitHub asked for a longer wait between polls.
	Interval *int          `json:"interval,omitempty"`
	Plan     *string       `json:"plan"`
	Account  PublicAccount `json:"account"`
}

// copilotStart begins a Copilot sign-in with a GitHub device code.
func (rt *routes) copilotStart(w http.ResponseWriter, r *http.Request) {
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
	if rt.Copilot == nil {
		httpserver.WriteError(w, r, rt.Log, signInUnavailable("Copilot"))
		return
	}
	login, err := rt.Copilot.StartDeviceLogin(r.Context())
	if err != nil {
		httpserver.WriteError(w, r, rt.Log, err)
		return
	}
	rt.storeLogin(rt.copilotLogins, login.DeviceCode, pendingLogin{
		ownerID:     space.OwnerID,
		actorID:     space.ActorID,
		accountID:   body.AccountID,
		billingMode: "plan",
	})
	httpx.WriteJSON(w, http.StatusOK, copilotStartBody{
		Status:          "pending",
		DeviceCode:      login.DeviceCode,
		UserCode:        login.UserCode,
		VerificationURL: login.VerificationURL,
		Interval:        login.Interval,
		ExpiresIn:       login.ExpiresInSeconds,
	})
}

// copilotPoll is one poll of a started Copilot sign-in. The GitHub token only
// becomes a stored connection once a Copilot token has been minted from it,
// because a GitHub account without a Copilot seat would otherwise be saved as a
// connection that fails on every call.
func (rt *routes) copilotPoll(w http.ResponseWriter, r *http.Request) {
	space, err := rt.space(r)
	if err != nil {
		httpserver.WriteError(w, r, rt.Log, err)
		return
	}
	deviceCode := r.PathValue("loginId")
	pending, ok := rt.takeLogin(rt.copilotLogins, deviceCode, space.OwnerID)
	if !ok {
		httpserver.WriteError(w, r, rt.Log, loginNotFound())
		return
	}
	status, accessToken, err := rt.Copilot.PollDeviceLogin(r.Context(), deviceCode)
	if err != nil {
		rt.forgetLogin(rt.copilotLogins, deviceCode)
		httpserver.WriteError(w, r, rt.Log, err)
		return
	}
	if status != copilot.StatusDone {
		if status == copilot.StatusExpired || status == "denied" {
			rt.forgetLogin(rt.copilotLogins, deviceCode)
			rt.forgetCopilotPoll(deviceCode)
		}
		// slow_down: GitHub asked for a longer interval, so the app must wait —
		// otherwise it keeps polling at the old pace and only earns more of them.
		if status == copilot.StatusSlowDown {
			rt.slowDownCopilot(deviceCode)
			status = copilot.StatusPending
		}
		httpx.WriteJSON(w, http.StatusOK, copilotPollBody{
			Status:   status,
			Interval: rt.copilotPollInterval(deviceCode),
		})
		return
	}
	// Prove the GitHub account actually has a Copilot seat before it is stored.
	if _, err := rt.Copilot.Exchange(r.Context(), accessToken); err != nil {
		rt.forgetLogin(rt.copilotLogins, deviceCode)
		httpserver.WriteError(w, r, rt.Log, err)
		return
	}
	rt.forgetLogin(rt.copilotLogins, deviceCode)
	rt.forgetCopilotPoll(deviceCode)
	account, err := rt.signInAccount(r, pending, accessToken, "copilot", "plan")
	if err != nil {
		httpserver.WriteError(w, r, rt.Log, err)
		return
	}
	rt.syncNewAccount(r.Context(), account.ID)
	fresh, err := rt.Get(r.Context(), pending.ownerID, account.ID)
	if err != nil {
		httpserver.WriteError(w, r, rt.Log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, copilotPollBody{Status: "done", Account: fresh})
}

// slowDownCopilot records that GitHub asked for a longer interval between polls,
// five seconds at a time. It starts at ten seconds because GitHub's own first
// answer to a fast poll is a slowdown, not a state change.
func (rt *routes) slowDownCopilot(deviceCode string) {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	rt.copilotPolls[deviceCode] += 5
	if rt.copilotPolls[deviceCode] < 10 {
		rt.copilotPolls[deviceCode] = 10
	}
}

// copilotPollInterval is the interval a client should use, nil when GitHub never
// asked for one.
func (rt *routes) copilotPollInterval(deviceCode string) *int {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	value, ok := rt.copilotPolls[deviceCode]
	if !ok {
		return nil
	}
	return &value
}

// forgetCopilotPoll drops a slowed-down interval.
func (rt *routes) forgetCopilotPoll(deviceCode string) {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	delete(rt.copilotPolls, deviceCode)
}

// devinConnect stores a Devin session token after proving it mints a JWT.
//
// The token is the whole credential — there is no device flow to run and no
// separate refresh — so the only honest check is to mint the JWT the transport
// wants. A session token that cannot mint one is rejected here rather than saved
// as a connection that fails on its first call.
func (rt *routes) devinConnect(w http.ResponseWriter, r *http.Request) {
	space, err := rt.space(r)
	if err != nil {
		httpserver.WriteError(w, r, rt.Log, err)
		return
	}
	var body struct {
		AccountID    string `json:"accountId"`
		SessionToken string `json:"sessionToken"`
	}
	if err := httpserver.ReadJSONManagement(w, r, &body, httpserver.DefaultJSONBodyLimit); err != nil {
		return
	}
	if rt.Devin == nil {
		httpserver.WriteError(w, r, rt.Log, signInUnavailable("Devin"))
		return
	}
	if body.SessionToken == "" {
		httpserver.WriteError(w, r, rt.Log, httpserver.New(http.StatusBadRequest, "INVALID_SECRET",
			"A Devin session token is required."))
		return
	}
	session, err := rt.Devin.FreshSession(r.Context(), body.SessionToken)
	if err != nil || session.UserJWT == "" {
		httpserver.WriteError(w, r, rt.Log, httpserver.New(http.StatusBadRequest, "INVALID_SECRET",
			"That Devin session token could not be signed in."))
		return
	}
	account, err := rt.signInAccount(r, pendingLogin{
		ownerID:     space.OwnerID,
		actorID:     space.ActorID,
		accountID:   body.AccountID,
		billingMode: "plan",
	}, body.SessionToken, "devin", "plan")
	if err != nil {
		httpserver.WriteError(w, r, rt.Log, err)
		return
	}
	rt.syncNewAccount(r.Context(), account.ID)
	fresh, err := rt.Get(r.Context(), space.OwnerID, account.ID)
	if err != nil {
		httpserver.WriteError(w, r, rt.Log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, copilotPollBody{Status: "done", Account: fresh})
}

// signInUnavailable is the refusal of a sign-in the server was built without.
func signInUnavailable(label string) error {
	return httpserver.New(http.StatusServiceUnavailable, "SIGN_IN_UNAVAILABLE",
		label+" sign-in is not configured on this server.")
}
