package devin

// The browser sign-in: what the router promises, and what it refuses.

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/secretbox"
)

func newService(t *testing.T) *Authorize {
	t.Helper()
	a := NewAuthorize(nil)
	box, err := secretbox.New(StatePrefix, "test-key-material")
	if err != nil {
		t.Fatalf("secretbox.New: %v", err)
	}
	a.SetBox(box)
	return a
}

// queryOf pulls one parameter out of the started link.
func queryOf(t *testing.T, authURL, key string) string {
	t.Helper()
	parsed, err := url.Parse(authURL)
	if err != nil {
		t.Fatalf("parse auth url: %v", err)
	}
	return parsed.Query().Get(key)
}

func TestBeginTargetsTheLoopbackCallback(t *testing.T) {
	a := newService(t)
	login, err := a.Begin("owner-1", "actor-1", "")
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	// Devin accepts nothing but this address, so a public one is never offered.
	if got := queryOf(t, login.AuthURL, "redirect_uri"); got != "http://127.0.0.1:59653/callback" {
		t.Fatalf("redirect_uri = %q, want the loopback callback", got)
	}
	if login.RedirectURI != "http://127.0.0.1:59653/callback" {
		t.Fatalf("RedirectURI = %q", login.RedirectURI)
	}
}

func TestBeginUsesPKCES256(t *testing.T) {
	a := newService(t)
	login, err := a.Begin("owner-1", "actor-1", "")
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	if got := queryOf(t, login.AuthURL, "code_challenge_method"); got != "S256" {
		t.Fatalf("code_challenge_method = %q", got)
	}
	if challenge := queryOf(t, login.AuthURL, "code_challenge"); challenge == "" {
		t.Fatal("no code challenge in the link")
	}
	if queryOf(t, login.AuthURL, "state") == "" {
		t.Fatal("no state in the link")
	}
}

func TestBeginSealsTheState(t *testing.T) {
	a := newService(t)
	login, err := a.Begin("owner-1", "actor-1", "account-9")
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	if !strings.HasPrefix(login.State, StatePrefix) {
		t.Fatalf("state = %q, want the sealer's prefix", login.State)
	}
	box, _ := a.Box()
	opened, err := box.OpenSealed(login.State)
	if err != nil {
		t.Fatalf("the state does not open with this key: %v", err)
	}
	var pending pendingState
	if err := json.Unmarshal([]byte(opened), &pending); err != nil {
		t.Fatalf("state is not JSON: %v", err)
	}
	if pending.OwnerID != "owner-1" || pending.ActorID != "actor-1" || pending.AccountID != "account-9" {
		t.Fatalf("state lost the facts: %+v", pending)
	}
	if pending.Verifier == "" {
		t.Fatal("state carries no verifier")
	}
}

func TestBeginRefusesWithoutAKey(t *testing.T) {
	a := NewAuthorize(nil)
	if _, err := a.Begin("owner-1", "actor-1", ""); err == nil {
		t.Fatal("a sign-in with nowhere to seal the verifier must be refused")
	}
}

// stubExchange answers the token endpoint with whatever the test wants.
func stubExchange(t *testing.T, status int, body string, seen *url.Values) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/auth/cli/token" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		raw, _ := io.ReadAll(r.Body)
		var got map[string]string
		_ = json.Unmarshal(raw, &got)
		if seen != nil {
			for k, v := range got {
				seen.Set(k, v)
			}
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestFinishTradesThePastedCode(t *testing.T) {
	a := newService(t)
	srv := stubExchange(t, 200, `{"token":"session-abc"}`, nil)
	a.APIURL = srv.URL

	login, err := a.Begin("owner-1", "actor-1", "")
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	pasted := "http://127.0.0.1:59653/callback?code=the-code&state=" + url.QueryEscape(login.State)
	pending, token, err := a.Finish(context.Background(), pasted, "", "")
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if token != "session-abc" {
		t.Fatalf("token = %q", token)
	}
	if pending.OwnerID != "owner-1" {
		t.Fatalf("the state lost the space: %+v", pending)
	}
}

func TestFinishAcceptsABareQuery(t *testing.T) {
	a := newService(t)
	srv := stubExchange(t, 200, `{"token":"session-abc"}`, nil)
	a.APIURL = srv.URL

	login, _ := a.Begin("owner-1", "actor-1", "")
	pasted := "code=the-code&state=" + url.QueryEscape(login.State)
	if _, _, err := a.Finish(context.Background(), pasted, "", ""); err != nil {
		t.Fatalf("a bare query should finish too: %v", err)
	}
}

func TestFinishSendsTheVerifierAndItsChallengeMatches(t *testing.T) {
	a := newService(t)
	var seen url.Values = url.Values{}
	srv := stubExchange(t, 200, `{"token":"t"}`, &seen)
	a.APIURL = srv.URL

	login, _ := a.Begin("owner-1", "actor-1", "")
	challenge := queryOf(t, login.AuthURL, "code_challenge")
	pasted := "http://127.0.0.1:59653/callback?code=c&state=" + url.QueryEscape(login.State)
	if _, _, err := a.Finish(context.Background(), pasted, "", ""); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	// The verifier that travels must be the one the challenge was built from,
	// or Devin rejects the exchange.
	sum := sha256.Sum256([]byte(seen.Get("code_verifier")))
	if got := base64.RawURLEncoding.EncodeToString(sum[:]); got != challenge {
		t.Fatalf("S256(verifier) = %q, challenge was %q", got, challenge)
	}
	if seen.Get("code") != "c" {
		t.Fatalf("code = %q", seen.Get("code"))
	}
}

func TestFinishReadsSessionTokenKeyToo(t *testing.T) {
	a := newService(t)
	srv := stubExchange(t, 200, `{"session_token":"alt-name"}`, nil)
	a.APIURL = srv.URL
	login, _ := a.Begin("o", "a", "")
	pasted := "http://127.0.0.1:59653/callback?code=c&state=" + url.QueryEscape(login.State)
	_, token, err := a.Finish(context.Background(), pasted, "", "")
	if err != nil || token != "alt-name" {
		t.Fatalf("token = %q, err = %v", token, err)
	}
}

func TestFinishRefusesAForeignState(t *testing.T) {
	a := newService(t)
	// A state sealed with a different key is somebody else's sign-in.
	other, _ := secretbox.New(StatePrefix, "another-key-material")
	foreign, _ := other.Seal(`{"v":"x","t":` + itoa(time.Now().Unix()) + `}`)
	pasted := "http://127.0.0.1:59653/callback?code=c&state=" + url.QueryEscape(foreign)
	if _, _, err := a.Finish(context.Background(), pasted, "", ""); err == nil {
		t.Fatal("a state this server did not seal must be refused")
	}
}

func TestFinishRefusesAnExpiredState(t *testing.T) {
	a := newService(t)
	box, _ := a.Box()
	old, _ := box.Seal(`{"v":"verifier","t":` + itoa(time.Now().Add(-2*LoginTTL).Unix()) + `}`)
	pasted := "http://127.0.0.1:59653/callback?code=c&state=" + url.QueryEscape(old)
	_, _, err := a.Finish(context.Background(), pasted, "", "")
	if err == nil || !strings.Contains(err.Error(), "expired") {
		t.Fatalf("err = %v, want an expiry refusal", err)
	}
}

func TestFinishRefusesAPasteWithNoCode(t *testing.T) {
	a := newService(t)
	login, _ := a.Begin("o", "a", "")
	pasted := "http://127.0.0.1:59653/callback?state=" + url.QueryEscape(login.State)
	if _, _, err := a.Finish(context.Background(), pasted, "", ""); err == nil {
		t.Fatal("a callback with no code must be refused")
	}
}

func TestFinishReportsDevinRefusingTheExchange(t *testing.T) {
	a := newService(t)
	srv := stubExchange(t, 401, `{"detail":"bad code"}`, nil)
	a.APIURL = srv.URL
	login, _ := a.Begin("o", "a", "")
	pasted := "http://127.0.0.1:59653/callback?code=c&state=" + url.QueryEscape(login.State)
	_, _, err := a.Finish(context.Background(), pasted, "", "")
	if err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("err = %v, want Devin's refusal", err)
	}
}

func TestFinishRefusesWithoutAKey(t *testing.T) {
	a := NewAuthorize(nil)
	if _, _, err := a.Finish(context.Background(), "http://127.0.0.1/callback?code=c&state=s", "", ""); err == nil {
		t.Fatal("a service with no key must refuse")
	}
}

func TestFinishSurfacesTheProvidersOwnError(t *testing.T) {
	a := newService(t)
	login, _ := a.Begin("o", "a", "")
	pasted := "http://127.0.0.1:59653/callback?state=" + url.QueryEscape(login.State)
	_, _, err := a.Finish(context.Background(), pasted, "access_denied", "you said no")
	if err == nil || !strings.Contains(err.Error(), "you said no") {
		t.Fatalf("err = %v", err)
	}
}

// itoa keeps the hand-built state JSON readable.
func itoa(n int64) string {
	return time.Unix(n, 0).Format("0")[0:0] + intToString(n)
}

func intToString(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	if neg {
		return "-" + string(b)
	}
	return string(b)
}
