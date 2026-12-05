package adapters

import (
	"bytes"
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/devin"
	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// devinAdapter is providers/adapters/devin.js: Devin through the Devin sign-in,
// so the account's seat answers instead of API credit.
//
// Devin is not OpenAI-shaped. A call is a Connect-framed protobuf message to
// GetChatMessage on the Codeium transport host, authenticated with two different
// bearers at once — the long-lived session token and a short-lived user JWT
// minted from it — and the answer is a stream of Connect frames carrying
// thinking, text, tool-call and usage deltas that have to be folded into OpenAI
// chunks. Every one of those steps lives in internal/devin; this file is the
// adapter-shaped wrapper.
//
// Model ids carry their reasoning level ("swe-2-high", "claude-opus-5-max").
// The account option `devinModelRouting` maps a level to the wire uid the server
// wants, so a request for a level the account observed is routed to the uid it
// was seen on rather than to the literal id.
type devinAdapter struct {
	baseAdapter
	signIn DevinSignIn
}

// msgDevinNoSignIn is the failure of a connection with no usable sign-in.
const msgDevinNoSignIn = "This Devin connection has no valid sign-in. Connect it again."

// newDevin builds the Devin dialect. Its supported set is chat only: Devin
// serves no embeddings, images, speech or search.
func newDevin(def providers.Definition, deps providers.AdapterDeps, signIn DevinSignIn) *devinAdapter {
	adapter := &devinAdapter{baseAdapter: newBaseAdapter(def, deps), signIn: signIn}
	adapter.self = adapter
	adapter.supported = providers.Of(providers.CapChat)
	return adapter
}

// session is the credentials one call needs.
func (a *devinAdapter) session(ctx context.Context) (DevinSession, error) {
	if a.signIn == nil {
		return DevinSession{}, providers.NewError(providers.KindAuth, msgDevinNoSignIn, providers.ErrorOptions{})
	}
	if strings.TrimSpace(a.secret) == "" {
		return DevinSession{}, providers.NewError(providers.KindAuth, msgDevinNoSignIn, providers.ErrorOptions{})
	}
	session, err := a.signIn.FreshDevinSession(ctx, a.secret)
	if err != nil {
		if classified := providers.AsProviderError(err); classified != nil {
			return DevinSession{}, classified
		}
		return DevinSession{}, providers.NewError(providers.KindAuth, msgDevinNoSignIn, providers.ErrorOptions{})
	}
	if session.UserJWT == "" || session.SessionToken == "" {
		return DevinSession{}, providers.NewError(providers.KindAuth, msgDevinNoSignIn, providers.ErrorOptions{})
	}
	return session, nil
}

// transportBase is where the Connect calls go: the session's own host when the
// sign-in learned one, else the definition's base URL.
func (a *devinAdapter) transportBase(session DevinSession) string {
	if session.BaseURL != "" {
		return session.BaseURL
	}
	if a.baseURL != "" {
		return a.baseURL
	}
	return devin.Host()
}

// Validate proves the sign-in works by listing the models it can reach.
func (a *devinAdapter) Validate(ctx context.Context) (providers.Validation, error) {
	if _, err := a.ListModels(ctx); err != nil {
		return validationVerdict(err, false)
	}
	return providers.ValidKey(), nil
}

// ListModels reads the server's own model configs and collapses the reasoning
// lanes so one family is one model with levels, which is what a client expects
// to see rather than a hundred suffixed duplicates.
func (a *devinAdapter) ListModels(ctx context.Context) ([]providers.Model, error) {
	session, err := a.session(ctx)
	if err != nil {
		return nil, err
	}
	raw, err := devin.FetchModels(session.SessionToken, a.transportBase(session), nil)
	if err != nil || len(raw) == 0 {
		// Discovery is best-effort on Devin's side; the seed catalog keeps a
		// fresh connection usable when the config endpoint answers nothing.
		return devinFallbackModels(), nil
	}
	collapsed := devin.CollapseModels(raw)
	models := make([]providers.Model, 0, len(collapsed))
	for _, model := range collapsed {
		if model.ID == "" {
			continue
		}
		name := model.Name
		if name == "" {
			name = model.ID
		}
		entry := map[string]any{"id": model.ID, "name": name}
		if model.ContextWindow > 0 {
			entry["context_length"] = model.ContextWindow
		}
		models = append(models, providers.NormalizeModel(entry, providers.ModelOverrides{
			MaxOutput: intPtr(model.MaxTokens),
			Tools:     &model.ToolCalls,
			Vision:    &model.ImageInput,
			// A seat is flat-rate: Devin bills no per-token price.
			PriceIn:    floatPtr(0),
			PriceOut:   floatPtr(0),
			PriceKnown: chatTrue(),
		}))
	}
	if len(models) == 0 {
		return devinFallbackModels(), nil
	}
	return models, nil
}

// devinFallbackModels is the seed catalog, used when discovery answers nothing.
func devinFallbackModels() []providers.Model {
	models := make([]providers.Model, 0, len(devin.PublicModels))
	for _, model := range devin.PublicModels {
		models = append(models, providers.NormalizeModel(
			map[string]any{"id": model.ID, "name": model.Name, "context_length": model.ContextWindow},
			providers.ModelOverrides{MaxOutput: intPtr(model.MaxTokens), Tools: chatTrue()},
		))
	}
	return models
}

// wireModel picks the model id the server should be asked for: the collapsed
// base plus the reasoning level this request asked for, resolved through the
// account's observed routing.
func (a *devinAdapter) wireModel(modelID string, effort string) string {
	base := devin.CollapseReasoningVariant(devin.StripPrefix(modelID))
	routing := map[string]string{}
	for _, pair := range a.account.OptionStrings("devinModelRouting") {
		if name, value, ok := strings.Cut(pair, "="); ok {
			routing[strings.TrimSpace(name)] = strings.TrimSpace(value)
		}
	}
	if value, ok := a.account.Options["devinModelRouting"].(map[string]any); ok {
		for name, raw := range value {
			if text, ok := raw.(string); ok {
				routing[name] = text
			}
		}
	}
	if len(routing) == 0 {
		// No observed routing: pass the requested id through verbatim, which is
		// what the suffix convention expects.
		return devin.StripPrefix(modelID)
	}
	wire := devin.ResolveRuntime(devin.StripPrefix(modelID), effort, routing)
	if wire == "" {
		wire = base
	}
	return wire
}

// requestEffort is the reasoning level a canonical body asks for.
func requestEffort(canonical map[string]any) string {
	for _, name := range []string{"reasoning_effort", "reasoning"} {
		if value, ok := canonical[name].(string); ok {
			return strings.ToLower(strings.TrimSpace(value))
		}
	}
	if value, ok := canonical["reasoning"].(map[string]any); ok {
		if effort, ok := value["effort"].(string); ok {
			return strings.ToLower(strings.TrimSpace(effort))
		}
	}
	return ""
}

// open sends one framed chat request and returns the raw Connect stream.
func (a *devinAdapter) open(ctx context.Context, body []byte, modelID string, timeout time.Duration) (*http.Response, error) {
	session, err := a.session(ctx)
	if err != nil {
		return nil, err
	}
	var canonical map[string]any
	if err := json.Unmarshal(body, &canonical); err != nil {
		return nil, providers.NewError(providers.KindBadRequest, "The request body is not JSON.", providers.ErrorOptions{})
	}
	wire := a.wireModel(modelID, requestEffort(canonical))
	input, err := devin.FromOpenAI(body, wire)
	if err != nil {
		return nil, providers.NewError(providers.KindBadRequest, "The request could not be translated for Devin.", providers.ErrorOptions{})
	}
	framed := devin.FrameConnect(devin.BuildChatRequest(input, session.SessionToken, session.UserJWT))
	headers := httpHeaders(map[string]string{
		"Content-Type":             "application/connect+proto",
		"connect-protocol-version": "1",
		"connect-content-encoding": "gzip",
		"connect-accept-encoding":  "gzip",
		"Accept-Encoding":          "identity",
		"User-Agent":               "connect-go/1.18.1 (go1.26.3)",
	})
	response, err := a.requestRaw(ctx, a.transportBase(session)+devinChatPath, providers.Request{
		Method:  http.MethodPost,
		Headers: headers,
		Body:    bytes.NewReader(framed),
	}, timeout)
	if err != nil {
		return nil, err
	}
	return response, nil
}

// devinChatPath is the Connect method a chat call posts to.
const devinChatPath = "/exa.api_server_pb.ApiServerService/GetChatMessage"

// Stream sends one canonical request and yields OpenAI chunks built from the
// Connect frames.
func (a *devinAdapter) Stream(ctx context.Context, req json.RawMessage, call providers.Call) iter.Seq2[json.RawMessage, error] {
	return func(yield func(json.RawMessage, error) bool) {
		response, err := a.open(ctx, req, call.ModelID, a.timeoutFor(call))
		if err != nil {
			yield(nil, err)
			return
		}
		defer response.Body.Close()
		if call.OnHeaders != nil {
			call.OnHeaders(response.Header)
		}
		for chunk, streamErr := range devin.Chunks(response.Body, call.ModelID) {
			if !yield(chunk, streamErr) {
				return
			}
		}
	}
}

// Chat folds the whole stream into one completion.
func (a *devinAdapter) Chat(ctx context.Context, req json.RawMessage, call providers.Call) (*providers.ChatResult, error) {
	response, err := a.open(ctx, req, call.ModelID, a.timeoutFor(call))
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	accumulator := &chatStreamAccumulator{}
	for chunk, streamErr := range devin.Chunks(response.Body, call.ModelID) {
		if streamErr != nil {
			return nil, streamErr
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

// FetchQuota reads the seat allowance Devin reports.
func (a *devinAdapter) FetchQuota(ctx context.Context) ([]providers.QuotaWindow, error) {
	session, err := a.session(ctx)
	if err != nil {
		return nil, nil
	}
	quota, err := devin.FetchQuota(session.SessionToken, a.transportBase(session), nil)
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

// intPtr and floatPtr are the override shapes the normalizer takes.
func intPtr(value int) *int {
	if value <= 0 {
		return nil
	}
	return &value
}

func floatPtr(value float64) *float64 { return &value }
