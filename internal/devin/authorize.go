package devin

// The browser sign-in: Devin's CLI OAuth flow with PKCE.
//
// Devin authorises a browser client at app.devin.ai/auth/cli/continue and sends
// the browser back to the redirect_uri with a code. The code plus the PKCE
// verifier is then exchanged at api.devin.ai/auth/cli/token for a session token,
// which is the durable credential the account stores.
//
// The redirect_uri is not ours to choose: Devin only accepts an http address on
// host 127.0.0.1 with path /callback, so a sign-in can only ever come back to a loopback address on the machine that
// opened it. There is no server-side callback to offer: pointing this at a public
// URL is what the SPA answers "invalid redir uri" to. What that means for a router
// somebody reaches over the network is that the callback lands on the person's own
// machine, where nothing is listening, and they paste the address back. The
// verifier therefore cannot live in this process's memory — it would be one
// replica's, and the paste may arrive at another. It is sealed into the state with
// the instance key and travels through Devin instead.

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// LoginTTL is how long a started sign-in stays usable.
const LoginTTL = 15 * time.Minute

// statePurpose tags a sealed state, so no other value sealed with the instance
// key (a stored connection secret, say) can ever be opened as one.
const statePurpose = "devin-sign-in:"

// StateSealer seals and opens the sign-in state with the instance key. The
// instance's secret sealer satisfies it.
type StateSealer interface {
	Seal(plain string) (string, error)
	Open(sealed string) (string, error)
}

// Login is a started sign-in.
type Login struct {
	// State is the sealed value carried through Devin and back.
	State string
	// RedirectURI is where Devin will send the browser: always loopback.
	RedirectURI string
	// AuthURL is where the person is sent to approve the request.
	AuthURL string
	// ExpiresAt is when this sign-in stops being accepted, in unix seconds.
	ExpiresAt int64
}

// PendingState is what a sealed state carries: the verifier and the facts the
// finish needs to work without any server-side memory.
type PendingState struct {
	// Verifier is the PKCE code verifier.
	Verifier string `json:"v"`
	// IssuedAt is when the sign-in began, in unix seconds.
	IssuedAt int64 `json:"t"`
	// AccountID is the connection this sign-in re-keys, when it is not a new one.
	AccountID string `json:"a,omitempty"`
	// OwnerID is the space the sign-in belongs to.
	OwnerID string `json:"o,omitempty"`
	// ActorID is the person who started it.
	ActorID string `json:"u,omitempty"`
}

// Authorize is the sign-in service.
type Authorize struct {
	// Sealer seals the state. A service without one cannot start a sign-in,
	// because the verifier would have nowhere safe to live.
	Sealer StateSealer
	// Now is the clock; nil means time.Now.
	Now func() time.Time
	// WebappURL and APIURL override the endpoints.
	WebappURL string
	APIURL    string
}

// NewAuthorize builds the sign-in service.
func NewAuthorize(sealer StateSealer) *Authorize {
	return &Authorize{Sealer: sealer}
}

// errNoStateKey is the failure of a service built without a sealer.
var errNoStateKey = errors.New("the Devin sign-in has no state key")

func (a *Authorize) now() time.Time {
	if a.Now != nil {
		return a.Now()
	}
	return time.Now()
}

func (a *Authorize) webapp() string {
	if a.WebappURL != "" {
		return strings.TrimRight(a.WebappURL, "/")
	}
	return WebappURL()
}

func (a *Authorize) api() string {
	if a.APIURL != "" {
		return strings.TrimRight(a.APIURL, "/")
	}
	return APIURL()
}

// RedirectURI is where Devin will send the browser. It is always the loopback
// address on the person's own machine, because Devin accepts nothing else.
func (a *Authorize) RedirectURI() string {
	return PasteRedirectURI
}

// randomString is n URL-safe random characters, for the verifier.
func randomString(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("no randomness for the sign-in: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf)[:n], nil
}

// PKCEChallenge is the S256 challenge of one verifier.
func PKCEChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// Begin starts a sign-in for a space and returns the URL to show the person.
func (a *Authorize) Begin(ownerID, actorID, accountID string) (Login, error) {
	if a.Sealer == nil {
		return Login{}, errNoStateKey
	}
	verifier, err := randomString(64)
	if err != nil {
		return Login{}, err
	}
	issued := a.now()
	payload, err := json.Marshal(PendingState{
		Verifier:  verifier,
		IssuedAt:  issued.Unix(),
		OwnerID:   ownerID,
		ActorID:   actorID,
		AccountID: accountID,
	})
	if err != nil {
		return Login{}, fmt.Errorf("the sign-in state could not be built")
	}
	state, err := a.Sealer.Seal(statePurpose + string(payload))
	if err != nil {
		return Login{}, fmt.Errorf("the sign-in state could not be sealed")
	}
	redirect := a.RedirectURI()
	query := url.Values{}
	query.Set("redirect_uri", redirect)
	query.Set("state", state)
	query.Set("prompt", "select_account")
	query.Set("code_challenge", PKCEChallenge(verifier))
	query.Set("code_challenge_method", "S256")
	return Login{
		State:       state,
		RedirectURI: redirect,
		AuthURL:     a.webapp() + "/auth/cli/continue?" + query.Encode(),
		ExpiresAt:   issued.Add(LoginTTL).Unix(),
	}, nil
}

// stateFromCallback pulls the code and state out of what the person pasted.
//
// The browser is sent to a loopback address that nothing is listening on, so the
// address itself is the thing that comes back — full URL, scheme and all, or just
// the query when something stripped the rest.
func stateFromCallback(pasted string) (code, state string) {
	pasted = strings.TrimSpace(pasted)
	if pasted == "" {
		return "", ""
	}
	if parsed, err := url.Parse(pasted); err == nil && parsed.RawQuery != "" {
		q := parsed.Query()
		return q.Get("code"), q.Get("state")
	}
	if parsed, err := url.Parse("http://127.0.0.1/?" + strings.TrimPrefix(pasted, "?")); err == nil {
		q := parsed.Query()
		return q.Get("code"), q.Get("state")
	}
	return "", ""
}

// Finish exchanges a pasted callback for the session token and the space the
// sign-in belongs to, sending the exchange through post.
//
// Everything the exchange needs travels in the state, so this works on any
// replica and across a restart, as long as the instance key has not changed. An
// expired or foreign state is refused rather than exchanged. A refusal Devin
// sends back is opened into the error the person sees: the callback's own
// error and description, which are what the person was already shown.
func (a *Authorize) Finish(ctx context.Context, post Poster, pasted string) (PendingState, string, error) {
	if a.Sealer == nil {
		return PendingState{}, "", errNoStateKey
	}
	code, rawState := stateFromCallback(pasted)
	if refusal := callbackRefusal(pasted); refusal != "" {
		return PendingState{}, "", fmt.Errorf("Devin refused the sign-in: %s", refusal)
	}
	if code == "" || rawState == "" {
		return PendingState{}, "", fmt.Errorf("that address has no code in it, so there is nothing to finish")
	}
	opened, err := a.Sealer.Open(rawState)
	if err != nil || !strings.HasPrefix(opened, statePurpose) {
		// An unsealed or foreign state, or a value sealed for another purpose:
		// either way it was not a sign-in started here.
		return PendingState{}, "", fmt.Errorf("this sign-in was not started by this server, or it expired")
	}
	var pending PendingState
	if err := json.Unmarshal([]byte(strings.TrimPrefix(opened, statePurpose)), &pending); err != nil || pending.Verifier == "" {
		return PendingState{}, "", fmt.Errorf("this sign-in was not started by this server")
	}
	if a.now().Sub(time.Unix(pending.IssuedAt, 0)) > LoginTTL {
		return PendingState{}, "", fmt.Errorf("this sign-in expired. Start it again")
	}
	token, err := a.exchange(ctx, post, code, pending.Verifier)
	if err != nil {
		return PendingState{}, "", err
	}
	return pending, token, nil
}

// callbackRefusal is the error a pasted callback carries when the person or
// Devin declined, kept short.
func callbackRefusal(pasted string) string {
	parsed, err := url.Parse(strings.TrimSpace(pasted))
	if err != nil {
		return ""
	}
	q := parsed.Query()
	refusal := strings.TrimSpace(q.Get("error_description"))
	if refusal == "" {
		refusal = strings.TrimSpace(q.Get("error"))
	}
	if len(refusal) > 200 {
		refusal = refusal[:200]
	}
	return refusal
}

// errExchangeRefused is a code Devin would not trade. Devin's own answer is not
// passed on: it is not written for the person, and may be long.
var errExchangeRefused = errors.New("Devin did not accept that sign-in code. Start the sign-in again")

// exchange trades a code and its verifier for the session token.
func (a *Authorize) exchange(ctx context.Context, post Poster, code, verifier string) (string, error) {
	if post == nil {
		return "", errNoPoster
	}
	payload, err := json.Marshal(map[string]string{
		"code":          code,
		"code_verifier": verifier,
	})
	if err != nil {
		return "", fmt.Errorf("the token request could not be built")
	}
	headers := http.Header{
		"Content-Type": {"application/json"},
		"Accept":       {"application/json"},
	}
	raw, err := post(ctx, a.api()+"/auth/cli/token", payload, headers)
	if err != nil {
		return "", errExchangeRefused
	}
	var body struct {
		Token        string `json:"token"`
		SessionToken string `json:"session_token"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return "", fmt.Errorf("Devin answered with something this server could not read")
	}
	token := body.Token
	if token == "" {
		token = body.SessionToken
	}
	if token == "" {
		return "", fmt.Errorf("Devin did not return a session token")
	}
	return token, nil
}
