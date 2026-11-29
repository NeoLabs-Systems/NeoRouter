package claudeproxy

import (
	"regexp"
	"strings"
)

// Target identifies which upstream handles a model request.
type Target string

const (
	TargetAnthropic Target = "anthropic"
	TargetNeoRouter Target = "neorouter"
)

var (
	autoModelRE   = regexp.MustCompile(`(?i)^auto(?:[-:].+)?$`)
	poolModelRE   = regexp.MustCompile(`(?i)^pool:.+`)
	contextSuffix = regexp.MustCompile(`(?i)\[\d+[km]\]$`)
)

// nativeClaudeAliases are Claude Code's built-in picker aliases that resolve to
// first-party Anthropic models.
var nativeClaudeAliases = map[string]bool{
	"default":  true,
	"opus":     true,
	"sonnet":   true,
	"haiku":    true,
	"opusplan": true,
}

// ClassifyModel decides whether requestedModel goes directly to Anthropic using
// the caller's existing subscription or routes through NeoRouter.
//
// Rules:
//  1. Empty model passes through to Anthropic untouched.
//  2. Explicit NeoRouter routes ("auto*", "pool:*") and provider-prefixed IDs
//     containing "/" ("ollama/qwen-coder", "anthropic/claude-sonnet-4-6") route
//     to NeoRouter. Native Anthropic model IDs never contain "/".
//  3. Native Claude IDs ("claude-*") and built-in Claude Code aliases ("opus",
//     "sonnet", "haiku", "opusplan", "default", including "[1m]" context tags),
//     plus any user-configured PassthroughPattern, route directly to Anthropic.
//  4. Any other model name ("qwen-coder", "gpt-oss", "deepseek", custom group
//     names, or pinned NeoRouter models) routes to NeoRouter.
func (c Config) ClassifyModel(requestedModel string) Target {
	trimmed := strings.TrimSpace(requestedModel)
	if trimmed == "" {
		return TargetAnthropic
	}
	base := strings.TrimSpace(contextSuffix.ReplaceAllString(trimmed, ""))
	lower := strings.ToLower(base)

	if autoModelRE.MatchString(base) || poolModelRE.MatchString(base) || strings.Contains(base, "/") {
		return TargetNeoRouter
	}
	for _, pinned := range c.Models {
		if strings.EqualFold(pinned, trimmed) || strings.EqualFold(pinned, base) {
			if !isNativeClaudeName(lower) {
				return TargetNeoRouter
			}
		}
	}
	if isNativeClaudeName(lower) {
		return TargetAnthropic
	}
	if c.passthroughRE != nil && (c.passthroughRE.MatchString(trimmed) || c.passthroughRE.MatchString(base)) {
		return TargetAnthropic
	}
	return TargetNeoRouter
}

func isNativeClaudeName(lower string) bool {
	if nativeClaudeAliases[lower] {
		return true
	}
	return strings.HasPrefix(lower, "claude-")
}

// ResolveNeoRouterModel maps a short user-typed model name (e.g. "qwen-coder"
// or "deepseek") onto a concrete NeoRouter model ID when the catalog makes an
// unambiguous match and NeoRouter would not already resolve it directly.
//
// When requested already matches an advertised ID, is an auto/pool route, or
// shares a bare ModelID across providers (which NeoRouter's router load-balances
// natively), requested is returned unchanged.
func ResolveNeoRouterModel(requested string, catalog []CatalogModel) string {
	trimmed := strings.TrimSpace(requested)
	if trimmed == "" || autoModelRE.MatchString(trimmed) || poolModelRE.MatchString(trimmed) {
		return trimmed
	}
	clean := strings.TrimSpace(contextSuffix.ReplaceAllString(trimmed, ""))
	if len(catalog) == 0 {
		return clean
	}

	// 1. Exact catalog ID match (case-insensitive).
	for _, entry := range catalog {
		if strings.EqualFold(entry.ID, clean) {
			return entry.ID
		}
	}
	if strings.Contains(clean, "/") {
		return clean
	}

	// 2. Exact bare model ID after provider slug ("ollama/qwen-coder" -> "qwen-coder").
	// If multiple providers carry the exact bare ModelID, pass the bare name so
	// NeoRouter's router ranks and falls back across all of them.
	var exactTail []string
	for _, entry := range catalog {
		if entry.Auto || entry.Group != "" {
			continue
		}
		_, tail, hasSlash := strings.Cut(entry.ID, "/")
		if hasSlash && strings.EqualFold(tail, clean) {
			exactTail = append(exactTail, entry.ID)
		}
	}
	if len(exactTail) == 1 {
		return exactTail[0]
	}
	if len(exactTail) > 1 {
		return clean
	}

	// 3. Exact final path segment for nested IDs ("openrouter/qwen/qwen-coder" -> "qwen-coder")
	// or tagless base ("ollama/qwen-coder:32b" -> "qwen-coder").
	var segmentMatches []string
	for _, entry := range catalog {
		if entry.Auto || entry.Group != "" {
			continue
		}
		last := lastSegment(entry.ID)
		baseTag, _, _ := strings.Cut(last, ":")
		if strings.EqualFold(last, clean) || strings.EqualFold(baseTag, clean) {
			segmentMatches = append(segmentMatches, entry.ID)
		}
	}
	if len(segmentMatches) == 1 {
		return segmentMatches[0]
	}

	// 4. Provider slug or word-prefix match when a user types "/model deepseek"
	// and has e.g. "deepseek/deepseek-chat" in their catalog.
	lower := strings.ToLower(clean)
	var prefixMatches []string
	for _, entry := range catalog {
		if entry.Auto || entry.Group != "" {
			continue
		}
		provider, tail, _ := strings.Cut(strings.ToLower(entry.ID), "/")
		last := strings.ToLower(lastSegment(entry.ID))
		if provider == lower || hasTokenPrefix(tail, lower) || hasTokenPrefix(last, lower) {
			prefixMatches = append(prefixMatches, entry.ID)
		}
	}
	if len(prefixMatches) > 0 {
		// Prefer the first catalog match (NeoRouter returns catalog entries in
		// deterministic priority order).
		return prefixMatches[0]
	}
	return clean
}

func lastSegment(id string) string {
	if idx := strings.LastIndexByte(id, '/'); idx >= 0 && idx+1 < len(id) {
		return id[idx+1:]
	}
	return id
}

func hasTokenPrefix(candidate, prefix string) bool {
	if candidate == prefix {
		return true
	}
	if !strings.HasPrefix(candidate, prefix) {
		return false
	}
	next := candidate[len(prefix)]
	return next == '-' || next == '_' || next == '.' || next == ':'
}
