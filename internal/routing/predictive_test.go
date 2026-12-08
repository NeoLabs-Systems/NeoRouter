package routing

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/config"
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
	fastStart := StatsRow{TTFTMs: floatPtr(300), TPS: floatPtr(40)}
	fastDecode := StatsRow{TTFTMs: floatPtr(1800), TPS: floatPtr(150)}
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
		if _, ok := predictedSpeed(StatsRow{TTFTMs: floatPtr(300), TPS: rate}, &requestForecast{inputTokens: 100, outputTokens: 10}); ok {
			t.Fatalf("invalid throughput accepted: %v", rate)
		}
	}
}

func TestPredictedCostChangesWithTokenMix(t *testing.T) {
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
		f := &requestForecast{inputTokens: tc.input, outputTokens: tc.output}
		a, aOK := predictedCost(cheapInput, f)
		b, bOK := predictedCost(cheapOutput, f)
		if !aOK || !bOK || (a > b) != tc.first {
			t.Fatalf("token mix %+v: cost scores %v/%v, valid %v/%v", tc, a, b, aOK, bOK)
		}
	}
	f := &requestForecast{inputTokens: 100, outputTokens: 10}
	for _, entry := range []*Entry{
		{IsPlan: true},
		{IsFree: true},
		{IsFlatRate: true},
		{UnitPrice: floatPtr(1)},
		{PriceIn: floatPtr(1)},
		{PriceIn: floatPtr(-1), PriceOut: floatPtr(1)},
		{PriceIn: floatPtr(math.NaN()), PriceOut: floatPtr(1)},
		{PriceIn: floatPtr(1), PriceOut: floatPtr(math.Inf(1))},
	} {
		if _, ok := predictedCost(entry, f); ok {
			t.Fatalf("unexpected predicted price for %+v", entry)
		}
	}
	if cost, ok := predictedCost(&Entry{PriceIn: floatPtr(0), PriceOut: floatPtr(0)}, f); !ok || cost != 1 {
		t.Fatalf("zero price = %v/%v", cost, ok)
	}
}

func TestForecastConfidenceFadesWithStaleSpeed(t *testing.T) {
	now := testNow()
	freshAt, staleAt := now.UnixMilli(), now.Add(-30*24*time.Hour).UnixMilli()
	f := &requestForecast{inputTokens: 100, outputTokens: 10, confidence: 1}
	entry := &Entry{IsFree: true}
	stats := StatsRow{TTFTMs: floatPtr(300), TPS: floatPtr(40), Samples: 100, LastSuccessAt: &freshAt}
	fresh, stale, future := Features{Speed: 0.5}, Features{Speed: 0.5}, Features{Speed: 0.5}
	applyForecast(&fresh, entry, stats, f, now)
	stats.LastSuccessAt = &staleAt
	applyForecast(&stale, entry, stats, f, now)
	futureAt := now.Add(time.Hour).UnixMilli()
	stats.LastSuccessAt = &futureAt
	applyForecast(&future, entry, stats, f, now)
	if fresh.Speed <= stale.Speed || math.Abs(stale.Speed-0.5) > 1e-6 || future.Speed != 0.5 {
		t.Fatalf("fresh=%v stale=%v future=%v", fresh.Speed, stale.Speed, future.Speed)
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
	insertPredictionUsage(t, f, "old", "u", "chat", "success", 100, 8000, now.Add(-predictionHistoryAge-time.Hour))
	insertPredictionUsage(t, f, "future", "u", "chat", "success", 100, 8000, now.Add(time.Hour))
	p := f.svc.predictor.profile("u", now)
	if p == nil || p.all.weight != predictionMinSamples+1 {
		t.Fatalf("profile = %+v", p)
	}
	if got := p.forecast("chat", 100, nil); got == nil || got.outputTokens != 64 {
		t.Fatalf("forecast = %+v", got)
	}
	if got := f.svc.predictor.profile("v", now).forecast("chat", 100, nil); got != nil {
		t.Fatalf("other tenant's sparse history: %+v", got)
	}
	if p2 := f.svc.predictor.profile("u", now.Add(time.Second)); p2 != p {
		t.Fatal("fresh profile should be reused")
	}
	if p2 := f.svc.predictor.profile("u", now.Add(predictionCacheTTL)); p2 == p {
		t.Fatal("expired profile was reused")
	}
}

func TestPredictionCacheFailureAndCapacity(t *testing.T) {
	f := newFixture(t)
	now := testNow()
	store := newPredictionStore(nil)
	if got := store.profile("u", now); got != nil {
		t.Fatalf("missing DB = %+v", got)
	}
	store = f.svc.predictor
	// A concurrent miss must not block or duplicate a query.
	store.loading["u"] = true
	if got := store.profile("u", now); got != nil {
		t.Fatalf("in-progress load = %+v", got)
	}
	delete(store.loading, "u")
	for i := 0; i < predictionCacheLimit+2; i++ {
		store.profile(fmt.Sprint(i), now.Add(time.Duration(i)*time.Millisecond))
	}
	if len(store.cache) != predictionCacheLimit {
		t.Fatalf("cache size = %d", len(store.cache))
	}
}

func TestAdaptiveRankRetainsProviderSpeedDifferencesAndCanBeDisabled(t *testing.T) {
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
	cfg := testConfig()
	cfg.Routing.PredictiveRouting = false
	f.svc.opts.Cfg = func() config.Config { return cfg }
	plan = makePlan("auto:fast", func(opts *PlanOptions) { opts.Now = now })
	ranked = plan.Rank(RankOptions{Now: now})
	if len(ranked) != 2 || math.Abs(ranked[0].Score-ranked[1].Score) > 1e-12 {
		t.Fatalf("disabled predictor should retain baseline sibling normalization: %+v", ranked)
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
