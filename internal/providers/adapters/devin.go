package adapters

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"iter"
	"net/http"
	"strings"

	"github.com/NeoLabs-Systems/neorouter/internal/devin"
	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// devinAdapter is Devin through the Devin sign-in, so the account's seat
// answers instead of API credit.
//
// Devin is not OpenAI-shaped. A call is a Connect-framed protobuf message to
// GetChatMessage on the transport host, authenticated with two bearers at once
// (the long-lived session token and a short-lived user JWT minted from it), and
// the answer is a stream of Connect frames carrying thinking, text, tool-call
// and usage deltas that are folded into OpenAI chunks. The protocol lives in
// internal/devin; this file is the adapter-shaped wrapper, and every HTTP call
// it makes goes through the account's provider client.
//
// Listed model ids are collapsed families ("swe-2", a family lane). The seat's
// catalogue, remembered by the sign-in, maps each to the wire uid that serves
// the requested reasoning level.
type devinAdapter struct {
	baseAdapter
	signIn DevinSignIn
}

// msgDevinNoSignIn is the failure of a connection with no usable sign-in.
const msgDevinNoSignIn = "This Devin connection has no valid sign-in. Connect it again."

// devinChatPath is the Connect method a chat call posts to.
const devinChatPath = "/exa.api_server_pb.ApiServerService/GetChatMessage"

// newDevin builds the Devin dialect. Its supported set is chat only: Devin
// serves no embeddings, images, speech or search.
func newDevin(def providers.Definition, deps providers.AdapterDeps, signIn DevinSignIn) *devinAdapter {
	adapter := &devinAdapter{baseAdapter: newBaseAdapter(def, deps), signIn: signIn}
	adapter.self = adapter
	adapter.supported = providers.Of(providers.CapChat)
	return adapter
}

// poster sends Devin's unary calls through this account's provider client.
func (a *devinAdapter) poster() devin.Poster {
	return providers.DevinPoster(a.client, a.account.PublicOnly, a.account.UserID)
}

// session is the credentials one call needs.
func (a *devinAdapter) session(ctx context.Context) (devin.Session, error) {
	if a.signIn == nil || strings.TrimSpace(a.secret) == "" {
		return devin.Session{}, providers.NewError(providers.KindAuth, msgDevinNoSignIn, providers.ErrorOptions{})
	}
	session, err := a.signIn.FreshSession(ctx, a.secret, a.poster())
	if err != nil {
		return devin.Session{}, devinMintError(err)
	}
	return session, nil
}

// devinMintError classifies a failed JWT mint. Only Devin refusing the token
// (a 401 or 403, or a mint answer without a JWT) is an auth failure; a network
// failure or an outage is what it is, so a healthy sign-in is not reported as
// broken.
func devinMintError(err error) error {
	if errors.Is(err, devin.ErrNoJWT) {
		return providers.NewError(providers.KindAuth, msgDevinNoSignIn, providers.ErrorOptions{})
	}
	return providers.FromNetwork(err)
}

// transportBase is where the Connect calls go: the session's own host when the
// mint named one, else the definition's base URL.
func (a *devinAdapter) transportBase(session devin.Session) string {
	if session.BaseURL != "" {
		return session.BaseURL
	}
	if a.baseURL != "" {
		return a.baseURL
	}
	return devin.Host()
}

// forgetOnAuth drops the cached JWT when Devin refused the credentials, so the
// next call mints afresh instead of reusing a JWT the server already rejected.
func (a *devinAdapter) forgetOnAuth(err error) error {
	if providers.KindOf(err) == providers.KindAuth && a.signIn != nil {
		a.signIn.Forget(a.secret)
	}
	return err
}

// Validate proves the sign-in works by listing the models it can reach. A
// refused sign-in fails here rather than passing on the seed catalogue.
func (a *devinAdapter) Validate(ctx context.Context) (providers.Validation, error) {
	if _, err := a.ListModels(ctx); err != nil {
		return validationVerdict(err, false)
	}
	return providers.ValidKey(), nil
}

// catalogue asks Devin for the seat's models, collapses the reasoning variants
// and remembers the result for routing.
func (a *devinAdapter) catalogue(ctx context.Context) ([]devin.CollapsedModel, error) {
	session, err := a.session(ctx)
	if err != nil {
		return nil, a.forgetOnAuth(err)
	}
	raw, err := devin.FetchModels(ctx, a.poster(), session.SessionToken, a.transportBase(session))
	if err != nil {
		return nil, a.forgetOnAuth(providers.FromNetwork(err))
	}
	collapsed := devin.CollapseModels(raw)
	if len(collapsed) > 0 {
		a.signIn.RememberModels(a.secret, collapsed)
	}
	return collapsed, nil
}

// ListModels reads the server's own model configs, one model per family. A
// refused sign-in is an error; any other discovery failure lists the seed
// catalogue, so a fresh connection stays usable while discovery is down.
func (a *devinAdapter) ListModels(ctx context.Context) ([]providers.Model, error) {
	collapsed, err := a.catalogue(ctx)
	if err != nil {
		if providers.KindOf(err) == providers.KindAuth {
			return nil, err
		}
		return devinFallbackModels(), nil
	}
	models := make([]providers.Model, 0, len(collapsed))
	for _, model := range collapsed {
		if model.ID == "" {
			continue
		}
		models = append(models, devinListing(model))
	}
	if len(models) == 0 {
		return devinFallbackModels(), nil
	}
	return models, nil
}

// devinListing is one collapsed model as a listed model. Its price is set only
// when Devin's catalogue states one, and it is free only when that price is
// zero: a model whose catalogue entry carries no price stays unknown.
func devinListing(model devin.CollapsedModel) providers.Model {
	name := model.Name
	if name == "" {
		name = model.ID
	}
	entry := map[string]any{"id": model.ID, "name": name}
	if model.ContextWindow > 0 {
		entry["context_length"] = model.ContextWindow
	}
	overrides := providers.ModelOverrides{
		MaxOutput: intPtr(model.MaxTokens),
		Tools:     boolPtr(model.ToolCalls),
		Vision:    boolPtr(model.ImageInput),
		Reasoning: boolPtr(model.Reasoning),
	}
	if model.CostKnown {
		overrides.PriceIn = floatPtr(model.InputCost)
		overrides.PriceOut = floatPtr(model.OutputCost)
		overrides.PriceKnown = boolPtr(true)
		overrides.FreeHint = boolPtr(model.InputCost == 0 && model.OutputCost == 0)
	}
	return providers.NormalizeModel(entry, overrides)
}

// devinFallbackModels is the seed catalogue, used when discovery answers
// nothing. Its prices are unknown.
func devinFallbackModels() []providers.Model {
	models := make([]providers.Model, 0, len(devin.PublicModels))
	for _, model := range devin.PublicModels {
		models = append(models, providers.NormalizeModel(
			map[string]any{"id": model.ID, "name": model.Name, "context_length": model.ContextWindow},
			providers.ModelOverrides{MaxOutput: intPtr(model.MaxTokens), Tools: boolPtr(true)},
		))
	}
	return models
}

// wireModel is the uid the server is asked for: the listed id resolved through
// the seat's catalogue for the requested reasoning level. A catalogue that is
// not remembered yet is fetched once; an id the catalogue does not list is sent
// as it is, so a raw wire uid still works.
func (a *devinAdapter) wireModel(ctx context.Context, modelID, effort string) string {
	id := devin.StripPrefix(modelID)
	model, known, ok := a.signIn.Model(a.secret, id)
	if !ok {
		if _, err := a.catalogue(ctx); err == nil {
			model, known, _ = a.signIn.Model(a.secret, id)
		}
	}
	if known {
		return model.Wire(effort)
	}
	return id
}

// requestEffort is the reasoning level a canonical body asks for.
func requestEffort(canonical map[string]any) string {
	if value, ok := canonical["reasoning_effort"].(string); ok {
		return strings.ToLower(strings.TrimSpace(value))
	}
	switch value := canonical["reasoning"].(type) {
	case string:
		return strings.ToLower(strings.TrimSpace(value))
	case map[string]any:
		if effort, ok := value["effort"].(string); ok {
			return strings.ToLower(strings.TrimSpace(effort))
		}
	}
	return ""
}

// open sends one framed chat request and returns the raw Connect stream. A
// stream opens without a deadline, as every streaming adapter does; a folded
// chat call keeps the account's timeout.
func (a *devinAdapter) open(ctx context.Context, body []byte, call providers.Call, streaming bool) (*http.Response, error) {
	session, err := a.session(ctx)
	if err != nil {
		return nil, a.forgetOnAuth(err)
	}
	var canonical map[string]any
	if err := json.Unmarshal(body, &canonical); err != nil {
		return nil, providers.NewError(providers.KindBadRequest, "The request body is not JSON.", providers.ErrorOptions{})
	}
	wire := a.wireModel(ctx, call.ModelID, requestEffort(canonical))
	input, err := devin.FromOpenAI(body, wire)
	if err != nil {
		return nil, providers.NewError(providers.KindBadRequest, "The request could not be translated for Devin.", providers.ErrorOptions{})
	}
	framed := devin.FrameConnect(devin.BuildChatRequest(input, session.SessionToken, session.UserJWT))
	req := providers.Request{
		Method: http.MethodPost,
		Headers: httpHeaders(map[string]string{
			"Content-Type":             "application/connect+proto",
			"connect-protocol-version": "1",
			"connect-content-encoding": "gzip",
			"connect-accept-encoding":  "gzip",
			"Accept-Encoding":          "identity",
			"User-Agent":               "connect-go/1.18.1 (go1.26.3)",
		}),
		Body: bytes.NewReader(framed),
	}
	url := a.transportBase(session) + devinChatPath
	var response *http.Response
	if streaming {
		response, err = a.requestStream(ctx, url, req)
	} else {
		response, err = a.requestRaw(ctx, url, req, a.timeoutFor(call))
	}
	if err != nil {
		return nil, a.forgetOnAuth(err)
	}
	return response, nil
}

// devinStreamError classifies a failure read off a Devin stream.
func devinStreamError(err error) error {
	var failure *devin.Error
	if !errors.As(err, &failure) {
		return providers.FromNetwork(err)
	}
	kind := providers.KindServer
	switch failure.Kind {
	case devin.ErrAuth:
		kind = providers.KindAuth
	case devin.ErrRateLimit:
		kind = providers.KindRateLimit
	case devin.ErrTruncated:
		kind = providers.KindTruncated
	}
	return providers.NewError(kind, failure.Message, providers.ErrorOptions{})
}

// Stream sends one canonical request and yields OpenAI chunks built from the
// Connect frames.
func (a *devinAdapter) Stream(ctx context.Context, req json.RawMessage, call providers.Call) iter.Seq2[json.RawMessage, error] {
	return func(yield func(json.RawMessage, error) bool) {
		response, err := a.open(ctx, req, call, true)
		if err != nil {
			yield(nil, err)
			return
		}
		defer response.Body.Close()
		if call.OnHeaders != nil {
			call.OnHeaders(response.Header)
		}
		for chunk, streamErr := range devin.Chunks(response.Body, call.ModelID) {
			if streamErr != nil {
				yield(nil, a.forgetOnAuth(devinStreamError(streamErr)))
				return
			}
			if !yield(chunk, nil) {
				return
			}
		}
	}
}

// Chat folds the whole stream into one completion.
func (a *devinAdapter) Chat(ctx context.Context, req json.RawMessage, call providers.Call) (*providers.ChatResult, error) {
	response, err := a.open(ctx, req, call, false)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	accumulator := &chatStreamAccumulator{}
	for chunk, streamErr := range devin.Chunks(response.Body, call.ModelID) {
		if streamErr != nil {
			return nil, a.forgetOnAuth(devinStreamError(streamErr))
		}
		decoded, decodeErr := chatDecodeJSON(chunk)
		if decodeErr != nil {
			continue
		}
		accumulator.push(chatObj(decoded))
	}
	if !accumulator.hasAnswer() {
		return nil, providers.NewError(providers.KindEmpty, "Devin returned an empty response.", providers.ErrorOptions{})
	}
	completion := chatBuildResponse("", call.ModelID, accumulator.message(), accumulator.finishReason(), accumulator.usage)
	body, err := chatMarshal(completion)
	if err != nil {
		return nil, providers.NewError(providers.KindInvalidOutput, "The answer could not be encoded.", providers.ErrorOptions{})
	}
	return &providers.ChatResult{Body: body, Headers: response.Header}, nil
}

// FetchQuota reads the seat allowance Devin reports. A seat whose allowance
// cannot be read reports nothing rather than failing the sync.
func (a *devinAdapter) FetchQuota(ctx context.Context) ([]providers.QuotaWindow, error) {
	session, err := a.session(ctx)
	if err != nil {
		return nil, nil
	}
	quota, err := devin.FetchQuota(ctx, a.poster(), session.SessionToken, a.transportBase(session))
	if err != nil || quota == nil {
		return nil, nil
	}
	// Devin states the seat allowance as two percentages; either is a usable
	// remaining figure. A plan that hides both reports nothing.
	for _, candidate := range []*float64{quota.WeeklyRemaining, quota.DailyRemaining} {
		if candidate != nil {
			value := *candidate
			return []providers.QuotaWindow{{Metric: "percent_remaining", Remaining: &value}}, nil
		}
	}
	return nil, nil
}

// intPtr, floatPtr and boolPtr are the override shapes the normalizer takes.
func intPtr(value int) *int {
	if value <= 0 {
		return nil
	}
	return &value
}

func floatPtr(value float64) *float64 { return &value }

func boolPtr(value bool) *bool { return &value }
