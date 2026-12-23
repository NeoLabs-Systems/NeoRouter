package providers

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Hosts built on the New API gateway (XLLM.APP) list bare model ids at
// /v1/models and publish everything else (price, limits, groups) in a public
// price list, GET /api/pricing. This turns that list into ordinary listing
// fields, so NormalizeModel reads it like any other provider's.

// newAPITier matches a price expression with a single unconditional tier,
// such as tier("base", p * 0.2 + c * 0.5 + cr * 0.04).
var newAPITier = regexp.MustCompile(`^\s*tier\(\s*"[^"]*"\s*,([^()?:]*)\)\s*$`)

// NewAPIDetails reads a New API price list into listing fields by model id.
func NewAPIDetails(data any) map[string]map[string]any {
	ratios := object(member(data, "group_ratio"))
	entries, _ := member(data, "data").([]any)
	details := make(map[string]map[string]any, len(entries))
	for _, item := range entries {
		entry := object(item)
		id := strings.TrimSpace(jsString(firstNonNull(entry["model_name"], "")))
		if id == "" {
			continue
		}
		detail := map[string]any{}
		for from, to := range map[string]string{
			"display_name":      "display_name",
			"context_length":    "context_length",
			"max_output_tokens": "max_output_tokens",
			"input_modalities":  "input_modalities",
			"enable_groups":     "groups",
		} {
			if value := entry[from]; value != nil && value != "" {
				detail[to] = value
			}
		}
		if outputs := entry["output_modalities"]; outputs != nil {
			detail["architecture"] = map[string]any{"output_modalities": outputs}
		}
		// Tags are one comma-separated string. A missing tag proves nothing, as
		// most models carry none.
		if text, ok := entry["tags"].(string); ok {
			var tags []any
			for _, tag := range strings.Split(text, ",") {
				tag = strings.TrimSpace(tag)
				switch strings.ToLower(tag) {
				case "":
					continue
				case "tools":
					detail["supports_tools"] = true
				case "reasoning":
					detail["supports_reasoning"] = true
				}
				tags = append(tags, tag)
			}
			detail["tags"] = tags
		}
		if pricing := newAPIPricing(entry, ratios); pricing != nil {
			detail["pricing"] = pricing
		}
		details[id] = detail
	}
	return details
}

// newAPIPricing reads a single-tier price expression, in USD per million
// tokens: p is the prompt, c the completion and cr a cache read. Anything it
// does not fully understand is no price at all, never a guess.
func newAPIPricing(entry, ratios map[string]any) map[string]any {
	if jsString(entry["billing_mode"]) != "tiered_expr" {
		return nil
	}
	match := newAPITier.FindStringSubmatch(jsString(entry["billing_expr"]))
	if match == nil {
		return nil
	}
	prices := map[string]float64{}
	for _, term := range strings.Split(match[1], "+") {
		name, amount, ok := strings.Cut(term, "*")
		name = strings.TrimSpace(name)
		value, err := strconv.ParseFloat(strings.TrimSpace(amount), 64)
		if !ok || err != nil || value < 0 || math.IsInf(value, 0) || math.IsNaN(value) {
			return nil
		}
		if _, twice := prices[name]; twice || (name != "p" && name != "c" && name != "cr") {
			return nil
		}
		prices[name] = value
	}
	_, hasInput := prices["p"]
	_, hasOutput := prices["c"]
	if !hasInput || !hasOutput {
		return nil
	}
	// A group can multiply the price. Which one a key uses is not listed, so
	// the dearest counts.
	factor := -1.0
	for _, group := range stringList(entry["enable_groups"]) {
		if ratio := ToNumber(ratios[group]); ratio != nil {
			factor = math.Max(factor, *ratio)
		}
	}
	if factor < 0 {
		factor = 1
	}
	pricing := map[string]any{"input_per_m": prices["p"] * factor, "output_per_m": prices["c"] * factor}
	if cached, ok := prices["cr"]; ok {
		pricing["cached_input_per_m"] = cached * factor
	}
	return pricing
}

// WithDetails fills the fields a listing entry leaves out. The entry's own
// values win.
func WithDetails(raw, details map[string]any) map[string]any {
	merged := make(map[string]any, len(raw)+len(details))
	for key, value := range details {
		merged[key] = value
	}
	for key, value := range raw {
		if value != nil {
			merged[key] = value
		}
	}
	return merged
}

// GroupPrivacy is the zero-retention promise a provider makes for whole model
// groups, nil when none of the model's groups has it.
func GroupPrivacy(policy *PrivacyPolicy, raw map[string]any) *ModelPrivacy {
	if policy == nil {
		return nil
	}
	for _, label := range groupLabels(raw) {
		for _, group := range policy.ZeroRetentionGroups {
			if strings.EqualFold(label, group) {
				return &ModelPrivacy{
					HasStrictZDR: true,
					Notes:        "The provider promises zero data retention and no training for its " + group + " models.",
				}
			}
		}
	}
	return nil
}
