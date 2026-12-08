package routing

import (
	"fmt"
	"math"
	"testing"
	"time"
)

func TestForecastUsesTaskAndInputSize(t *testing.T) {
	profile := newOutputProfile()
	for i := 0; i < 50; i++ {
		profile.add("chat", 32, 20, 1)
		profile.add("coding", 2048, 800, 1)
	}
	short := profile.forecast("chat", 32, nil)
	long := profile.forecast("coding", 2048, nil)
	if short == nil || long == nil || short.outputTokens >= long.outputTokens {
		t.Fatalf("short = %+v, long = %+v", short, long)
	}
	cap := 64
	if got := profile.forecast("coding", 2048, &cap); got == nil || got.outputTokens != 64 {
		t.Fatalf("capped forecast = %+v", got)
	}
	unknown := profile.forecast("unknown", 2048, nil)
	if unknown == nil || unknown.outputTokens <= short.outputTokens || unknown.outputTokens > long.outputTokens {
		t.Fatalf("unknown task = %+v, want shrinkage to broader size history", unknown)
	}
}

func TestForecastRejectsColdSparseAndInvalidHistory(t *testing.T) {
	var absent *outputProfile
	if got := absent.forecast("chat", 32, nil); got != nil {
		t.Fatalf("cold-start forecast = %+v", got)
	}
	p := newOutputProfile()
	p.add("chat", 32, 50, 1)
	p.add("chat", 32, math.NaN(), 1)
	p.add("chat", 32, math.Inf(1), 1)
	p.add("chat", 0, 100, 1)
	p.add("chat", 32, 100, -1)
	if got := p.forecast("chat", 32, nil); got != nil {
		t.Fatalf("sparse forecast = %+v", got)
	}
	for i := 0; i < 30; i++ {
		p.add("chat", 32, 100, 1)
	}
	for _, cap := range []int{0, -1} {
		if got := p.forecast("chat", 32, &cap); got != nil {
			t.Fatalf("invalid cap %d: %+v", cap, got)
		}
	}
	if got := p.forecast("chat", 0, nil); got != nil {
		t.Fatalf("invalid input: %+v", got)
	}
}

func TestPredictedSpeedChangesWithOutputLength(t *testing.T) {
	fastStart := streamSpeedStats{ttftMs: floatPtr(300), tps: floatPtr(40)}
	fastDecode := streamSpeedStats{ttftMs: floatPtr(1800), tps: floatPtr(150)}
	for _, tc := range []struct {
		output float64
		first  bool
	}{
		{10, true},
		{1000, false},
	} {
		f := &requestForecast{inputTokens: 100, outputTokens: tc.output}
		a, aOK := predictedSpeed(fastStart, f)
		b, bOK := predictedSpeed(fastDecode, f)
		if !aOK || !bOK || (a > b) != tc.first {
			t.Fatalf("output %v: speed scores %v/%v, valid %v/%v", tc.output, a, b, aOK, bOK)
		}
	}
	for _, rate := range []*float64{nil, floatPtr(0), floatPtr(-1), floatPtr(math.NaN()), floatPtr(math.Inf(1))} {
		if _, ok := predictedSpeed(streamSpeedStats{ttftMs: floatPtr(300), tps: rate}, &requestForecast{inputTokens: 100, outputTokens: 10}); ok {
			t.Fatalf("invalid throughput accepted: %v", rate)
		}
	}
}

func TestPredictedCostChangesWithTokenMix(t *testing.T) {
	f := newFixture(t)
	now := testNow()
	cheapInput := &Entry{PriceIn: floatPtr(1), PriceOut: floatPtr(10)}
	cheapOutput := &Entry{PriceIn: floatPtr(5), PriceOut: floatPtr(1)}
	for _, tc := range []struct {
		input  int
		output float64
		first  bool
	}{
		{2000, 20, true},
		{20, 2000, false},
	} {
		forecast := &requestForecast{inputTokens: tc.input, outputTokens: tc.output, confidence: 1}
		a := f.svc.costFor(cheapInput, now, forecast)
		b := f.svc.costFor(cheapOutput, now, forecast)
		if (a > b) != tc.first {
			t.Fatalf("token mix %+v: cost scores %v/%v", tc, a, b)
		}
	}
	forecast := &requestForecast{inputTokens: 100, outputTokens: 10, confidence: 1}
	for _, entry := range []*Entry{
		{PriceIn: floatPtr(1)},
		{PriceIn: floatPtr(-1), PriceOut: floatPtr(1)},
		{PriceIn: floatPtr(math.NaN()), PriceOut: floatPtr(1)},
		{PriceIn: floatPtr(1), PriceOut: floatPtr(math.Inf(1))},
		{UnitPrice: floatPtr(-1), PriceUnit: "image"},
	} {
		if got := f.svc.costFor(entry, now, forecast); got != unknownPriceCost {
			t.Fatalf("invalid price for %+v scored %v", entry, got)
		}
	}
	for _, entry := range []*Entry{
		{IsFree: true},
		{IsFlatRate: true},
		{PriceIn: floatPtr(0), PriceOut: floatPtr(0)},
	} {
		if got := f.svc.costFor(entry, now, forecast); got != 1 {
			t.Fatalf("free price for %+v scored %v", entry, got)
		}
	}
	media := &Entry{UnitPrice: floatPtr(0.01), PriceUnit: "image"}
	if f.svc.costFor(media, now, forecast) != f.svc.costOf(media, now) {
		t.Fatal("token forecast changed media pricing")
	}
	forecast.confidence = 0
	if f.svc.costFor(cheapInput, now, forecast) != f.svc.costOf(cheapInput, now) {
		t.Fatal("zero confidence did not preserve the context-free prior")
	}
}

func TestForecastConfidenceFadesWithStaleSpeed(t *testing.T) {
	now := testNow()
	freshAt, staleAt := now.UnixMilli(), now.Add(-30*24*time.Hour).UnixMilli()
	f := &requestForecast{inputTokens: 100, outputTokens: 10, confidence: 1}
	entry := &Entry{IsFree: true}
	stats := StatsRow{TTFTMs: floatPtr(300), TPS: floatPtr(40), Samples: 100, LastSuccessAt: &freshAt,
		streamSpeed: streamSpeedStats{ttftMs: floatPtr(300), tps: floatPtr(40), samples: 100, at: freshAt}}
	base := SpeedOf(entry, stats)
	fresh := speedFor(entry, stats, f, now)
	stats.streamSpeed.at = staleAt
	stale := speedFor(entry, stats, f, now)
	futureAt := now.Add(time.Hour).UnixMilli()
	stats.streamSpeed.at = futureAt
	future := speedFor(entry, stats, f, now)
	if fresh <= stale || math.Abs(stale-base) > 1e-6 || future != base {
		t.Fatalf("base=%v fresh=%v stale=%v future=%v", base, fresh, stale, future)
	}
}

func insertPredictionUsage(t *testing.T, f *fixture, id, user, capability, status string, input, output int, at time.Time) {
	t.Helper()
	if _, err := f.db.W.Exec(`INSERT INTO requests
		(id, user_id, created_at, api_format, requested_model, status, input_tokens, output_tokens, capability, task)
		VALUES (?, ?, ?, 'openai', 'auto', ?, ?, ?, ?, 'chat')`,
		id, user, at.UnixMilli(), status, input, output, capability); err != nil {
		t.Fatalf("insert request: %v", err)
	}
}

func TestPredictionHistoryIsLocalBoundedAndChatOnly(t *testing.T) {
	f := newFixture(t)
	now := testNow()
	for i := 0; i < predictionMinSamples+1; i++ {
		insertPredictionUsage(t, f, fmt.Sprint(i), "u", "chat", "success", 100, 64, now)
	}
	insertPredictionUsage(t, f, "other", "v", "chat", "success", 100, 9000, now)
	insertPredictionUsage(t, f, "media", "u", "embedding", "success", 100, 5000, now)
	insertPredictionUsage(t, f, "error", "u", "chat", "error", 100, 4000, now)
	insertPredictionUsage(t, f, "unknown", "u", "chat", "success", 100, 0, now)
	insertPredictionUsage(t, f, "old", "u", "chat", "success", 100, 8000, now.Add(-time.Duration(policyHistoryMs)*time.Millisecond-time.Hour))
	insertPredictionUsage(t, f, "future", "u", "chat", "success", 100, 8000, now.Add(time.Hour))
	p := f.svc.demand.profile("u", now, false)
	if p == nil || p.chat.all.weight != predictionMinSamples+1 {
		t.Fatalf("profile = %+v", p)
	}
	if got := p.chat.forecast("chat", 100, nil); got == nil || got.outputTokens != 64 {
		t.Fatalf("forecast = %+v", got)
	}
	other := f.svc.demand.profile("v", now, false)
	if other == nil || other.chat.forecast("chat", 100, nil) != nil {
		t.Fatalf("other tenant's sparse history: %+v", other)
	}
	if p2 := f.svc.demand.profile("u", now.Add(time.Second), false); p2 != p {
		t.Fatal("fresh profile should be reused")
	}
	// A partial chat snapshot must not be used for quota pacing. A full
	// snapshot includes media and zero-output usage, and serves both callers.
	full := f.svc.demandProfileFor("u", now)
	if full == p || full.total.weight != predictionMinSamples+3 || full.chat.all.weight != p.chat.all.weight {
		t.Fatalf("complete history = %+v", full)
	}
	if got := f.svc.demand.profile("u", now, false); got != full {
		t.Fatal("prediction did not reuse the complete pacing history")
	}
	if p2 := f.svc.demand.profile("u", now.Add(time.Duration(policyCacheMs)*time.Millisecond), false); p2 == full {
		t.Fatal("expired profile was reused")
	}
}

func TestPredictionCacheFailureAndCapacity(t *testing.T) {
	f := newFixture(t)
	now := testNow()
	store := newDemandStore(nil)
	if got := store.profile("u", now, false); got != nil {
		t.Fatalf("missing DB = %+v", got)
	}
	store = f.svc.demand
	// A concurrent miss must not block or duplicate a query.
	store.loading["u"] = make(chan struct{})
	if got := store.profile("u", now, false); got != nil {
		t.Fatalf("in-progress load = %+v", got)
	}
	delete(store.loading, "u")
	for i := 0; i < predictionCacheLimit+2; i++ {
		store.profile(fmt.Sprint(i), now.Add(time.Duration(i)*time.Millisecond), false)
	}
	if len(store.cache) != predictionCacheLimit {
		t.Fatalf("cache size = %d", len(store.cache))
	}
}

func TestAdaptiveRankRetainsProviderSpeedDifferencesAndRespectsProfile(t *testing.T) {
	f, makePlan := groupsFixture(t)
	now := time.Now()
	for i := 0; i < 50; i++ {
		insertPredictionUsage(t, f, fmt.Sprint(i), "u", "chat", "success", 1000, 800, now)
	}
	for _, entry := range f.catalog.entries {
		tps := 30.0
		if entry.AccountID == "b" {
			tps = 150
		}
		for i := 0; i < 40; i++ {
			f.svc.OnSuccess(entry, Measurement{TTFTMs: floatPtr(500), OutputTokens: 800, GenerationMs: 800000 / tps}, nil, now)
		}
	}
	plan := makePlan("auto:fast", func(opts *PlanOptions) { opts.Now = now })
	ranked := plan.Rank(RankOptions{Now: now})
	if len(ranked) != 2 || ranked[0].Entry.AccountID != "b" || ranked[0].Score <= ranked[1].Score {
		t.Fatalf("predictive ranking failed to distinguish same-model accounts: %+v", ranked)
	}
	plan = makePlan("auto:fast", func(opts *PlanOptions) { opts.Now = now })
	plan.Profile.Constraints.Adaptive = false
	ranked = plan.Rank(RankOptions{Now: now})
	if len(ranked) != 2 || math.Abs(ranked[0].Score-ranked[1].Score) > 1e-12 {
		t.Fatalf("non-adaptive profile should retain baseline sibling normalization: %+v", ranked)
	}
}

func TestPredictionNeverBypassesPrivacyFilter(t *testing.T) {
	f, makePlan := groupsFixture(t)
	now := time.Now()
	for _, entry := range f.catalog.entries {
		entry.PrivacyScore = intPtr(2)
		if entry.AccountID == "b" {
			entry.PrivacyScore = intPtr(9)
		}
	}
	for i := 0; i < 20; i++ {
		insertPredictionUsage(t, f, fmt.Sprint(i), "u", "chat", "success", 1000, 800, now)
	}
	plan := makePlan("auto", func(opts *PlanOptions) {
		opts.Now = now
		opts.Key.MinPrivacyScore = intPtr(8)
	})
	ranked := plan.Rank(RankOptions{IncludeRejected: true, Now: now})
	if len(ranked) != 2 || ranked[0].Entry.AccountID != "b" || ranked[1].Rejected != "below_min_privacy" {
		t.Fatalf("privacy filter was not preserved: %+v", ranked)
	}
}
