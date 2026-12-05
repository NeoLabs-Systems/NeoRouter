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
	"fmt"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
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
	// UserAgent is the editor identity GitHub expects on Copilot API calls. The
	// token exchange refuses requests without a recognized editor agent.
	UserAgent = "GitHubCopilotChat/0.35.0"
	// EditorVersion and PluginVersion are sent alongside the agent so the host
	// can gate model availability the way it does for a real editor.
	EditorVersion = "vscode/1.104.1"
	PluginVersion = "copilot-chat/0.35.0"
)

// DefaultChatBaseURL is the fallback chat host for a token that does not name
// one. Always prefer the host the token carries.
const DefaultChatBaseURL = "https://api.individual.githubcopilot.com"

// tokenSafetyMargin is how long before expiry a Copilot token counts as already
// dead, so a token that would expire mid-request is never sent.
const tokenSafetyMargin = 5 * time.Minute

// oauthTimeout bounds one sign-in request.
const oauthTimeout = 20 * time.Second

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
	msgNoTokens    = "GitHub did not issue a token for this sign-in."
	msgNoPlan      = "This GitHub account has no active Copilot plan, or its access was revoked."
	msgRefused     = "GitHub refused the sign-in."
	msgNoSignIn    = "This GitHub Copilot connection has no valid sign-in. Connect it again."
)

// ErrNoPlan is the failure of a GitHub account that has no Copilot plan, or
// whose sign-in was revoked.
var ErrNoPlan = errors.New(msgNoPlan)

// ErrNoSignIn is the failure of a connection whose stored secret is not a
// sign-in this flow can use.
var ErrNoSignIn = errors.New(msgNoSignIn)

// DeviceCodeURL is where a sign-in is started.
func DeviceCodeURL() string {
	if v := strings.TrimSpace(os.Getenv(deviceCodeEnv)); v != "" {
		return v
	}
	return "https://github.com/login/device/code"
}

// AccessTokenURL is where a device sign-in is polled for its token.
func AccessTokenURL() string {
	if v := strings.TrimSpace(os.Getenv(accessTokenEnv)); v != "" {
		return v
	}
	return "https://github.com/login/oauth/access_token"
}

// TokenURL mints the short-lived Copilot token from a GitHub access token.
func TokenURL() string {
	if v := strings.TrimSpace(os.Getenv(tokenEnv)); v != "" {
		return v
	}
	return "https://api.github.com/copilot_internal/v2/token"
}

// ChatBaseURL is the chat host to use when nothing better is known.
func ChatBaseURL() string {
	if v := strings.TrimSpace(os.Getenv(chatBaseEnv)); v != "" {
		return strings.TrimRight(v, "/")
	}
	return DefaultChatBaseURL
}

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

// Token is a minted Copilot token and the host it names.
type Token struct {
	// Value is the bearer the chat host expects.
	Value string `json:"token"`
	// ExpiresAt is when Value stops working, in unix milliseconds.
	ExpiresAt int64 `json:"expiresAt"`
	// BaseURL is the chat host that minted this token.
	BaseURL string `json:"baseUrl"`
}

// Usable reports whether the token can still be sent.
func (t Token) Usable(now time.Time) bool {
	if t.Value == "" {
		return false
	}
	return time.UnixMilli(t.ExpiresAt).Sub(now) > tokenSafetyMargin
}

// HTTPClient is the request shape the flow calls through: NeoRouter's provider
// HTTP layer, so sign-in calls obey the same outbound rules as every other call.
type HTTPClient interface {
	Request(ctx context.Context, rawURL string, req Request) (*Response, error)
}

// Request is one upstream call, in the shape the provider HTTP layer takes.
type Request struct {
	Method      string
	Headers     http.Header
	JSON        any
	Body        string
	ContentType string
	Timeout     time.Duration
}

// Response is a decoded upstream answer.
type Response struct {
	Status  int
	Headers http.Header
	Data    any
}

// Service runs the Copilot sign-in and mints the short-lived tokens. It holds no
// per-account state beyond the client, because a Copilot token is cheap to mint
// and stateless: the account row keeps the GitHub token, which is the durable
// credential.
type Service struct {
	// Client is the HTTP layer; nil builds one with a sign-in timeout.
	Client HTTPClient
	// Now is the clock; nil means time.Now.
	Now func() time.Time
	// Getenv reads the endpoint overrides; nil means os.Getenv.
	Getenv func(string) string
}

// New builds the sign-in service.
func New(client HTTPClient) *Service { return &Service{Client: client} }

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Service) client() HTTPClient { return s.Client }

// do performs one sign-in request and returns the status and body. A refusal is
// a normal answer here, because a poll reads it; only transport failure is an
// error.
func (s *Service) do(ctx context.Context, method, rawURL string, form url.Values, headers http.Header) (int, []byte, error) {
	req := Request{Method: method, Timeout: oauthTimeout}
	if headers != nil {
		req.Headers = headers.Clone()
	} else {
		req.Headers = http.Header{}
	}
	if form != nil {
		req.Body = form.Encode()
		req.ContentType = "application/x-www-form-urlencoded"
	}
	response, err := s.client().Request(ctx, rawURL, req)
	if err != nil {
		return 0, nil, err
	}
	raw, _ := json.Marshal(response.Data)
	return response.Status, raw, nil
}

// StartDeviceLogin asks GitHub for a device code.
func (s *Service) StartDeviceLogin(ctx context.Context) (*DeviceLogin, error) {
	headers := http.Header{"Accept": {"application/json"}}
	form := url.Values{"client_id": {ClientID}, "scope": {Scope}}
	status, raw, err := s.do(ctx, http.MethodPost, DeviceCodeURL(), form, headers)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", msgStartFailed, err)
	}
	if status < 200 || status >= 300 {
		return nil, fmt.Errorf("%s (HTTP %d)", msgStartFailed, status)
	}
	var data struct {
		DeviceCode      string `json:"device_code"`
		UserCode        string `json:"user_code"`
		VerificationURI string `json:"verification_uri"`
		ExpiresIn       int    `json:"expires_in"`
		Interval        int    `json:"interval"`
	}
	if err := json.Unmarshal(raw, &data); err != nil || data.DeviceCode == "" || data.UserCode == "" || data.VerificationURI == "" {
		return nil, fmt.Errorf("%s: GitHub answered without a code", msgStartFailed)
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
// A code that ran out reports StatusExpired; a refusal is an error.
func (s *Service) PollDeviceLogin(ctx context.Context, deviceCode string) (status, accessToken string, err error) {
	headers := http.Header{"Accept": {"application/json"}}
	form := url.Values{
		"client_id":   {ClientID},
		"device_code": {deviceCode},
		"grant_type":  {"urn:ietf:params:oauth:grant-type:device_code"},
	}
	code, raw, err := s.do(ctx, http.MethodPost, AccessTokenURL(), form, headers)
	if err != nil {
		return "", "", fmt.Errorf("GitHub did not answer the sign-in poll: %w", err)
	}
	if code < 200 || code >= 300 {
		return "", "", fmt.Errorf("GitHub refused the sign-in poll (HTTP %d)", code)
	}
	var data struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
		Description string `json:"error_description"`
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		return "", "", fmt.Errorf("GitHub answered the sign-in poll unexpectedly")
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
		// slow_down answers — the approval would never be read.
		return StatusSlowDown, "", nil
	case "expired_token":
		return StatusExpired, "", nil
	case "access_denied":
		return "", "", errors.New(msgRefused)
	}
	if data.Description != "" {
		return "", "", fmt.Errorf("%s: %s", msgRefused, data.Description)
	}
	return "", "", fmt.Errorf("%s (%s)", msgRefused, data.Error)
}

// Exchange trades a GitHub access token for a Copilot token.
func (s *Service) Exchange(ctx context.Context, githubToken string) (*Token, error) {
	if strings.TrimSpace(githubToken) == "" {
		return nil, ErrNoSignIn
	}
	headers := http.Header{
		"Accept":     {"application/json"},
		"User-Agent": {UserAgent},
		// GitHub's token endpoint takes the classic `token` scheme, not Bearer.
		"Authorization": {"token " + githubToken},
	}
	status, raw, err := s.do(ctx, http.MethodGet, TokenURL(), nil, headers)
	if err != nil {
		return nil, fmt.Errorf("GitHub Copilot did not answer the token exchange: %w", err)
	}
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		// A 401/403 here is the account itself: no Copilot plan, or the token
		// was revoked. Saying so beats reporting a generic failure.
		return nil, ErrNoPlan
	case status < 200 || status >= 300:
		return nil, fmt.Errorf("GitHub Copilot refused the token exchange (HTTP %d)", status)
	}
	var data struct {
		Token     string `json:"token"`
		ExpiresAt any    `json:"expires_at"`
	}
	if err := json.Unmarshal(raw, &data); err != nil || data.Token == "" {
		return nil, fmt.Errorf("GitHub Copilot issued no token for this account")
	}
	expires := expiresAtMillis(data.ExpiresAt)
	if expires == 0 {
		// Without a stated expiry, assume the short window the endpoint is
		// documented for rather than caching forever.
		expires = s.now().Add(25 * time.Minute).UnixMilli()
	}
	return &Token{
		Value:     data.Token,
		ExpiresAt: expires,
		BaseURL:   BaseURLFromToken(data.Token),
	}, nil
}

// expiresAtMillis reads expires_at, accepting seconds or milliseconds and either
// a number or a numeric string.
func expiresAtMillis(value any) int64 {
	var n int64
	switch v := value.(type) {
	case float64:
		n = int64(v)
	case string:
		if parsed, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil {
			n = parsed
		}
	}
	if n <= 0 {
		return 0
	}
	// GitHub states seconds; anything this large is already milliseconds.
	if n > 10_000_000_000 {
		return n
	}
	return n * 1000
}

// proxyEntry matches the proxy-ep field of a Copilot token.
var proxyEntry = regexp.MustCompile(`(?i)(?:^|;)\s*proxy-ep=([^;\s]+)`)

// ExchangeCopilotToken is the adapter-facing form of Exchange: the minted token
// for one GitHub access token. It exists so the adapters package depends on one
// small interface rather than on this service's whole surface.
func (s *Service) ExchangeCopilotToken(ctx context.Context, githubToken string) (*Token, error) {
	if strings.TrimSpace(githubToken) == "" {
		return nil, fmt.Errorf("this Copilot connection has no GitHub access token")
	}
	return s.Exchange(ctx, githubToken)
}

// BaseURLFromToken reads the chat host out of a Copilot token's proxy-ep. The
// token names the proxy front door (proxy.individual.githubcopilot.com); the API
// lives at the same host with the proxy label swapped for api.
func BaseURLFromToken(token string) string {
	match := proxyEntry.FindStringSubmatch(strings.TrimSpace(token))
	if len(match) < 2 {
		return ChatBaseURL()
	}
	host := strings.TrimSpace(match[1])
	host = strings.TrimPrefix(host, "https://")
	host = strings.TrimPrefix(host, "http://")
	host = strings.TrimRight(host, "/")
	if strings.HasPrefix(strings.ToLower(host), "proxy.") {
		host = "api." + host[len("proxy."):]
	}
	if host == "" {
		return ChatBaseURL()
	}
	// The token carries a scheme-less host; the API is always TLS.
	return "https://" + host
}
