package adapters

import (
	"context"
	"encoding/json"
	"iter"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/llm/transport"
	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// neon is Neon AI Gateway. Every Neon branch has its own gateway host, which
// serves the OpenAI paths; this dialect adds what differs from them: a listing
// that also names models the account cannot call here, parameters some Gemini
// models refuse, and answers whose content is a list of parts.
type neon struct {
	*openAICompatible
}

// The dialect names Neon's listing uses for the endpoints this adapter treats
// specially.
const (
	neonDialectResponses = "openai_responses"
	neonDialectDecisions = "systemone"
)

// neonResponsesOnly names the models Neon documents as served on the Responses
// API alone, for a listing entry that does not state its dialects.
var neonResponsesOnly = regexp.MustCompile(`^gpt-.+-(codex|pro)$`)

// neonGemini are the Gemini models, which refuse parallel_tool_calls;
// neonGeminiFixed are those that refuse sampling and effort settings too.
var (
	neonGemini      = regexp.MustCompile(`^(databricks-)?gemini-`)
	neonGeminiFixed = regexp.MustCompile(`^(databricks-)?gemini-(4-|helium|nano-banana-)`)
)

// newNeon builds the Neon AI Gateway dialect.
func newNeon(def providers.Definition, deps providers.AdapterDeps) *neon {
	if host := deps.Account.OptionString("host"); host != "" {
		options := maps.Clone(deps.Account.Options)
		options["host"] = neonHost(host)
		deps.Account.Options = options
	}
	adapter := &neon{openAICompatible: newOpenAICompatible(def, deps)}
	adapter.self = adapter
	return adapter
}

// neonHost is the bare branch host. Neon hands it out as a URL
// (NEON_AI_GATEWAY_BASE_URL), so that form is accepted as well.
func neonHost(value string) string {
	host := strings.TrimPrefix(strings.TrimSpace(value), "https://")
	host, _, _ = strings.Cut(host, "/")
	return host
}

// ListModels keeps the listed models this account can call through the
// endpoints the definition declares.
func (a *neon) ListModels(ctx context.Context) ([]providers.Model, error) {
	listed, err := a.openAICompatible.ListModels(ctx)
	if err != nil {
		return nil, err
	}
	kept := make([]providers.Model, 0, len(listed))
	locked := false
	for _, model := range listed {
		if model.Raw["enabled"] == false {
			locked = true
			continue
		}
		dialects := chatList(model.Raw["dialects"])
		if len(dialects) == 0 && neonResponsesOnly.MatchString(model.ID) ||
			len(dialects) == 1 && dialects[0] == neonDialectResponses {
			continue
		}
		if slices.Contains(dialects, any(neonDialectDecisions)) {
			model.Kind, model.Decision = providers.KindModeration, true
		}
		kept = append(kept, model)
	}
	if locked && len(kept) == 0 {
		return nil, providers.NewError(providers.KindPayment,
			"Neon has not unlocked any model for this account. Buy AI Gateway credits in the Neon Console.", providers.ErrorOptions{NeedsAction: true})
	}
	return kept, nil
}

// Chat sends one canonical request and returns the answer with plain text
// content.
func (a *neon) Chat(ctx context.Context, req json.RawMessage, call providers.Call) (*providers.ChatResult, error) {
	req, err := neonRequest(req, call.ModelID)
	if err != nil {
		return nil, err
	}
	result, err := a.openAICompatible.Chat(ctx, req, call)
	if err != nil {
		return nil, err
	}
	result.Body = neonFlatten(result.Body, "message")
	return result, nil
}

// Stream sends one canonical request and yields the chunks with plain text
// content.
func (a *neon) Stream(ctx context.Context, req json.RawMessage, call providers.Call) iter.Seq2[json.RawMessage, error] {
	return func(yield func(json.RawMessage, error) bool) {
		req, err := neonRequest(req, call.ModelID)
		if err != nil {
			yield(nil, err)
			return
		}
		for chunk, err := range a.openAICompatible.Stream(ctx, req, call) {
			if err == nil {
				chunk = neonFlatten(chunk, "delta")
			}
			if !yield(chunk, err) {
				return
			}
		}
	}
}

// neonRequest drops the parameters the model answers with a 400.
func neonRequest(req json.RawMessage, modelID string) (json.RawMessage, error) {
	if !neonGemini.MatchString(modelID) {
		return req, nil
	}
	body, err := chatParseBody(req)
	if err != nil {
		return nil, err
	}
	body.Delete("parallel_tool_calls")
	if neonGeminiFixed.MatchString(modelID) {
		for _, field := range []string{"temperature", "top_p", "reasoning_effort"} {
			body.Delete(field)
		}
	}
	return chatMarshal(body)
}

// neonFlatten turns content that is a list of parts into the string the OpenAI
// format asks for, with the reasoning parts as reasoning_content. field is the
// member of a choice that carries the content. Everything else keeps its bytes.
func neonFlatten(raw json.RawMessage, field string) json.RawMessage {
	decoded, err := transport.ParseOrdered(raw)
	if err != nil {
		return raw
	}
	changed := false
	for _, item := range chatList(chatGet(chatObj(decoded), "choices")) {
		message := chatObj(chatGet(chatObj(item), field))
		content, isList := chatGet(message, "content").([]any)
		if !isList {
			continue
		}
		changed = true
		message.Set("content", chatTextOf(content))
		if reasoning := neonReasoning(content); reasoning != "" && !chatTruthy(chatGet(message, "reasoning_content")) {
			message.Set("reasoning_content", reasoning)
		}
	}
	if !changed {
		return raw
	}
	flat, err := chatMarshal(decoded)
	if err != nil {
		return raw
	}
	return flat
}

// neonReasoning is the text of the reasoning parts of a content list.
func neonReasoning(content []any) string {
	var text strings.Builder
	for _, part := range chatContentParts(content) {
		if chatField(part, "type") != "reasoning" {
			continue
		}
		for _, entry := range chatList(chatGet(part, "summary")) {
			text.WriteString(chatField(chatObj(entry), "text"))
		}
	}
	return text.String()
}
