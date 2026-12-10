package providers

// The two plan sign-ins outside the shared OAuth flows: GitHub Copilot
// (github.com/login/device) and Devin (a session token pasted from the app).
//
// Copilot follows the same start/poll shape as ChatGPT and Nous, because GitHub
// itself runs a device flow; the only difference is that the GitHub access token
// is not the credential Copilot answers to, so the poll mints a Copilot token
// once to prove the seat works before the connection is stored. Devin's session
// token route is a single verify-and-store call.

import (
	"errors"
	"net/http"

	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neorouter/internal/copilot"
	"github.com/NeoLabs-Systems/neorouter/internal/devin"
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
		httpserver.WriteError(w, r, rt.Log, copilotSignInError(err))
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
		rt.endCopilotLogin(deviceCode)
		httpserver.WriteError(w, r, rt.Log, copilotSignInError(err))
		return
	}
	if status != copilot.StatusDone {
		if status == copilot.StatusExpired {
			rt.endCopilotLogin(deviceCode)
		}
		// slow_down: GitHub asked for a longer interval, so the app must wait;
		// otherwise it keeps polling at the old pace and only earns more of them.
		if status == copilot.StatusSlowDown {
			rt.slowDown(rt.copilotPolls, deviceCode)
			status = copilot.StatusPending
		}
		httpx.WriteJSON(w, http.StatusOK, copilotPollBody{
			Status:   status,
			Interval: rt.pollInterval(rt.copilotPolls, deviceCode),
		})
		return
	}
	// Prove the GitHub account actually has a Copilot seat before it is stored.
	if _, err := rt.Copilot.ExchangeCopilotToken(r.Context(), accessToken); err != nil {
		rt.endCopilotLogin(deviceCode)
		httpserver.WriteError(w, r, rt.Log, copilotSignInError(err))
		return
	}
	rt.endCopilotLogin(deviceCode)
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

// endCopilotLogin drops a finished or failed Copilot sign-in and its interval.
func (rt *routes) endCopilotLogin(deviceCode string) {
	rt.forgetLogin(rt.copilotLogins, deviceCode)
	rt.forgetPoll(rt.copilotPolls, deviceCode)
}

// copilotSignInError tells a Copilot sign-in that did not finish to the person
// in plain words, rather than as an internal error.
func copilotSignInError(err error) error {
	const code = "COPILOT_SIGN_IN_FAILED"
	var signIn *copilot.SignInError
	switch {
	case errors.As(err, &signIn):
		return signInFailed(code, signIn.Refused, signIn.Message)
	case errors.Is(err, copilot.ErrNoPlan), errors.Is(err, copilot.ErrNoSignIn):
		return signInFailed(code, true, err.Error())
	case errors.Is(err, copilot.ErrRateLimited):
		return httpserver.New(http.StatusTooManyRequests, code, err.Error())
	}
	return signInFailed(code, false, "GitHub Copilot did not answer the sign-in. Try again in a moment.")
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
	if err := rt.proveDevinToken(r, body.SessionToken); err != nil {
		httpserver.WriteError(w, r, rt.Log, err)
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

// proveDevinToken mints a JWT from a Devin session token before it is stored. A
// token Devin refuses is the person's to fix (a 400); Devin not answering is a
// 502, so a healthy token is not reported as wrong.
func (rt *routes) proveDevinToken(r *http.Request, sessionToken string) error {
	_, err := rt.Devin.FreshSession(r.Context(), sessionToken, DevinPoster(rt.HTTP, false, ""))
	if err == nil {
		return nil
	}
	if errors.Is(err, devin.ErrNoJWT) || KindOf(err) == KindAuth {
		return httpserver.New(http.StatusBadRequest, "INVALID_SECRET",
			"Devin did not accept that session token. The seat may not have API access.")
	}
	return signInFailed("DEVIN_SIGN_IN_FAILED", false, "Devin did not answer the sign-in. Try again in a moment.")
}

// signInUnavailable is the refusal of a sign-in the server was built without.
func signInUnavailable(label string) error {
	return httpserver.New(http.StatusServiceUnavailable, "SIGN_IN_UNAVAILABLE",
		label+" sign-in is not configured on this server.")
}
