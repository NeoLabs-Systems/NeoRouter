package copilot

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// refreshMargin is how long before expiry a Copilot token counts as already
// dead, so a token that would expire mid-request is never sent.
const refreshMargin = time.Minute

// defaultTokenLife is assumed for a token whose answer states no expiry.
const defaultTokenLife = 25 * time.Minute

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
	return time.UnixMilli(t.ExpiresAt).Sub(now) > refreshMargin
}

// ExchangeCopilotToken is the Copilot token for one GitHub access token: the
// cached one while it is usable, a freshly minted one otherwise.
func (s *Service) ExchangeCopilotToken(ctx context.Context, githubToken string) (*Token, error) {
	githubToken = strings.TrimSpace(githubToken)
	if githubToken == "" {
		return nil, ErrNoSignIn
	}
	now := s.now()
	s.mu.Lock()
	if cached, ok := s.tokens[githubToken]; ok && cached.Usable(now) {
		s.mu.Unlock()
		return &cached, nil
	}
	s.mu.Unlock()

	minted, err := s.Exchange(ctx, githubToken)
	if err != nil {
		if err == ErrNoSignIn || err == ErrNoPlan {
			s.Forget(githubToken)
		}
		return nil, err
	}
	s.mu.Lock()
	if s.tokens == nil {
		s.tokens = map[string]Token{}
	}
	// Drop dead entries while the lock is held, so tokens of removed
	// connections do not stay in memory.
	for key, cached := range s.tokens {
		if !cached.Usable(now) {
			delete(s.tokens, key)
		}
	}
	s.tokens[githubToken] = *minted
	s.mu.Unlock()
	return minted, nil
}

// Forget drops the cached Copilot token of one GitHub token, so the next call
// mints afresh. Used when the chat host refuses a token that has not lapsed.
func (s *Service) Forget(githubToken string) {
	s.mu.Lock()
	delete(s.tokens, strings.TrimSpace(githubToken))
	s.mu.Unlock()
}

// Exchange mints a Copilot token from a GitHub access token, always asking
// GitHub. Callers want ExchangeCopilotToken, which caches.
//
// A 401 is a revoked or expired GitHub sign-in. A 403 or 404 is an account
// without a Copilot plan, unless GitHub says it is limiting the account's
// requests, which is temporary and says nothing about the plan.
func (s *Service) Exchange(ctx context.Context, githubToken string) (*Token, error) {
	if strings.TrimSpace(githubToken) == "" {
		return nil, ErrNoSignIn
	}
	headers := http.Header{
		"Accept":     {"application/json"},
		"User-Agent": {userAgent},
		// GitHub's token endpoint takes the classic `token` scheme, not Bearer.
		"Authorization": {"token " + githubToken},
	}
	for name, value := range ClientHeaders() {
		headers.Set(name, value)
	}
	response, err := s.do(ctx, http.MethodGet, s.env(tokenEnv, "https://api.github.com/copilot_internal/v2/token"), nil, headers)
	if err != nil {
		return nil, fmt.Errorf("GitHub Copilot did not answer the token exchange: %w", err)
	}
	switch status := response.Status; {
	case status == http.StatusTooManyRequests || rateLimited(response):
		return nil, ErrRateLimited
	case status == http.StatusUnauthorized:
		return nil, ErrNoSignIn
	case status == http.StatusForbidden || status == http.StatusNotFound:
		return nil, ErrNoPlan
	case status < 200 || status >= 300:
		return nil, fmt.Errorf("%s (HTTP %d)", msgExchange, status)
	}
	var data struct {
		Token     string `json:"token"`
		ExpiresAt any    `json:"expires_at"`
	}
	if err := json.Unmarshal(response.Body, &data); err != nil || data.Token == "" {
		return nil, fmt.Errorf("%s", msgExchange)
	}
	expires := expiresAtMillis(data.ExpiresAt)
	if expires == 0 {
		// Without a stated expiry, assume the endpoint's usual short window
		// rather than caching forever.
		expires = s.now().Add(defaultTokenLife).UnixMilli()
	}
	return &Token{
		Value:     data.Token,
		ExpiresAt: expires,
		BaseURL:   BaseURLFromToken(data.Token, s.ChatBaseURL()),
	}, nil
}

// rateLimited reports whether a refusal is GitHub limiting requests rather
// than judging the account: a spent rate-limit header, or a message saying so.
func rateLimited(response *Response) bool {
	if response.Status != http.StatusForbidden && response.Status != http.StatusTooManyRequests {
		return false
	}
	if response.Headers.Get("X-RateLimit-Remaining") == "0" || response.Headers.Get("Retry-After") != "" {
		return true
	}
	lowered := strings.ToLower(string(response.Body))
	return strings.Contains(lowered, "rate limit") || strings.Contains(lowered, "abuse detection")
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

// copilotDomain is the only domain a token may point the chat traffic at.
const copilotDomain = "githubcopilot.com"

// BaseURLFromToken reads the chat host out of a Copilot token's proxy-ep. The
// token names the proxy front door (proxy.individual.githubcopilot.com); the API
// lives at the same host with the proxy label swapped for api. Only an https
// host under githubcopilot.com is accepted: anything else, or a token with no
// proxy-ep, gets fallback, so a token can never send a GitHub bearer elsewhere.
func BaseURLFromToken(token, fallback string) string {
	match := proxyEntry.FindStringSubmatch(strings.TrimSpace(token))
	if len(match) < 2 {
		return fallback
	}
	raw := strings.TrimSpace(match[1])
	if !strings.Contains(raw, "://") {
		// The token carries a scheme-less host; the API is always TLS.
		raw = "https://" + raw
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.User != nil || parsed.Port() != "" {
		return fallback
	}
	host := strings.ToLower(parsed.Hostname())
	if host != copilotDomain && !strings.HasSuffix(host, "."+copilotDomain) {
		return fallback
	}
	if strings.HasPrefix(host, "proxy.") {
		host = "api." + strings.TrimPrefix(host, "proxy.")
	}
	return "https://" + host
}
