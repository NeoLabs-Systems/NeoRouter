package copilot

// The host derivation is what makes one Copilot adapter serve individual,
// Business and Enterprise seats, and the token cache is what keeps a busy
// conversation from minting a token per request. Both are tested here against
// a fake HTTP layer.

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// timeAt is a clock at one unix-millisecond instant.
func timeAt(millis int64) time.Time { return time.UnixMilli(millis) }

// TestBaseURLFromTokenReadsTheProxyFrontDoor proves the proxy-ep field is what
// names the host, with the proxy label swapped for api.
func TestBaseURLFromTokenReadsTheProxyFrontDoor(t *testing.T) {
	cases := []struct{ name, token, want string }{
		{"individual", "tid=abc;exp=1800000000;sku=monthly_subscriber;proxy-ep=proxy.individual.githubcopilot.com;st=dotcom", "https://api.individual.githubcopilot.com"},
		{"business", "tid=abc;proxy-ep=proxy.business.githubcopilot.com;st=dotcom", "https://api.business.githubcopilot.com"},
		{"enterprise", "tid=abc;proxy-ep=proxy.enterprise.githubcopilot.com;st=dotcom", "https://api.enterprise.githubcopilot.com"},
		{"field not first", "tid=abc;exp=1;proxy-ep=proxy.individual.githubcopilot.com", "https://api.individual.githubcopilot.com"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := BaseURLFromToken(testCase.token, DefaultChatBaseURL); got != testCase.want {
				t.Fatalf("BaseURLFromToken = %q, want %q", got, testCase.want)
			}
		})
	}
}

// TestBaseURLFromTokenOnlyFollowsCopilotHosts proves a token cannot point the
// chat traffic, and the bearer with it, anywhere but an https Copilot host.
func TestBaseURLFromTokenOnlyFollowsCopilotHosts(t *testing.T) {
	for _, token := range []string{
		"",
		"tid=abc;sku=monthly_subscriber",
		"tid=abc;proxy-ep=proxy.evil.example.com",
		"tid=abc;proxy-ep=githubcopilot.com.evil.example",
		"tid=abc;proxy-ep=http://proxy.individual.githubcopilot.com",
		"tid=abc;proxy-ep=proxy.individual.githubcopilot.com:8443",
		"tid=abc;proxy-ep=127.0.0.1",
	} {
		if got := BaseURLFromToken(token, DefaultChatBaseURL); got != DefaultChatBaseURL {
			t.Fatalf("BaseURLFromToken(%q) = %q, want the default", token, got)
		}
	}
}

// TestTokenUsableHonoursTheRefreshMargin proves a token about to expire is not
// treated as usable, so a call does not start with one that dies mid-stream.
func TestTokenUsableHonoursTheRefreshMargin(t *testing.T) {
	now := timeAt(1_800_000_000_000)
	if !(Token{Value: "tok", ExpiresAt: 1_800_000_000_000 + 3_600_000}).Usable(now) {
		t.Fatal("a token an hour from expiry was refused")
	}
	if (Token{Value: "tok", ExpiresAt: 1_800_000_000_000 + 30_000}).Usable(now) {
		t.Fatal("a token about to expire was accepted")
	}
	if (Token{Value: "", ExpiresAt: 1_800_000_000_000 + 3_600_000}).Usable(now) {
		t.Fatal("a token with no value was accepted")
	}
}

// fakeGitHub answers every request with one canned response and counts calls.
type fakeGitHub struct {
	calls    atomic.Int32
	lastURL  atomic.Value
	response func() *Response
}

func (f *fakeGitHub) Request(_ context.Context, rawURL string, _ Request) (*Response, error) {
	f.calls.Add(1)
	f.lastURL.Store(rawURL)
	return f.response(), nil
}

func tokenAnswer(expiresAt int64) func() *Response {
	return func() *Response {
		return &Response{Status: 200, Headers: http.Header{}, Body: []byte(
			`{"token":"tid=1;proxy-ep=proxy.business.githubcopilot.com","expires_at":` + itoa(expiresAt) + `}`)}
	}
}

func itoa(n int64) string {
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

// TestExchangeIsCachedUntilAMinuteBeforeExpiry proves one mint serves every
// call until the token is about to lapse.
func TestExchangeIsCachedUntilAMinuteBeforeExpiry(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	fake := &fakeGitHub{response: tokenAnswer(now.Add(10 * time.Minute).Unix())}
	service := New(fake, nil)
	service.Now = func() time.Time { return now }
	for range 3 {
		token, err := service.ExchangeCopilotToken(context.Background(), "gh-token")
		if err != nil {
			t.Fatalf("exchange: %v", err)
		}
		if token.BaseURL != "https://api.business.githubcopilot.com" {
			t.Fatalf("base = %q", token.BaseURL)
		}
	}
	if got := fake.calls.Load(); got != 1 {
		t.Fatalf("minted %d times, want 1", got)
	}
	now = now.Add(9*time.Minute + 30*time.Second)
	if _, err := service.ExchangeCopilotToken(context.Background(), "gh-token"); err != nil {
		t.Fatalf("exchange: %v", err)
	}
	if got := fake.calls.Load(); got != 2 {
		t.Fatalf("a token in its last minute was reused (%d mints)", got)
	}
	if _, err := service.ExchangeCopilotToken(context.Background(), "other-gh-token"); err != nil {
		t.Fatalf("exchange: %v", err)
	}
	if got := fake.calls.Load(); got != 3 {
		t.Fatalf("another GitHub token reused a cached Copilot token (%d mints)", got)
	}
}

// TestExchangeReadsTheRefusal proves a rate limit is not read as a missing
// plan, and a revoked sign-in is told apart from both.
func TestExchangeReadsTheRefusal(t *testing.T) {
	cases := []struct {
		name     string
		response *Response
		want     error
	}{
		{"no plan", &Response{Status: 403, Headers: http.Header{}, Body: []byte(`{"message":"Resource not accessible"}`)}, ErrNoPlan},
		{"not found", &Response{Status: 404, Headers: http.Header{}}, ErrNoPlan},
		{"revoked", &Response{Status: 401, Headers: http.Header{}}, ErrNoSignIn},
		{"limit header", &Response{Status: 403, Headers: http.Header{"X-Ratelimit-Remaining": {"0"}}}, ErrRateLimited},
		{"limit message", &Response{Status: 403, Headers: http.Header{}, Body: []byte(`{"message":"API rate limit exceeded"}`)}, ErrRateLimited},
		{"429", &Response{Status: 429, Headers: http.Header{}}, ErrRateLimited},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service := New(&fakeGitHub{response: func() *Response { return testCase.response }}, nil)
			_, err := service.ExchangeCopilotToken(context.Background(), "gh-token")
			if !errors.Is(err, testCase.want) {
				t.Fatalf("err = %v, want %v", err, testCase.want)
			}
		})
	}
}

// TestOverridesAreReadThroughTheInjectedGetenv proves the endpoint overrides
// come from the service's getenv, not the process environment.
func TestOverridesAreReadThroughTheInjectedGetenv(t *testing.T) {
	fake := &fakeGitHub{response: func() *Response {
		return &Response{Status: 200, Headers: http.Header{}, Body: []byte(`{"token":"tid=1","expires_at":4000000000}`)}
	}}
	service := New(fake, func(name string) string {
		switch name {
		case tokenEnv:
			return "http://fake.test/token"
		case chatBaseEnv:
			return "http://fake.test/chat/"
		}
		return ""
	})
	token, err := service.Exchange(context.Background(), "gh-token")
	if err != nil {
		t.Fatalf("exchange: %v", err)
	}
	if got, _ := fake.lastURL.Load().(string); got != "http://fake.test/token" {
		t.Fatalf("token URL = %q", got)
	}
	if token.BaseURL != "http://fake.test/chat" {
		t.Fatalf("a token without proxy-ep should use the overridden chat base, got %q", token.BaseURL)
	}
}

// TestPollReportsADeclinedSignIn proves access_denied ends the sign-in as a
// refusal the route can word for the person.
func TestPollReportsADeclinedSignIn(t *testing.T) {
	service := New(&fakeGitHub{response: func() *Response {
		return &Response{Status: 200, Headers: http.Header{}, Body: []byte(`{"error":"access_denied","error_description":"The user has denied your application access."}`)}
	}}, nil)
	_, _, err := service.PollDeviceLogin(context.Background(), "device")
	var signIn *SignInError
	if !errors.As(err, &signIn) || !signIn.Refused {
		t.Fatalf("err = %v, want a refused SignInError", err)
	}
	if strings.Contains(err.Error(), "denied your application") {
		t.Fatalf("err = %v passes GitHub's own wording through", err)
	}
}
