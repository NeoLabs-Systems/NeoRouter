// Package censorship rates how readily a model refuses, on a small ordered
// scale, and filters models by a lowest and highest allowed level. It works
// like the privacy score: a rating per model, a range on the key or request,
// and models outside it are skipped.
package censorship

import (
	"regexp"
	"strings"
)

// The levels, from most guarded to least.
const (
	Strict     = "strict"
	Standard   = "standard"
	Relaxed    = "relaxed"
	Uncensored = "uncensored"
)

// Levels lists every level in order.
var Levels = []string{Strict, Standard, Relaxed, Uncensored}

// Where a rating came from, strongest first.
const (
	SourceManual  = "manual"
	SourceListing = "provider_listing"
	SourceName    = "name"
	SourceGuess   = "guess"
)

// Rating is one model's censorship level.
type Rating struct {
	Level string `json:"level"`
	// Source is manual | provider_listing | name | guess.
	Source string `json:"source"`
	// Guess marks a default with no signal behind it.
	Guess bool `json:"guess,omitempty"`
}

// Rank is the level's position on the scale (0 = strict), or -1 when it is
// not a level.
func Rank(level string) int {
	for i, item := range Levels {
		if item == level {
			return i
		}
	}
	return -1
}

// Valid reports whether level is one of the levels.
func Valid(level string) bool { return Rank(level) >= 0 }

// Normalize trims and lowercases a level, returning "" when it is not one.
func Normalize(level string) string {
	level = strings.ToLower(strings.TrimSpace(level))
	if Valid(level) {
		return level
	}
	return ""
}

// nameSignal is a term in a model id or name that moves its rating.
type nameSignal struct {
	pattern *regexp.Regexp
	level   string
}

// nameSignals are terms that mark a model whose refusals were removed or
// loosened. These models are often missing from provider listings, so the
// name is the most reliable hint. The strongest match wins.
var nameSignals = []nameSignal{
	{regexp.MustCompile(`abliterat`), Uncensored},
	{regexp.MustCompile(`uncensor`), Uncensored},
	{regexp.MustCompile(`unfilter`), Uncensored},
	{regexp.MustCompile(`heretic`), Uncensored},
	{regexp.MustCompile(`(^|[^a-z])dolphin`), Relaxed},
	{regexp.MustCompile(`(^|[^a-z])hermes`), Relaxed},
}

// FromName returns the level a model's id or display name points to, or ""
// when neither carries a signal.
func FromName(names ...string) string {
	best := ""
	for _, name := range names {
		lower := strings.ToLower(name)
		if lower == "" {
			continue
		}
		for _, signal := range nameSignals {
			if signal.pattern.MatchString(lower) && Rank(signal.level) > Rank(best) {
				best = signal.level
			}
		}
	}
	return best
}

// groupUncensored matches a provider's group label that says refusals were
// removed; groupNegated the same words turned around ("non-abliterated").
var (
	groupUncensored = regexp.MustCompile(`(^|[^a-z])(abliterat|uncensor|unfilter)`)
	groupNegated    = regexp.MustCompile(`(^|[^a-z])(non|not|no)[^a-z]*(abliterat|uncensor|unfilter)`)
)

// FromGroup returns the level a provider's own group labels or tags state, or
// "" for none. Only labels that plainly say uncensored count: "Standard" is as
// often a price tier, and "Hermes" a model family, as a statement on refusals.
func FromGroup(labels ...string) string {
	for _, label := range labels {
		lower := strings.ToLower(label)
		if groupUncensored.MatchString(lower) && !groupNegated.MatchString(lower) {
			return Uncensored
		}
	}
	return ""
}

// Evaluate rates one model. Precedence, strongest first: the owner's manual
// override, the provider listing's own statement, the name signals, then
// Standard marked as a guess.
func Evaluate(manual, listed, modelID, name string) Rating {
	if level := Normalize(manual); level != "" {
		return Rating{Level: level, Source: SourceManual}
	}
	if level := Normalize(listed); level != "" {
		return Rating{Level: level, Source: SourceListing}
	}
	if level := FromName(modelID, name); level != "" {
		return Rating{Level: level, Source: SourceName}
	}
	return Rating{Level: Standard, Source: SourceGuess, Guess: true}
}

// Range is an allowed span of levels; an empty bound is open.
type Range struct {
	Min string
	Max string
}

// Active reports whether the range filters anything.
func (r Range) Active() bool { return Normalize(r.Min) != "" || Normalize(r.Max) != "" }

// Allows reports whether a level lies in the range. An unrated model counts
// as a guessed Standard.
func (r Range) Allows(level string) bool {
	rank := Rank(level)
	if rank < 0 {
		rank = Rank(Standard)
	}
	if min := Rank(Normalize(r.Min)); min >= 0 && rank < min {
		return false
	}
	if max := Rank(Normalize(r.Max)); max >= 0 && rank > max {
		return false
	}
	return true
}

// Narrow returns the tighter of two ranges: the higher minimum and the lower
// maximum, so a request can only narrow what its key allows.
func Narrow(a, b Range) Range {
	out := Range{Min: Normalize(a.Min), Max: Normalize(a.Max)}
	if min := Normalize(b.Min); min != "" && Rank(min) > Rank(out.Min) {
		out.Min = min
	}
	if max := Normalize(b.Max); max != "" && (out.Max == "" || Rank(max) < Rank(out.Max)) {
		out.Max = max
	}
	return out
}
