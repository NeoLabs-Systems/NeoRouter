package devin

// The sign-in side of the Devin connection: one call's credentials.
//
// A Devin seat is authenticated with two bearers at once, and neither alone is
// enough. The session token is the durable credential the account stores; the
// user JWT is minted from it and expires quickly. The mint answer can also name
// the API host the seat must be talked to on, so the JWT fetch is the one call
// that both authorizes and locates the account.

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"
)

// jwtTTL is how long a minted user JWT is reused. The server states no
// lifetime, so this is short enough that a JWT is not used after it lapses and
// long enough that a conversation does not mint one per request.
const jwtTTL = 10 * time.Minute

// catalogTTL is how long a seat's discovered models are trusted for routing a
// listed id to its wire uid before discovery is asked again.
const catalogTTL = time.Hour

// Session is one call's credentials.
type Session struct {
	// SessionToken is the Devin session token (the stored secret).
	SessionToken string
	// UserJWT is the short-lived bearer the transport wants.
	UserJWT string
	// BaseURL is the API host this session is valid against.
	BaseURL string
}

// SignIn mints the JWT a Devin connection needs and remembers each seat's
// model catalogue. It is one long-lived instance, because the adapters that
// use it are built per request.
//
// Both caches are per session token, so a re-keyed account starts afresh
// rather than reusing the previous token's. They are guarded because several
// requests can arrive at once, and minting on every one of them is what makes a
// busy conversation look like abuse to the backend.
type SignIn struct {
	// Now is the clock; nil means time.Now.
	Now func() time.Time
	// Base is the transport host to mint against; empty means Host().
	Base string

	mu       sync.Mutex
	sessions map[string]cachedSession
	catalogs map[string]cachedCatalog
}

type cachedSession struct {
	session Session
	expires time.Time
}

type cachedCatalog struct {
	models  map[string]CollapsedModel
	expires time.Time
}

// NewSignIn builds the sign-in service.
func NewSignIn() *SignIn { return &SignIn{} }

func (s *SignIn) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// errNoSessionToken is the failure of a connection with no stored token.
var errNoSessionToken = errors.New("this Devin connection has no session token")

// FreshSession returns a valid session for one Devin session token, minting a
// JWT through post when the cached one is missing or about to lapse.
func (s *SignIn) FreshSession(ctx context.Context, secret string, post Poster) (Session, error) {
	token := strings.TrimSpace(secret)
	if token == "" {
		return Session{}, errNoSessionToken
	}
	now := s.now()
	s.mu.Lock()
	if entry, ok := s.sessions[token]; ok && now.Before(entry.expires) {
		s.mu.Unlock()
		return entry.session, nil
	}
	s.mu.Unlock()

	jwt, customBase, err := GetUserJWT(ctx, post, token, s.Base)
	if err != nil {
		return Session{}, err
	}
	session := Session{SessionToken: token, UserJWT: jwt, BaseURL: customBase}
	if session.BaseURL == "" {
		// The mint did not name a host, so the default one serves this seat.
		session.BaseURL = s.Base
	}
	s.mu.Lock()
	if s.sessions == nil {
		s.sessions = map[string]cachedSession{}
	}
	// Drop lapsed entries while the lock is held, so tokens of removed
	// connections do not stay in memory.
	for key, entry := range s.sessions {
		if !now.Before(entry.expires) {
			delete(s.sessions, key)
		}
	}
	s.sessions[token] = cachedSession{session: session, expires: now.Add(jwtTTL)}
	s.mu.Unlock()
	return session, nil
}

// Forget drops a token's cached JWT and catalogue, so the next call mints and
// discovers afresh. Used when the backend refuses a JWT that has not lapsed by
// the clock.
func (s *SignIn) Forget(secret string) {
	token := strings.TrimSpace(secret)
	s.mu.Lock()
	delete(s.sessions, token)
	delete(s.catalogs, token)
	s.mu.Unlock()
}

// RememberModels stores a seat's collapsed catalogue, so a listed id can be
// routed to its wire uid at chat time.
func (s *SignIn) RememberModels(secret string, models []CollapsedModel) {
	token := strings.TrimSpace(secret)
	byID := make(map[string]CollapsedModel, len(models))
	for _, model := range models {
		byID[model.ID] = model
	}
	now := s.now()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.catalogs == nil {
		s.catalogs = map[string]cachedCatalog{}
	}
	for key, entry := range s.catalogs {
		if !now.Before(entry.expires) {
			delete(s.catalogs, key)
		}
	}
	s.catalogs[token] = cachedCatalog{models: byID, expires: now.Add(catalogTTL)}
}

// Model is a seat's remembered model by its listed id. ok is false when the
// catalogue is unknown or stale; known is false when the catalogue is fresh but
// does not list the id.
func (s *SignIn) Model(secret, id string) (model CollapsedModel, known, ok bool) {
	token := strings.TrimSpace(secret)
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, found := s.catalogs[token]
	if !found || !s.now().Before(entry.expires) {
		return CollapsedModel{}, false, false
	}
	model, known = entry.models[id]
	return model, known, true
}
