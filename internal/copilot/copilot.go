// Package copilot holds GitHub Copilot's own protocol: the GitHub device-code
// sign-in that produces a GitHub access token, and the short-lived Copilot
// token that access token has to be exchanged for on every session.
//
// Two tokens matter and they are not interchangeable:
//
//   - the GitHub access token, which is what the sign-in returns and what the
//     account secret stores. It is long-lived.
//   - the Copilot token, which is a semicolon-delimited key=value blob minted
//     from the GitHub token by the copilot_internal token endpoint. It expires
//     in tens of minutes and carries the account's own API host in its
//     `proxy-ep` field.
//
// The chat endpoint lives on the host named by the Copilot token, not on a fixed
// host: an individual plan, a Business plan and an Enterprise plan are served by
// different front doors. Assuming api.individual.githubcopilot.com for everyone
// sends Business and Enterprise accounts to a host that does not serve their
// models, which is why every derived host is read out of the token.
package copilot

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

// GitHub Copilot's public client identity. The device-code client is GitHub's
// own Copilot plugin client, so the token it issues carries the scope the token
// exchange requires.
const (
	// ClientID is the GitHub OAuth app the device flow authorizes against.
	ClientID = "Iv1.b507a08c87ecfe98"
	// Scope is what the device flow asks for. read:user is all the token
	// exchange needs; asking for repository scopes would request far more than a
	// chat connection uses.
	Scope = "read:user"
	// userAgent, editorVersion and pluginVersion are the editor identity the
	// token exchange and the chat host expect. They are kept here and nowhere
	// else; ClientHeaders hands them to the adapter.
	userAgent     = "GitHubCopilotChat/0.35.0"
	editorVersion = "vscode/1.104.1"
	pluginVersion = "copilot-chat/0.35.0"
	integrationID = "vscode-chat"
)

// ClientHeaders are the editor-identity headers every Copilot API call sends,
// so the host gates model availability as it does for a real editor.
func ClientHeaders() map[string]string {
	return map[string]string{
		"Copilot-Integration-Id": integrationID,
		"Editor-Version":         editorVersion,
		"Editor-Plugin-Version":  pluginVersion,
	}
}

// DefaultChatBaseURL is the chat host for a token that names no acceptable
// one.
const DefaultChatBaseURL = "https://api.individual.githubcopilot.com"

// signInTimeout bounds one sign-in request.
const signInTimeout = 20 * time.Second

// Endpoint overrides, so tests can point the flow at a fake GitHub.
const (
	deviceCodeEnv  = "NEOROUTER_COPILOT_DEVICE_CODE_URL"
	accessTokenEnv = "NEOROUTER_COPILOT_ACCESS_TOKEN_URL"
	tokenEnv       = "NEOROUTER_COPILOT_TOKEN_URL"
	chatBaseEnv    = "NEOROUTER_COPILOT_CHAT_BASE_URL"
)

// Messages the flow answers with.
const (
	msgStartFailed = "GitHub did not start a device sign-in. Try again in a moment."
	msgPollFailed  = "GitHub did not answer the sign-in check. Try again in a moment."
	msgNoPlan      = "This GitHub account has no active Copilot plan."
	msgRefused     = "The GitHub sign-in was declined."
	msgNoSignIn    = "This GitHub Copilot connection has no valid sign-in. Connect it again."
	msgRateLimited = "GitHub is limiting requests for this account. Try again in a few minutes."
	msgExchange    = "GitHub Copilot did not issue a token for this account. Try again in a moment."
)

// ErrNoPlan is the failure of a GitHub account that has no Copilot plan.
var ErrNoPlan = errors.New(msgNoPlan)

// ErrNoSignIn is the failure of a connection whose stored GitHub token is
// missing or was revoked.
var ErrNoSignIn = errors.New(msgNoSignIn)

// ErrRateLimited is GitHub limiting the account's requests: temporary, and
// not a sign-in problem.
var ErrRateLimited = errors.New(msgRateLimited)

// SignInError is a sign-in that did not finish, in words for the person.
// Refused is set when the person or GitHub declined it, as opposed to GitHub
// not answering.
type SignInError struct {
	Message string
	Refused bool
	cause   error
}

func (e *SignInError) Error() string { return e.Message }
func (e *SignInError) Unwrap() error { return e.cause }

// DeviceLogin is a started device-code sign-in: the code the person types at
// the verification URL.
type DeviceLogin struct {
	DeviceCode string `json:"deviceCode"`
	UserCode   string `json:"userCode"`
	// VerificationURL is where the code is entered.
	VerificationURL string `json:"verificationUrl"`
	// Interval is how long to wait between polls, in seconds.
	Interval int `json:"interval"`
	// ExpiresInSeconds is how long the code is good for.
	ExpiresInSeconds int `json:"expiresInSeconds"`
}

// Poll statuses.
const (
	StatusPending = "pending"
	// StatusSlowDown is a poll GitHub wants spaced further apart. It is reported
	// apart from StatusPending because a caller that keeps the old interval only
	// collects more slow_down answers and never sees the approval.
	StatusSlowDown = "slow_down"
	StatusDone     = "done"
	StatusExpired  = "expired"
)

// HTTPClient is the request shape the flow calls through: NeoRouter's provider
// HTTP layer, so sign-in calls obey the same outbound rules as every other call.
// An answer that is not 2xx comes back as a Response, not an error, because the
// flow reads GitHub's refusals; only a transport failure is an error.
type HTTPClient interface {
	Request(ctx context.Context, rawURL string, req Request) (*Response, error)
}

// Request is one upstream call, in the shape the provider HTTP layer takes.
type Request struct {
	Method      string
	Headers     http.Header
	Body        string
	ContentType string
	Timeout     time.Duration
}

// Response is an upstream answer: its status, headers and raw body.
type Response struct {
	Status  int
	Headers http.Header
	Body    []byte
}

// Service runs the Copilot sign-in and mints the short-lived tokens. It is one
// long-lived instance, because the adapters that use it are built per request:
// the minted tokens are cached here, per GitHub token, until a minute before
// they expire.
type Service struct {
	// Client is the HTTP layer.
	Client HTTPClient
	// Now is the clock; nil means time.Now.
	Now func() time.Time
	// Getenv reads the endpoint overrides; nil means os.Getenv.
	Getenv func(string) string

	mu     sync.Mutex
	tokens map[string]Token
}

// New builds the sign-in service.
func New(client HTTPClient, getenv func(string) string) *Service {
	return &Service{Client: client, Getenv: getenv}
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// env reads one endpoint override.
func (s *Service) env(name, fallback string) string {
	getenv := s.Getenv
	if getenv == nil {
		getenv = os.Getenv
	}
	if v := strings.TrimSpace(getenv(name)); v != "" {
		return strings.TrimRight(v, "/")
	}
	return fallback
}

// ChatBaseURL is the chat host to use when the token names none.
func (s *Service) ChatBaseURL() string { return s.env(chatBaseEnv, DefaultChatBaseURL) }

// do performs one request. A refusal is a normal answer here; only transport
// failure is an error.
func (s *Service) do(ctx context.Context, method, rawURL string, form url.Values, headers http.Header) (*Response, error) {
	if s.Client == nil {
		return nil, errors.New("no HTTP client is configured for GitHub Copilot")
	}
	req := Request{Method: method, Timeout: signInTimeout, Headers: headers.Clone()}
	if req.Headers == nil {
		req.Headers = http.Header{}
	}
	if form != nil {
		req.Body = form.Encode()
		req.ContentType = "application/x-www-form-urlencoded"
	}
	return s.Client.Request(ctx, rawURL, req)
}

// StartDeviceLogin asks GitHub for a device code.
func (s *Service) StartDeviceLogin(ctx context.Context) (*DeviceLogin, error) {
	headers := http.Header{"Accept": {"application/json"}}
	form := url.Values{"client_id": {ClientID}, "scope": {Scope}}
	response, err := s.do(ctx, http.MethodPost, s.env(deviceCodeEnv, "https://github.com/login/device/code"), form, headers)
	if err != nil {
		return nil, &SignInError{Message: msgStartFailed, cause: err}
	}
	if response.Status < 200 || response.Status >= 300 {
		return nil, &SignInError{Message: msgStartFailed}
	}
	var data struct {
		DeviceCode      string `json:"device_code"`
		UserCode        string `json:"user_code"`
		VerificationURI string `json:"verification_uri"`
		ExpiresIn       int    `json:"expires_in"`
		Interval        int    `json:"interval"`
	}
	if err := json.Unmarshal(response.Body, &data); err != nil || data.DeviceCode == "" || data.UserCode == "" || data.VerificationURI == "" {
		return nil, &SignInError{Message: msgStartFailed}
	}
	interval := data.Interval
	if interval < 1 {
		interval = 5
	}
	expires := data.ExpiresIn
	if expires < 1 {
		expires = 900
	}
	return &DeviceLogin{
		DeviceCode:       data.DeviceCode,
		UserCode:         data.UserCode,
		VerificationURL:  data.VerificationURI,
		Interval:         interval,
		ExpiresInSeconds: expires,
	}, nil
}

// PollDeviceLogin polls a started sign-in once. It reports StatusPending with no
// token until the person approves, then StatusDone with the GitHub access token.
// A code that ran out reports StatusExpired; a declined sign-in is a
// *SignInError with Refused set.
func (s *Service) PollDeviceLogin(ctx context.Context, deviceCode string) (status, accessToken string, err error) {
	headers := http.Header{"Accept": {"application/json"}}
	form := url.Values{
		"client_id":   {ClientID},
		"device_code": {deviceCode},
		"grant_type":  {"urn:ietf:params:oauth:grant-type:device_code"},
	}
	response, err := s.do(ctx, http.MethodPost, s.env(accessTokenEnv, "https://github.com/login/oauth/access_token"), form, headers)
	if err != nil {
		return "", "", &SignInError{Message: msgPollFailed, cause: err}
	}
	if response.Status < 200 || response.Status >= 300 {
		return "", "", &SignInError{Message: msgPollFailed}
	}
	var data struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
	}
	if err := json.Unmarshal(response.Body, &data); err != nil {
		return "", "", &SignInError{Message: msgPollFailed}
	}
	if data.AccessToken != "" {
		return StatusDone, data.AccessToken, nil
	}
	switch data.Error {
	case "authorization_pending", "":
		return StatusPending, "", nil
	case "slow_down":
		// GitHub wants a longer wait between polls. Reporting it as pending would
		// make the caller poll at the original interval, which only earns more
		// slow_down answers, and the approval would never be read.
		return StatusSlowDown, "", nil
	case "expired_token":
		return StatusExpired, "", nil
	}
	// access_denied, and any other refusal GitHub names: the sign-in is over.
	return "", "", &SignInError{Message: msgRefused, Refused: true}
}
