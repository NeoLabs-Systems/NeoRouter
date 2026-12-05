package devin

// The browser sign-in: Devin's CLI OAuth flow with PKCE.
//
// Devin authorises a browser client at app.devin.ai/auth/cli/continue and sends
// the browser back to the redirect_uri with a code. The code plus the PKCE
// verifier is then exchanged at api.devin.ai/auth/cli/token for a session token,
// which is the durable credential the account stores.
//
// The redirect_uri is not ours to choose. Devin's own bundle gates it in rg():
//
//	url.protocol === "http:" && url.hostname === "127.0.0.1" && url.pathname === "/callback"
//
// so a sign-in can only ever come back to a loopback address on the machine that
// opened it. There is no server-side callback to offer: pointing this at a public
// URL is what the SPA answers "invalid redir uri" to. What that means for a router
// somebody reaches over the network is that the callback lands on the person's own
// machine, where nothing is listening, and they paste the address back. The
// verifier therefore cannot live in this process's memory — it would be one
// replica's, and the paste may arrive at another. It is sealed into the state with
// the instance key and travels through Devin instead.

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/secretbox"
)

// LoginTTL is how long a started sign-in stays usable.
const LoginTTL = 15 * time.Minute

// ServeCallbackPath is kept for the address Devin sends the browser to when this
// server happens to be the one on loopback — a desktop install reached at
// 127.0.0.1. A router reached over the network never sees the callback.
const ServeCallbackPath = "/api/v1/providers/devin/callback"

// StatePrefix marks a sealed state. It is the same prefix the sealer uses, because
// it is the same box: the state is sealed with the instance key, and a value with
// another prefix was not produced here.
const StatePrefix = "enc:v1:"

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

// pendingState is what a sealed state carries: the verifier and the facts the
// finish needs to work without any server-side memory.
type pendingState struct {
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
	// Client is the HTTP client the exchange uses; nil builds one.
	Client *http.Client
	// Now is the clock; nil means time.Now.
	Now func() time.Time
	// WebappURL and APIURL override the endpoints.
	WebappURL string
	APIURL    string

	mu  sync.Mutex
	box *secretbox.Box
}

// NewAuthorize builds the sign-in service.
func NewAuthorize(client *http.Client) *Authorize {
	return &Authorize{Client: client}
}

// Box is the sealer for state, set once at startup. A service with no box cannot
// start a sign-in, because the verifier would have nowhere safe to live.
func (a *Authorize) Box() (*secretbox.Box, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.box == nil {
		return nil, fmt.Errorf("the Devin sign-in has no state key")
	}
	return a.box, nil
}

// SetBox installs the sealer used for state.
func (a *Authorize) SetBox(box *secretbox.Box) {
	a.mu.Lock()
	a.box = box
	a.mu.Unlock()
}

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
func randomString(n int) string {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return strings.Repeat("0", n)
	}
	return base64.RawURLEncoding.EncodeToString(buf)[:n]
}

// PKCEChallenge is the S256 challenge of one verifier.
func PKCEChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// Begin starts a sign-in for a space and returns the URL to show the person.
func (a *Authorize) Begin(ownerID, actorID, accountID string) (Login, error) {
	box, err := a.Box()
	if err != nil {
		return Login{}, err
	}
	redirect := a.RedirectURI()
	verifier := randomString(64)
	issued := a.now()
	sealed, err := box.Seal(string(mustJSON(pendingState{
		Verifier:  verifier,
		IssuedAt:  issued.Unix(),
		OwnerID:   ownerID,
		ActorID:   actorID,
		AccountID: accountID,
	})))
	if err != nil {
		return Login{}, fmt.Errorf("the sign-in state could not be sealed")
	}
	// The box's own output already carries the prefix; the state is that value.
	state := sealed
	if !strings.HasPrefix(state, StatePrefix) {
		state = StatePrefix + state
	}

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
// sign-in belongs to.
//
// Everything the exchange needs travels in the state, so this works on any
// replica and across a restart, as long as the instance key has not changed. An
// expired or foreign state is refused rather than exchanged.
func (a *Authorize) Finish(ctx context.Context, pasted, errorCode, errorDescription string) (pendingState, string, error) {
	// Fail early on a missing key, before reporting anything about the callback.
	if _, err := a.Box(); err != nil {
		return pendingState{}, "", err
	}
	code, rawState := stateFromCallback(pasted)
	return a.finish(ctx, code, rawState, errorCode, errorDescription)
}

// finish is the exchange itself, once the code and state are known.
func (a *Authorize) finish(ctx context.Context, code, state, errorCode, errorDescription string) (pendingState, string, error) {
	box, err := a.Box()
	if err != nil {
		return pendingState{}, "", err
	}
	if errorCode != "" {
		if errorDescription != "" {
			return pendingState{}, "", fmt.Errorf("Devin refused the sign-in: %s", errorDescription)
		}
		return pendingState{}, "", fmt.Errorf("Devin refused the sign-in: %s", errorCode)
	}
	if code == "" || state == "" {
		return pendingState{}, "", fmt.Errorf("that address has no code in it, so there is nothing to finish")
	}
	// The box writes and checks its own prefix; hand it exactly what it produced.
	opened, err := box.OpenSealed(state)
	if err != nil {
		// An unsealed or foreign state is either an old-format paste or someone
		// else's sign-in; either way it cannot be finished here.
		return pendingState{}, "", fmt.Errorf("this sign-in was not started by this server, or it expired")
	}
	var pending pendingState
	if err := json.Unmarshal([]byte(opened), &pending); err != nil {
		return pendingState{}, "", fmt.Errorf("this sign-in was not started by this server")
	}
	if pending.Verifier == "" {
		return pendingState{}, "", fmt.Errorf("this sign-in was not started by this server")
	}
	if time.Since(time.Unix(pending.IssuedAt, 0)) > LoginTTL {
		return pendingState{}, "", fmt.Errorf("this sign-in expired. Start it again")
	}
	token, err := a.exchange(ctx, code, pending.Verifier)
	if err != nil {
		return pendingState{}, "", err
	}
	return pending, token, nil
}

// exchange trades a code and its verifier for the session token.
func (a *Authorize) exchange(ctx context.Context, code, verifier string) (string, error) {
	payload, err := json.Marshal(map[string]string{
		"code":          code,
		"code_verifier": verifier,
	})
	if err != nil {
		return "", fmt.Errorf("the token request could not be built")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		a.api()+"/auth/cli/token", bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("the token request could not be built")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	client := a.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("Devin could not be reached to finish the sign-in")
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("Devin refused the code (%d): %s", resp.StatusCode, strings.TrimSpace(string(raw)))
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

// mustJSON marshals a state payload, which cannot fail for these fields.
func mustJSON(v any) []byte {
	raw, err := json.Marshal(v)
	if err != nil {
		return []byte("{}")
	}
	return raw
}
