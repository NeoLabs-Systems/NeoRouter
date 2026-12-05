package adapters

// The Devin sign-in hands back internal/devin's own Session, while the factory
// field is typed with this package's DevinSession. The shim keeps the adapters
// package from depending on devin's full surface and keeps the wiring call one
// line: Factory.Devin = adapters.NewDevinSignIn(devin.NewSignIn(client)).

import (
	"context"

	"github.com/NeoLabs-Systems/neorouter/internal/devin"
)

// devinSignInShim adapts *devin.SignIn to DevinSignIn.
type devinSignInShim struct {
	inner *devin.SignIn
}

// NewDevinSignIn wraps the Devin sign-in service for the chat factory.
func NewDevinSignIn(inner *devin.SignIn) DevinSignIn {
	if inner == nil {
		return nil
	}
	return devinSignInShim{inner: inner}
}

// FreshDevinSession is the session token, JWT and API host one call needs.
func (s devinSignInShim) FreshDevinSession(ctx context.Context, secret string) (DevinSession, error) {
	session, err := s.inner.FreshSession(ctx, secret)
	if err != nil {
		return DevinSession{}, err
	}
	return DevinSession{
		SessionToken: session.SessionToken,
		UserJWT:      session.UserJWT,
		BaseURL:      session.BaseURL,
	}, nil
}
