package routing

import (
	"testing"
	"time"
)

func TestPrivacyHardFilterAndTieBreaker(t *testing.T) {
	f := newFixture(t)
	now := time.Now()
	low := f.entry("low", "a", func(e *Entry) {
		e.ID = "a/low"
		e.PrivacyScore = intPtr(3)
		e.Intelligence = float64Ptr(0.7)
	})
	unknown := f.entry("unknown", "b", func(e *Entry) {
		e.ID = "b/unknown"
		e.PrivacyScore = nil
		e.Intelligence = float64Ptr(0.7)
	})
	high := f.entry("high", "c", func(e *Entry) {
		e.ID = "c/high"
		e.PrivacyScore = intPtr(9)
		e.Intelligence = float64Ptr(0.7)
	})
	f.catalog.entries = []*Entry{low, unknown, high}

	t.Run("key minPrivacyScore rejects lower and unknown scores even on LastResort", func(t *testing.T) {
		ctx := &PlanContext{
			Key:        RouterKey{MinPrivacyScore: intPtr(8)},
			LastResort: true,
		}
		if reason := f.svc.Rejection(low, ctx, now); reason != "below_min_privacy" {
			t.Fatalf("low rejection = %q, want below_min_privacy", reason)
		}
		if reason := f.svc.Rejection(unknown, ctx, now); reason != "below_min_privacy" {
			t.Fatalf("unknown rejection = %q, want below_min_privacy", reason)
		}
		if reason := f.svc.Rejection(high, ctx, now); reason != "" {
			t.Fatalf("high rejection = %q, want empty", reason)
		}
	})

	t.Run("per-request MinPrivacyScore only tightens key floor", func(t *testing.T) {
		ctx := &PlanContext{
			Key:             RouterKey{MinPrivacyScore: intPtr(8)},
			MinPrivacyScore: intPtr(2),
		}
		if eff := ctx.EffectiveMinPrivacy(); eff == nil || *eff != 8 {
			t.Fatalf("effective = %v, want 8", eff)
		}
		ctxTighter := &PlanContext{
			Key:             RouterKey{MinPrivacyScore: intPtr(4)},
			MinPrivacyScore: intPtr(10),
		}
		if eff := ctxTighter.EffectiveMinPrivacy(); eff == nil || *eff != 10 {
			t.Fatalf("effective = %v, want 10", eff)
		}
		if reason := f.svc.Rejection(high, ctxTighter, now); reason != "below_min_privacy" {
			t.Fatalf("high rejection at floor 10 = %q, want below_min_privacy", reason)
		}
	})

	t.Run("auto-router applies tiny privacy preference among equal models", func(t *testing.T) {
		opts := scoreOptions{Weights: Weights{Intelligence: 1, Speed: 1, Reliability: 1, Cost: 1}, Now: now}
		sLow := f.svc.score(low, opts)
		sHigh := f.svc.score(high, opts)
		if !(sHigh.Score > sLow.Score) {
			t.Fatalf("expected high privacy (%f) > low privacy (%f)", sHigh.Score, sLow.Score)
		}
		// Ensure nudge stays tiny (< 3% difference).
		ratio := sHigh.Score / sLow.Score
		if ratio > 1.031 {
			t.Fatalf("privacy boost ratio = %f, expected <= 1.03", ratio)
		}
	})
}
