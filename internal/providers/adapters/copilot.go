package adapters

import (
	"context"
	"encoding/json"
	"errors"
	"iter"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/copilot"
	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// copilotAdapter is GitHub Copilot through the device sign-in, so the account's Copilot plan answers instead of API credit.
//
// The account secret is the GitHub access token the sign-in produced. Every call
// first trades it for a short-lived Copilot token, because that token is what the
// chat host accepts and it is also what names the host: an individual plan, a
// Business plan and an Enterprise plan live on different front doors, and the
// account only learns which one is its own from the minted token.
//
// Everything after that trade is plain OpenAI Chat Completions, so the dialect is
// the OpenAI-compatible one with a per-call base URL and bearer.
type copilotAdapter struct {
	openAICompatible
	signIn CopilotSignIn

	mu sync.Mutex
	// token is the Copilot token of the call being made. The adapter is built
	// per request and the sign-in service caches the minted tokens, so this is
	// only where the OpenAI-compatible paths read the bearer from: they read
	// the headers synchronously.
	token copilot.Token
}

// msgCopilotNoSignIn is the failure of a connection with no usable sign-in.
const msgCopilotNoSignIn = "This GitHub Copilot connection has no valid sign-in. Connect it again."

// newCopilot builds the GitHub Copilot dialect.
func newCopilot(def providers.Definition, deps providers.AdapterDeps, signIn CopilotSignIn) *copilotAdapter {
	adapter := &copilotAdapter{
		openAICompatible: openAICompatible{baseAdapter: newBaseAdapter(def, deps)},
		signIn:           signIn,
	}
	adapter.self = adapter
	adapter.supported = providers.Of(providers.CapChat)
	adapter.auth = adapter.authHeaders
	return adapter
}

// prepare gets the Copilot token the call needs and points the base URL at the
// host that token names.
func (a *copilotAdapter) prepare(ctx context.Context) error {
	if a.secret == "" || a.signIn == nil {
		return providers.NewError(providers.KindAuth, msgCopilotNoSignIn, providers.ErrorOptions{})
	}
	minted, err := a.signIn.ExchangeCopilotToken(ctx, a.secret)
	if err != nil {
		return copilotExchangeError(err)
	}
	a.mu.Lock()
	a.token = *minted
	a.mu.Unlock()
	if minted.BaseURL != "" {
		a.baseURL = minted.BaseURL
	}
	return nil
}

// copilotExchangeError classifies a failed token exchange: a revoked sign-in
// or a missing plan is an auth failure, GitHub limiting requests is a rate
// limit, and anything else is what the HTTP layer made of it.
func copilotExchangeError(err error) error {
	switch {
	case errors.Is(err, copilot.ErrNoSignIn), errors.Is(err, copilot.ErrNoPlan):
		return providers.NewError(providers.KindAuth, err.Error(), providers.ErrorOptions{})
	case errors.Is(err, copilot.ErrRateLimited):
		return providers.NewError(providers.KindRateLimit, err.Error(), providers.ErrorOptions{})
	}
	if classified := providers.AsProviderError(err); classified != nil {
		return classified
	}
	return providers.NewError(providers.KindServer, err.Error(), providers.ErrorOptions{})
}

// forgetOnAuth drops the cached Copilot token when the chat host refused it,
// so the next call mints afresh.
func (a *copilotAdapter) forgetOnAuth(err error) error {
	if providers.KindOf(err) == providers.KindAuth && a.signIn != nil {
		a.signIn.Forget(a.secret)
	}
	return err
}

// authHeaders is the minted Copilot bearer with the editor identity the host
// expects.
func (a *copilotAdapter) authHeaders() map[string]string {
	a.mu.Lock()
	token := a.token
	a.mu.Unlock()
	headers := copilot.ClientHeaders()
	if token.Value != "" {
		headers["Authorization"] = "Bearer " + token.Value
	}
	return headers
}

// Validate trades the GitHub token and reads the model listing, which is the
// real proof the account has a Copilot plan.
func (a *copilotAdapter) Validate(ctx context.Context) (providers.Validation, error) {
	if _, err := a.ListModels(ctx); err != nil {
		return validationVerdict(err, false)
	}
	return providers.ValidKey(), nil
}

// ListModels reads Copilot's own listing.
func (a *copilotAdapter) ListModels(ctx context.Context) ([]providers.Model, error) {
	if err := a.prepare(ctx); err != nil {
		return nil, err
	}
	response, err := a.get(ctx, "/models", listTimeoutMS*time.Millisecond)
	if err != nil {
		return nil, a.forgetOnAuth(err)
	}
	data, _ := response.Data.(map[string]any)
	var models []providers.Model
	for _, entry := range chatList(data["data"]) {
		raw := chatPlainObject(entry)
		id, _ := raw["id"].(string)
		if id == "" {
			continue
		}
		name, _ := raw["name"].(string)
		if name == "" {
			name = id
		}
		normalized := map[string]any{"id": id, "name": name}
		if window := raw["context_window"]; window != nil {
			normalized["context_length"] = window
		}
		models = append(models, providers.NormalizeModel(normalized, copilotOverrides(raw)))
	}
	return models, nil
}

// copilotOverrides reads the capabilities block Copilot puts on each listed
// model, so tools and vision are known facts rather than guesses. A listing
// without the block leaves both unset.
func copilotOverrides(raw map[string]any) providers.ModelOverrides {
	caps, ok := raw["capabilities"].(map[string]any)
	if !ok {
		return providers.ModelOverrides{}
	}
	supported := chatList(caps["supports"])
	if len(supported) == 0 {
		return providers.ModelOverrides{}
	}
	tools := chatContainsName(supported, "tool_calls")
	vision := chatContainsName(supported, "vision")
	return providers.ModelOverrides{Tools: &tools, Vision: &vision}
}

// Chat sends one canonical request with the minted bearer.
func (a *copilotAdapter) Chat(ctx context.Context, req json.RawMessage, call providers.Call) (*providers.ChatResult, error) {
	if err := a.prepare(ctx); err != nil {
		return nil, err
	}
	result, err := a.openAICompatible.Chat(ctx, req, call)
	return result, a.forgetOnAuth(err)
}

// Stream sends one canonical request with the minted bearer.
func (a *copilotAdapter) Stream(ctx context.Context, req json.RawMessage, call providers.Call) iter.Seq2[json.RawMessage, error] {
	return func(yield func(json.RawMessage, error) bool) {
		if err := a.prepare(ctx); err != nil {
			yield(nil, err)
			return
		}
		for chunk, streamErr := range a.openAICompatible.Stream(ctx, req, call) {
			if !yield(chunk, a.forgetOnAuth(streamErr)) {
				return
			}
		}
	}
}

// chatContainsName reports whether a capabilities list names a feature, in
// either the plain-string or the object form the host uses.
func chatContainsName(entries []any, name string) bool {
	for _, entry := range entries {
		if text, ok := entry.(string); ok && text == name {
			return true
		}
		if raw := chatPlainObject(entry); raw != nil {
			if id, _ := raw["id"].(string); id == name {
				return true
			}
		}
	}
	return false
}
