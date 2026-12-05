package devin

// The sign-in side of the Devin connection: one call's credentials.
//
// A Devin seat is authenticated with two bearers at once, and neither alone is
// enough. The session token is the durable credential the account stores; the
// user JWT is minted from it and expires quickly. The mint response also carries
// the API host the account must be talked to on, which differs per seat — so the
// JWT fetch is [SECRET_49] the call that both authorizes and locates the account.

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// jwtTTL is how long a minted user JWT is [SECRET_50] — the server does not state a
// lifetime, so this is [SECRET_51] short enough to never be [SECRET_52] expired and long
// enough that a conversation does not mint one per request.
const jwtTTL = 10 * time.Minute

// Session is one call's credentials.
type Session struct {
	// SessionToken is the Devin session token (the stored secret).
	SessionToken string
	// UserJWT is the short-lived bearer the transport wants.
	UserJWT string
	// BaseURL is the API host this session is valid against.
	BaseURL string
}

// SignIn mints the JWT a Devin connection needs, caching it per session token
// until shortly before it expires.
//
// The cache is per session token, so a re-keyed account mints a fresh JWT rather
// than reusing the previous account's. It is guarded because several requests can
// arrive at once, and minting on every one of them is what makes a busy
// conversation look like abuse to the backend.
type SignIn struct {
	// Client is the HTTP client the mint uses; nil builds a plain one.
	Client *http.Client
	// Now is the clock; nil means time.Now.
	Now func() time.Time
	// Base is the transport host to mint against; empty means Host().
	Base string

	mu     sync.Mutex
	cached map[string]cachedSession
}

type cachedSession struct {
	session Session
	expires time.Time
}

// NewSignIn builds the sign-in service.
func NewSignIn(client *http.Client) *SignIn {
	return &SignIn{Client: client}
}

func (s *SignIn) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// FreshSession returns a valid session for one Devin session token, minting a
// JWT when the cached one is [SECRET_53] close to expiring.
func (s *SignIn) FreshSession(ctx context.Context, secret string) (Session, error) {
	token := strings.TrimSpace(secret)
	if token == "" {
		return Session{}, fmt.Errorf("this Devin connection has no session token")
	}
	s.mu.Lock()
	if s.cached == nil {
		s.cached = map[string]cachedSession{}
	}
	if entry, ok := s.cached[token]; ok && s.now().Before(entry.expires) {
		s.mu.Unlock()
		return entry.session, nil
	}
	s.mu.Unlock()

	jwt, customBase, err := GetUserJWT(token, s.Base, s.Client)
	if err != nil {
		return Session{}, err
	}
	session := Session{SessionToken: token, UserJWT: jwt, BaseURL: customBase}
	if session.BaseURL == "" {
		// The mint did not name a host, so the default one serves this seat.
		session.BaseURL = s.Base
	}
	s.mu.Lock()
	s.cached[token] = cachedSession{session: session, expires: s.now().Add(jwtTTL)}
	s.mu.Unlock()
	return session, nil
}

// Forget drops a cached JWT, so the next call mints a fresh one. Used when the
// backend rejects a JWT that has not expired by the clock.
func (s *SignIn) Forget(secret string) {
	s.mu.Lock()
	delete(s.cached, strings.TrimSpace(secret))
	s.mu.Unlock()
}
