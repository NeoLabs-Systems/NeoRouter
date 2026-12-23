package providers

import (
	"math"
	"strings"

	"github.com/NeoLabs-Systems/neorouter/internal/censorship"
)

// Model is one normalized model listing record. Prices are USD per 1M tokens.
// PriceKnown is only true when the provider itself reported a price; FreeHint
// is only true when every reported price field is exactly zero or the provider
// labels the model free. Unknown never means free.
type Model struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Kind          string   `json:"kind"`
	ContextWindow *int     `json:"contextWindow"`
	MaxOutput     *int     `json:"maxOutput"`
	PriceIn       *float64 `json:"priceIn"`
	PriceOut      *float64 `json:"priceOut"`
	PriceKnown    bool     `json:"priceKnown"`
	FreeHint      bool     `json:"freeHint"`
	PriceCachedIn *float64 `json:"priceCachedIn"`
	// PriceCacheWrite is what writing to the prompt cache costs.
	PriceCacheWrite *float64 `json:"priceCacheWrite"`
	// PriceUnit is the unit a media model is priced by: second, minute, mchar,
	// search, call or image.
	PriceUnit *string  `json:"priceUnit"`
	UnitPrice *float64 `json:"unitPrice"`

	Tools     *bool `json:"tools"`
	Vision    *bool `json:"vision"`
	JSON      *bool `json:"json"`
	Reasoning *bool `json:"reasoning"`
	// Decision marks a System One decision model.
	Decision bool `json:"decision"`
	// PaidOnly marks a model the listing says needs paid credit whatever the plan.
	PaidOnly bool `json:"paidOnly"`
	// Privacy holds per-model privacy fields reported by the provider's API, when present.
	Privacy *ModelPrivacy `json:"privacy,omitempty"`
	// Censorship is the censorship level the listing states for the model
	// (strict | standard | relaxed | uncensored), "" when it states none.
	Censorship string `json:"censorship,omitempty"`
	// Raw is the listing entry the record was built from.
	Raw map[string]any `json:"raw"`
}

// ModelOverrides replace normalized values an adapter knows better (a listing
// that does not publish them, or a dialect with fixed capabilities). A nil
// field leaves the normalized value alone.
type ModelOverrides struct {
	Kind          *string
	ContextWindow *int
	MaxOutput     *int
	Tools         *bool
	Vision        *bool
	JSON          *bool
	Reasoning     *bool
	PriceIn       *float64
	PriceOut      *float64
	PriceKnown    *bool
	FreeHint      *bool
}

// NormalizeModel turns one listing entry into a model record.
func NormalizeModel(raw map[string]any, overrides ModelOverrides) Model {
	if raw == nil {
		raw = map[string]any{}
	}
	id := strings.TrimSpace(jsString(firstNonNull(raw["id"], raw["name"], raw["model"], "")))
	params := supportedParameters(raw)
	inputs := firstTruthy(
		member(member(raw, "architecture"), "input_modalities"),
		raw["input_modalities"],
		member(member(raw, "modalities"), "input"),
	)
	contextWindow := ToNumber(firstNonNull(
		raw["context_length"], raw["context_window"], raw["max_context_length"],
		member(raw["top_provider"], "context_length"), raw["max_model_len"], raw["inputTokenLimit"],
		member(raw["limit"], "context"),
	))
	maxOutput := ToNumber(firstNonNull(
		raw["max_output_tokens"], member(raw["top_provider"], "max_completion_tokens"),
		raw["max_completion_tokens"], raw["outputTokenLimit"], member(raw["limit"], "output"),
	))
	pricing := parsePricing(raw)
	if freeModelID.MatchString(id) {
		zero := 0.0
		pricing = price{in: &zero, out: &zero, known: true, free: true}
	}
	cachedIn := ToNumber(raw["priceCachedIn"])
	if cachedIn == nil {
		// Already USD per million tokens (CoralBricks).
		cachedIn = ToNumber(member(raw["pricing"], "cached_input_per_m"))
	}
	if cachedIn == nil {
		if value := ToNumber(member(raw["pricing"], "input_cache_read")); value != nil {
			scaled := *value * 1e6
			cachedIn = &scaled
		}
	}
	cacheWrite := ToNumber(raw["priceCacheWrite"])
	if cacheWrite == nil {
		cacheWrite = ToNumber(member(raw["pricing"], "cache_write_per_m"))
	}
	if cacheWrite == nil {
		if value := ToNumber(member(raw["pricing"], "input_cache_write")); value != nil {
			scaled := *value * 1e6
			cacheWrite = &scaled
		}
	}
	units := ParseUnitPricing(raw)
	capabilities := member(raw, "capabilities")
	model := Model{
		ID:              id,
		Name:            jsString(firstNonNull(raw["display_name"], raw["displayName"], raw["name"], id)),
		Kind:            DetectKind(id, raw),
		ContextWindow:   positiveInt(contextWindow),
		MaxOutput:       positiveInt(maxOutput),
		PriceIn:         pricing.in,
		PriceOut:        pricing.out,
		PriceKnown:      pricing.known,
		FreeHint:        pricing.free,
		PriceCachedIn:   cachedIn,
		PriceCacheWrite: cacheWrite,
		PriceUnit:       units.Unit,
		UnitPrice:       units.Price,
		Tools: capability(params, flagValue(supportsValue(firstNonNull(
			raw["supports_tools"],
			member(capabilities, "function_calling"),
			member(capabilities, "tools"),
		))), "tools"),
		Vision:    visionSupport(inputs, raw),
		JSON:      parameterOnly(params, "response_format", "structured_outputs"),
		Reasoning: capability(params, flagValue(supportsValue(firstNonNull(member(capabilities, "reasoning"), raw["supports_reasoning"]))), "reasoning", "include_reasoning"),
		Decision:  containsString(stringList(member(member(raw, "architecture"), "output_modalities")), "decisions"),
		PaidOnly:  isPaidOnly(raw),
		Raw:       raw,
	}
	if overrides.Kind != nil {
		model.Kind = *overrides.Kind
	}
	if overrides.ContextWindow != nil {
		model.ContextWindow = overrides.ContextWindow
	}
	if overrides.MaxOutput != nil {
		model.MaxOutput = overrides.MaxOutput
	}
	if overrides.Tools != nil {
		model.Tools = overrides.Tools
	}
	if overrides.Vision != nil {
		model.Vision = overrides.Vision
	}
	if overrides.JSON != nil {
		model.JSON = overrides.JSON
	}
	if overrides.Reasoning != nil {
		model.Reasoning = overrides.Reasoning
	}
	if overrides.PriceIn != nil {
		model.PriceIn = overrides.PriceIn
	}
	if overrides.PriceOut != nil {
		model.PriceOut = overrides.PriceOut
	}
	if overrides.PriceKnown != nil {
		model.PriceKnown = *overrides.PriceKnown
	}
	if overrides.FreeHint != nil {
		model.FreeHint = *overrides.FreeHint
	}
	model.Privacy = parseModelPrivacy(raw)
	model.Censorship = parseModelCensorship(raw)
	return model
}

// parseModelCensorship reads a censorship level a provider's /models listing
// states for a model (censorship, censorship_level or content_policy, at the
// top level or under policy), else one its group labels state, "" when it
// states none or an unknown value.
func parseModelCensorship(raw map[string]any) string {
	read := func(src map[string]any) string {
		for _, key := range []string{"censorship", "censorship_level", "content_policy"} {
			if text, ok := src[key].(string); ok {
				if level := censorship.Normalize(text); level != "" {
					return level
				}
			}
		}
		return ""
	}
	if level := read(raw); level != "" {
		return level
	}
	if nested, ok := raw["policy"].(map[string]any); ok {
		if level := read(nested); level != "" {
			return level
		}
	}
	return censorship.FromGroup(groupLabels(raw)...)
}

// groupLabels are the names a listing files a model under: its group,
// category, variant or tags, each a string, an object with a name, or a list
// of either.
func groupLabels(raw map[string]any) []string {
	var labels []string
	add := func(value any) {
		switch item := value.(type) {
		case string:
			labels = append(labels, item)
		case map[string]any:
			for _, key := range []string{"id", "slug", "name", "label"} {
				if text, ok := item[key].(string); ok {
					labels = append(labels, text)
				}
			}
		}
	}
	for _, key := range []string{"group", "groups", "model_group", "category", "categories", "variant", "tags"} {
		if list, ok := raw[key].([]any); ok {
			for _, item := range list {
				add(item)
			}
			continue
		}
		add(raw[key])
	}
	return labels
}

// parseModelPrivacy extracts per-model privacy fields if a provider's /models
// listing publishes them (e.g., zdr, zero_data_retention, safety_retention,
// data_collection, trains_on_data, retention, or nested privacy/data_policy).
func parseModelPrivacy(raw map[string]any) *ModelPrivacy {
	if len(raw) == 0 {
		return nil
	}
	var out ModelPrivacy
	found := false

	readFrom := func(src map[string]any) {
		if len(src) == 0 {
			return
		}
		if v, ok := src["zdr"].(bool); ok {
			found = true
			if v {
				out.HasStrictZDR = true
			}
		}
		if v, ok := src["zero_data_retention"].(bool); ok {
			found = true
			if v {
				out.HasStrictZDR = true
			}
		}
		if v, ok := src["safety_retention"].(bool); ok {
			found = true
			if v {
				out.HasSafetyRetention = true
			}
		}
		if v, ok := src["trains_on_data"].(bool); ok {
			found = true
			b := v
			out.TrainsOnData = &b
		} else if v, ok := src["may_train"].(bool); ok {
			found = true
			b := v
			out.TrainsOnData = &b
		} else if v, ok := src["no_training"].(bool); ok {
			found = true
			b := !v
			out.TrainsOnData = &b
		}
		if dc, ok := src["data_collection"].(string); ok {
			switch strings.ToLower(strings.TrimSpace(dc)) {
			case "deny", "none", "off", "disabled":
				found = true
				b := false
				out.TrainsOnData = &b
			case "allow":
				found = true
				b := true
				out.TrainsOnData = &b
			}
		}
		if r, ok := src["retention"].(string); ok {
			switch strings.ToLower(strings.TrimSpace(r)) {
			case "zero", "none", "zdr":
				found = true
				out.Retention = RetentionZero
				out.HasStrictZDR = true
			case "safety", "abuse":
				found = true
				out.Retention = RetentionSafety
				out.HasSafetyRetention = true
			case "bounded":
				found = true
				out.Retention = RetentionBounded
			}
		}
		if days := ToNumber(src["retention_days"]); days != nil {
			found = true
			d := int(*days)
			out.RetentionDays = &d
			if d == 0 {
				out.Retention = RetentionZero
				out.HasStrictZDR = true
			} else if d > 0 && out.Retention == "" {
				out.Retention = RetentionBounded
			}
		}
	}

	readFrom(raw)
	if nested, ok := raw["privacy"].(map[string]any); ok {
		readFrom(nested)
	}
	if nested, ok := raw["data_policy"].(map[string]any); ok {
		readFrom(nested)
	}
	if !found {
		return nil
	}
	return &out
}

// capability reads one capability the way normalizeModel does: a listing that
// publishes supported_parameters answers from that list, and one that does not
// answers from the flag the listing gave (nil when it gave none).
func capability(params []string, flag *bool, names ...string) *bool {
	if params == nil {
		return flag
	}
	found := false
	for _, name := range names {
		found = found || containsString(params, name)
	}
	return &found
}

// parameterOnly is a capability a listing only declares through
// supported_parameters; without that list it is unknown.
func parameterOnly(params []string, names ...string) *bool {
	if params == nil {
		return nil
	}
	found := false
	for _, name := range names {
		found = found || containsString(params, name)
	}
	return &found
}

// flagValue is nil when nothing is said, otherwise the value's truthiness.
func flagValue(value any) *bool {
	if value == nil {
		return nil
	}
	flagged := truthy(value)
	return &flagged
}

// supportsValue: a capability written as { supported: false } answers with its
// supported member.
func supportsValue(value any) any {
	if fields := object(value); fields != nil {
		if supported, ok := fields["supported"]; ok {
			return supported
		}
	}
	return value
}

// visionSupport reads whether a model takes images: the modalities if the
// listing declares them, else its vision flag.
func visionSupport(inputs any, raw map[string]any) *bool {
	if modalities := stringList(inputs); modalities != nil {
		found := false
		for _, modality := range modalities {
			if modality == "image" || strings.HasPrefix(strings.ToLower(modality), "image/") {
				found = true
				break
			}
		}
		return &found
	}
	return flagValue(firstNonNull(raw["supports_vision"], raw["supports_image_input"], member(member(raw, "capabilities"), "vision")))
}

// supportedParameters reads the listing's supported_parameters list.
func supportedParameters(raw map[string]any) []string {
	if list, ok := raw["supported_parameters"].([]any); ok {
		return stringList(list)
	}
	if list, ok := raw["supported_parameters"].([]string); ok {
		return list
	}
	return nil
}

// positiveInt rounds a positive size and reports an unknown one as nil.
func positiveInt(value *float64) *int {
	if value == nil || *value <= 0 {
		return nil
	}
	rounded := int(math.Round(*value))
	return &rounded
}

// stringList reads a JSON array of strings ("" entries are kept as written).
func stringList(value any) []string {
	items, ok := value.([]any)
	if !ok {
		if list, ok := value.([]string); ok {
			return list
		}
		return nil
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		if text, ok := item.(string); ok {
			out = append(out, text)
		}
	}
	return out
}

// containsString reports whether list holds value.
func containsString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}
