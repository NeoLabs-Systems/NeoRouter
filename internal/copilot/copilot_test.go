package copilot

// The host derivation is what makes one Copilot adapter serve individual,
// Business and Enterprise seats: the minted token names the front door, and the
// adapter rewrites the base URL from it. It is pure, so it is tested directly.

import (
	"strings"
	"testing"
	"time"
)

// timeAt is a clock at one unix-millisecond instant.
func timeAt(millis int64) time.Time { return time.UnixMilli(millis) }

// TestBaseURLFromTokenReadsTheProxyFrontDoor proves the proxy-ep field is what
// names the host, with the proxy label swapped for api.
func TestBaseURLFromTokenReadsTheProxyFrontDoor(t *testing.T) {
	cases := []struct{ name, token, want string }{
		{
			name:  "individual",
			token: "tid=abc;exp=1800000000;sku=monthly_subscriber;proxy-ep=proxy.individual.githubcopilot.com;st=dotcom",
			want:  "https://api.individual.githubcopilot.com",
		},
		{
			name:  "business",
			token: "tid=abc;proxy-ep=proxy.business.githubcopilot.com;st=dotcom",
			want:  "https://api.business.githubcopilot.com",
		},
		{
			name:  "enterprise",
			token: "tid=abc;proxy-ep=proxy.enterprise.githubcopilot.com;st=dotcom",
			want:  "https://api.enterprise.githubcopilot.com",
		},
		{
			name:  "field not first",
			token: "tid=abc;exp=1;proxy-ep=proxy.individual.githubcopilot.com",
			want:  "https://api.individual.githubcopilot.com",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := BaseURLFromToken(testCase.token); got != testCase.want {
				t.Fatalf("BaseURLFromToken = %q, want %q", got, testCase.want)
			}
		})
	}
}

// TestBaseURLFromTokenFallsBack proves a token with no proxy-ep gets the
// documented default rather than an empty or relative host.
func TestBaseURLFromTokenFallsBack(t *testing.T) {
	for _, token := range []string{"", "tid=abc;sku=monthly_subscriber", "garbage"} {
		got := BaseURLFromToken(token)
		if got != ChatBaseURL() {
			t.Fatalf("BaseURLFromToken(%q) = %q, want the default %q", token, got, ChatBaseURL())
		}
		if !strings.HasPrefix(got, "https://") {
			t.Fatalf("default base is not absolute https: %q", got)
		}
	}
}

// TestTokenUsableHonoursTheSafetyMargin proves a token about to expire is not
// treated as usable, so a call does not start with one that dies mid-stream.
func TestTokenUsableHonoursTheSafetyMargin(t *testing.T) {
	now := timeAt(1_800_000_000_000)
	fresh := Token{Value: "tok", ExpiresAt: 1_800_000_000_000 + 3_600_000}
	if !fresh.Usable(now) {
		t.Fatal("a token an hour from expiry was refused")
	}
	if (Token{Value: "tok", ExpiresAt: 1_800_000_000_000 + 1_000}).Usable(now) {
		t.Fatal("a token about to expire was accepted")
	}
	if (Token{Value: "", ExpiresAt: 1_800_000_000_000 + 3_600_000}).Usable(now) {
		t.Fatal("a token with no value was accepted")
	}
}
