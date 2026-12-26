package telemetry

import (
	"strconv"
	"time"

	neoanalytics "github.com/NeoLabs-Systems/neolabs-go/telemetry"
	"github.com/NeoLabs-Systems/neorouter/internal/routing"
	"github.com/NeoLabs-Systems/neorouter/internal/usage"
)

// Reporter turns NeoRouter's own records into manifest events.
type Reporter struct {
	Client *neoanalytics.Client
	// Provider names the built-in provider behind a definition id, or "custom"
	// for anything a person defined themselves; nil reports every provider as
	// "custom".
	Provider func(definitionID string) string
}

// Request reports one finished gateway request from the row the request log
// stores: its kind, how the model was chosen, how it ended, how long it took
// and how many models it tried. It is usage.Service's Observe hook.
func (r *Reporter) Request(entry usage.Entry) {
	if r == nil || !r.Client.Enabled() {
		return
	}
	c := r.Client
	ok := entry.Status == "success"
	stream := strconv.FormatBool(entry.Stream)
	c.Count(EventGatewayRequests, neoanalytics.Props{
		"kind":    requestKind(entry.Capability, entry.APIFormat),
		"model":   modelChoice(entry.RequestedModel),
		"outcome": requestOutcome(entry),
		"stream":  stream,
	}, 1)
	if ok && entry.LatencyMS != nil {
		c.Count(EventRequestDuration, neoanalytics.Props{
			"duration": neoanalytics.DurationBand(time.Duration(*entry.LatencyMS) * time.Millisecond),
			"stream":   stream,
		}, 1)
	}
	outcome := "error"
	if ok {
		outcome = "ok"
	}
	c.Count(EventRequestAttempts, neoanalytics.Props{"attempts": attemptsBand(entry.Attempts), "outcome": outcome}, 1)
	if entry.RedactedCount > 0 {
		c.Count(EventRequestProcessing, neoanalytics.Props{"action": "shield_redacted"}, 1)
	}
	if entry.KeptPrivate != nil {
		c.Count(EventRequestProcessing, neoanalytics.Props{"action": "kept_private"}, 1)
	}
	if entry.CompressionSavedTokens > 0 {
		c.Count(EventRequestProcessing, neoanalytics.Props{"action": "compressed"}, 1)
	}
	if ok {
		c.Step(EventOnboarding, StepFirstRequest)
	}
}

// Attempt reports one upstream attempt: kind is "" for a success, otherwise
// the routing error class. It is routing's Observe hook.
func (r *Reporter) Attempt(entry *routing.Entry, kind routing.Kind) {
	if r == nil || !r.Client.Enabled() || kind == routing.KindAborted {
		return
	}
	definition := ""
	if entry != nil {
		definition = entry.DefinitionID
	}
	provider := "custom"
	if r.Provider != nil {
		provider = r.Provider(definition)
	}
	outcome := "ok"
	if kind != "" {
		outcome = "failed"
		r.Client.Error(EventProviderErrors, string(kind))
	}
	r.Client.Count(EventProviderAttempts, neoanalytics.Props{"provider": provider, "outcome": outcome}, 1)
}

// requestKind is what a request asked for: the dialect of a chat request,
// otherwise its capability.
func requestKind(capability, format string) string {
	switch capability {
	case "", "chat":
		switch format {
		case "anthropic_messages":
			return "messages"
		case "openai_responses":
			return "responses"
		}
		return "chat"
	case "embedding":
		return "embeddings"
	case "image":
		return "images"
	case "speech", "transcription", "moderation", "video", "search", "weather", "live":
		return capability
	}
	return "other"
}

// modelChoice is how a request named its model, never the name itself.
func modelChoice(requested string) string {
	parsed := routing.ParseModel(requested)
	switch {
	case !parsed.Auto:
		return "fixed"
	case parsed.Group != "":
		return "pool"
	case parsed.Kind == "free":
		return "auto_free"
	case parsed.Kind == "plan":
		return "auto_plan"
	case parsed.Kind == "paid":
		return "auto_paid"
	case parsed.Kind == "pool":
		return "auto_pool"
	case parsed.Kind == "free-pool":
		return "auto_free_pool"
	case parsed.Profile != "":
		return "auto_profile"
	}
	return "auto"
}

// requestOutcome is how a request ended: answered, no model could take it,
// refused for the request itself, the client left, or an error.
func requestOutcome(entry usage.Entry) string {
	code := ""
	if entry.ErrorCode != nil {
		code = *entry.ErrorCode
	}
	if code == "client_closed" {
		return "client_closed"
	}
	if entry.Status == "success" {
		return "ok"
	}
	switch code {
	case "NO_MODEL_AVAILABLE", "TOKEN_LIMIT_REACHED":
		return "no_model"
	}
	if entry.HTTPStatus != nil && *entry.HTTPStatus >= 400 && *entry.HTTPStatus < 500 {
		return "refused"
	}
	return "error"
}

func attemptsBand(attempts int64) string {
	switch {
	case attempts <= 1:
		return "1"
	case attempts == 2:
		return "2"
	case attempts == 3:
		return "3"
	}
	return "4+"
}
