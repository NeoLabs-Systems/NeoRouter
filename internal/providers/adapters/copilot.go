package adapters

import (
	"context"
	"encoding/json"
	"iter"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/copilot"
	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// copilotAdapter is providers/adapters/copilot.js: GitHub Copilot through the
// device sign-in, so the account's Copilot plan answers instead of API credit.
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
	// token is the minted Copilot token of the call being made. It is a field
	// rather than a local for the same reason the Nous adapter keeps its bearer
	// there: the OpenAI-compatible paths read the headers synchronously.
	token copilot.Token
	// mintedFrom is the GitHub token the current token was minted from, so a
	// re-keyed account mints a new one instead of reusing the old.
	mintedFrom string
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

// prepare mints or reuses the Copilot token the call needs and points the base
// URL at the host that token names.
func (a *copilotAdapter) prepare(ctx context.Context) error {
	github := a.secret
	if github == "" {
		return providers.NewError(providers.KindAuth, msgCopilotNoSignIn, providers.ErrorOptions{})
	}

	a.mu.Lock()
	cached := a.token
	cachedFrom := a.mintedFrom
	a.mu.Unlock()

	if cachedFrom == github && cached.Usable(time.Now()) {
		a.applyToken(cached)
		return nil
	}

	if a.signIn == nil {
		return providers.NewError(providers.KindAuth, msgCopilotNoSignIn, providers.ErrorOptions{})
	}
	minted, err := a.signIn.ExchangeCopilotToken(ctx, github)
	if err != nil {
		if classified := providers.AsProviderError(err); classified != nil {
			return classified
		}
		kind := providers.KindAuth
		if err != copilot.ErrNoPlan && err != copilot.ErrNoSignIn {
			kind = providers.KindServer
		}
		return providers.NewError(kind, err.Error(), providers.ErrorOptions{})
	}

	a.mu.Lock()
	a.token = *minted
	a.mintedFrom = github
	a.mu.Unlock()
	a.applyToken(*minted)
	return nil
}

// applyToken points the OpenAI-compatible paths at the token's host.
func (a *copilotAdapter) applyToken(token copilot.Token) {
	a.mu.Lock()
	a.token = token
	a.mu.Unlock()
	if token.BaseURL != "" {
		a.baseURL = token.BaseURL
	}
}

// authHeaders is the minted Copilot bearer.
func (a *copilotAdapter) authHeaders() map[string]string {
	a.mu.Lock()
	token := a.token
	a.mu.Unlock()
	if token.Value == "" {
		return nil
	}
	return map[string]string{"Authorization": "Bearer " + token.Value}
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
		return nil, err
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
	return a.openAICompatible.Chat(ctx, req, call)
}

// Stream sends one canonical request with the minted bearer.
func (a *copilotAdapter) Stream(ctx context.Context, req json.RawMessage, call providers.Call) iter.Seq2[json.RawMessage, error] {
	return func(yield func(json.RawMessage, error) bool) {
		if err := a.prepare(ctx); err != nil {
			yield(nil, err)
			return
		}
		for chunk, streamErr := range a.openAICompatible.Stream(ctx, req, call) {
			if !yield(chunk, streamErr) {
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
