package routing

import (
	"math"
	"testing"
	"time"
)

func TestSpeedIsExpectedAsTheModelUsuallyRunsAtThisHour(t *testing.T) {
	f := newFixture(t)
	model := f.entry("m", "a")
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	// Two weeks: quick at night (UTC), half as fast in the afternoon.
	for d := 0; d < 14; d++ {
		for _, hour := range []int{2, 3, 4, 14, 15, 16} {
			tps, ttft := 100.0, 300.0
			if hour >= 14 {
				tps, ttft = 50, 600
			}
			at := day.AddDate(0, 0, d).Add(time.Duration(hour) * time.Hour)
			f.svc.OnSuccess(model, Measurement{TTFTMs: floatPtr(ttft), OutputTokens: tps * 4, GenerationMs: 4000}, nil, at)
		}
	}
	// The last answer came in the afternoon; the next request is at night.
	lastAt := day.AddDate(0, 0, 14).Add(15 * time.Hour)
	f.svc.OnSuccess(model, Measurement{TTFTMs: floatPtr(600), OutputTokens: 200, GenerationMs: 4000}, nil, lastAt)
	night := lastAt.Add(12 * time.Hour)
	measured := f.svc.stats.measured(model.Ref, night)
	now := f.svc.stats.snapshot(model.Ref, night)
	if !(*now.TPS > *measured.TPS*1.4) || !(*now.TTFTMs < *measured.TTFTMs*0.75) {
		t.Fatalf("at night the model is expected faster: tps %v -> %v, ttft %v -> %v", *measured.TPS, *now.TPS, *measured.TTFTMs, *now.TTFTMs)
	}
	same := f.svc.stats.snapshot(model.Ref, lastAt.Add(10*time.Minute))
	if math.Abs(*same.TPS-*measured.TPS) > 1e-9 {
		t.Fatalf("in the hour it was measured, the measurement stands")
	}
	factors := measured.hourSpeed.factors(night)
	if len(factors) != 24 || !(factors[3] > 1.2) || !(factors[15] < 0.85) {
		t.Fatalf("hour factors = %v", factors)
	}
	// It survives a restart.
	f.svc.stats.cache = map[int64]*StatsRow{}
	if reloaded := f.svc.stats.snapshot(model.Ref, night); math.Abs(*reloaded.TPS-*now.TPS) > 1e-6 {
		t.Fatalf("reloaded tps %v, want %v", *reloaded.TPS, *now.TPS)
	}
}

func TestAFewAnswersDoNotMakeAnHourPattern(t *testing.T) {
	var h hourSpeed
	now := time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)
	for i := 0; i < 5; i++ {
		h.record(floatPtr(300), floatPtr(100), now)
		h.record(floatPtr(900), floatPtr(30), now.Add(12*time.Hour))
	}
	if got := h.shift(now.UnixMilli(), now.Add(12*time.Hour), true); got != 1 {
		t.Fatalf("shift with little evidence = %v, want 1", got)
	}
	if h.factors(now) != nil {
		t.Fatalf("no factors yet")
	}
}

func TestAPricierModelMustBeClearlyBetterForItsPrice(t *testing.T) {
	balanced := valueCostShare
	ten := valueBar(floatPtr(10), floatPtr(1), balanced)
	if math.Abs(ten-(similarQuality+valuePerDoubling*math.Log2(10))) > 1e-9 || ten < 0.1 || ten > 0.12 {
		t.Fatalf("10x the price asks about 11%% more: %v", ten)
	}
	if two := valueBar(floatPtr(2), floatPtr(1), balanced); !(two > similarQuality && two < ten) {
		t.Fatalf("2x asks less than 10x: %v", two)
	}
	if free := valueBar(floatPtr(1), floatPtr(0), balanced); free != valueBarMax {
		t.Fatalf("paid against free: %v", free)
	}
	if smart := valueBar(floatPtr(10), floatPtr(1), 0.05); !(smart < ten && smart > similarQuality) {
		t.Fatalf("a style that barely weighs cost asks less: %v", smart)
	}
	if unknown := valueBar(nil, floatPtr(1), balanced); unknown != similarQuality {
		t.Fatalf("unknown price keeps the plain margin: %v", unknown)
	}

	f := newFixture(t)
	premium := f.entry("premium", "a", func(e *Entry) { e.PriceIn, e.PriceOut = floatPtr(10), floatPtr(40) })
	value := f.entry("value", "a", func(e *Entry) { e.PriceIn, e.PriceOut = floatPtr(1), floatPtr(4) })
	candidates := func(premiumQuality float64) []*Candidate {
		return []*Candidate{
			{Entry: premium, Score: 1, OwnCost: f.svc.costOf(premium, testNow()), Quality: premiumQuality},
			{Entry: value, Score: 0.9, OwnCost: f.svc.costOf(value, testNow()), Quality: 0.7},
		}
	}
	one := func(*Entry) float64 { return 1 }
	// 6% better at 10x the price: not worth it.
	slightly := candidates(0.7 * 1.06)
	f.svc.preferCheaperEquals(slightly, balanced, nil, one)
	if !slightly[0].PricierEqual || !(slightly[0].Score < slightly[1].Score) {
		t.Fatalf("a slightly better model at 10x the price drops behind: %+v", slightly[0])
	}
	// 25% better: worth paying for.
	clearly := candidates(0.7 * 1.25)
	f.svc.preferCheaperEquals(clearly, balanced, nil, one)
	if clearly[0].PricierEqual || clearly[0].Score != 1 {
		t.Fatalf("a clearly better model keeps its place")
	}
}
