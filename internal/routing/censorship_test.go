package routing

import (
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/censorship"
)

func TestCensorshipRangeFilter(t *testing.T) {
	f := newFixture(t)
	now := time.Now()
	strict := f.entry("strict", "a", func(e *Entry) { e.ID = "a/strict"; e.Censorship = censorship.Strict })
	guessed := f.entry("guessed", "b", func(e *Entry) { e.ID = "b/guessed"; e.Censorship = censorship.Standard; e.CensorshipGuess = true })
	open := f.entry("open", "c", func(e *Entry) { e.ID = "c/open"; e.Censorship = censorship.Uncensored })
	f.catalog.entries = []*Entry{strict, guessed, open}

	t.Run("no range allows every level", func(t *testing.T) {
		ctx := &PlanContext{}
		for _, entry := range f.catalog.entries {
			if reason := f.svc.Rejection(entry, ctx, now); reason != "" {
				t.Fatalf("%s rejection = %q, want empty", entry.ID, reason)
			}
		}
	})

	t.Run("strict only leaves out guesses and relaxed models, even as a last resort", func(t *testing.T) {
		ctx := &PlanContext{Key: RouterKey{MaxCensorship: censorship.Strict}, LastResort: true}
		if reason := f.svc.Rejection(strict, ctx, now); reason != "" {
			t.Fatalf("strict rejection = %q", reason)
		}
		for _, entry := range []*Entry{guessed, open} {
			if reason := f.svc.Rejection(entry, ctx, now); reason != "censorship_not_allowed" {
				t.Fatalf("%s rejection = %q, want censorship_not_allowed", entry.ID, reason)
			}
		}
	})

	t.Run("a request only narrows the key's range", func(t *testing.T) {
		ctx := &PlanContext{
			Key:        RouterKey{MinCensorship: censorship.Relaxed},
			Censorship: censorship.Range{Min: censorship.Strict},
		}
		if got := ctx.EffectiveCensorship(); got.Min != censorship.Relaxed {
			t.Fatalf("effective = %+v, want min relaxed", got)
		}
		if reason := f.svc.Rejection(guessed, ctx, now); reason != "censorship_not_allowed" {
			t.Fatalf("guessed rejection = %q, want censorship_not_allowed", reason)
		}
		if reason := f.svc.Rejection(open, ctx, now); reason != "" {
			t.Fatalf("open rejection = %q", reason)
		}
		tighter := &PlanContext{Censorship: censorship.Range{Max: censorship.Standard}}
		if reason := f.svc.Rejection(open, tighter, now); reason != "censorship_not_allowed" {
			t.Fatalf("request max: open rejection = %q", reason)
		}
	})

	t.Run("the explanation groups it with the key's limits", func(t *testing.T) {
		if got := rejectionLabel("censorship_not_allowed"); got != "are not allowed for this key" {
			t.Fatalf("label = %q", got)
		}
	})
}
