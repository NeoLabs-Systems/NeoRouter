package routing

import (
	"math"
	"testing"
	"time"
)

func TestStreamSpeedEvidenceIgnoresUnpairedSuccesses(t *testing.T) {
	f := newFixture(t)
	entry := f.entry("m", "a")
	now := testNow()
	forecast := &requestForecast{inputTokens: 100, outputTokens: 100, confidence: 1}
	paired := Measurement{TTFTMs: floatPtr(200), OutputTokens: 101, GenerationMs: 1000}
	first := f.svc.stats.recordSuccess(entry.Ref, paired, now)
	approx(t, *first.streamSpeed.tps, 100)
	approx(t, first.streamSpeed.samples, 1)
	later := now.Add(30 * 24 * time.Hour)
	for i := 0; i < 30; i++ {
		f.svc.stats.recordSuccess(entry.Ref, Measurement{OutputTokens: 200, GenerationMs: 4000}, later)
	}
	// A short stream measures TTFT, but has no reliable decode sample.
	f.svc.stats.recordSuccess(entry.Ref, Measurement{TTFTMs: floatPtr(1000), OutputTokens: 2, GenerationMs: 10}, later)
	for _, invalid := range []Measurement{
		{TTFTMs: floatPtr(math.NaN()), OutputTokens: 100, GenerationMs: 1000},
		{TTFTMs: floatPtr(100), OutputTokens: math.Inf(1), GenerationMs: 1000},
		{TTFTMs: floatPtr(100), OutputTokens: 100, GenerationMs: math.Inf(1)},
	} {
		f.svc.stats.recordSuccess(entry.Ref, invalid, later)
	}
	// Reload from SQLite, proving the evidence survives a restart and is not
	// reconstructed from the general success timestamp or mixed TPS.
	reloaded := newStatsStore(f.db, f.svc.log()).snapshot(entry.Ref, later)
	if reloaded.streamSpeed.at != now.UnixMilli() || reloaded.LastSuccessAt == nil || *reloaded.LastSuccessAt != later.UnixMilli() {
		t.Fatalf("measurement vs success timestamps: %+v", reloaded)
	}
	approx(t, reloaded.streamSpeed.samples, 1)
	approx(t, *reloaded.streamSpeed.ttftMs, 200)
	approx(t, *reloaded.streamSpeed.tps, 100)
	if math.Abs(speedFor(entry, reloaded, forecast, later)-SpeedOf(entry, reloaded)) > 1e-8 {
		t.Fatal("unpaired successes revived stale streaming evidence")
	}
	refreshed := f.svc.stats.recordSuccess(entry.Ref, Measurement{TTFTMs: floatPtr(700), OutputTokens: 101, GenerationMs: 2000}, later)
	approx(t, refreshed.streamSpeed.samples, 1)
	approx(t, *refreshed.streamSpeed.ttftMs, 700)
	approx(t, *refreshed.streamSpeed.tps, 50)
	if refreshed.streamSpeed.at != later.UnixMilli() {
		t.Fatal("new paired observation did not refresh evidence")
	}
}

func TestLegacySpeedHasNoPairedEvidence(t *testing.T) {
	now := testNow()
	at := now.UnixMilli()
	entry := &Entry{}
	stats := StatsRow{TTFTMs: floatPtr(300), TPS: floatPtr(100), Samples: 1000, LastSuccessAt: &at}
	forecast := &requestForecast{inputTokens: 100, outputTokens: 100, confidence: 1}
	if got := speedFor(entry, stats, forecast, now); got != SpeedOf(entry, stats) {
		t.Fatalf("legacy mixed measurements should use the existing speed prior: %v", got)
	}
}

func TestStreamSpeedSupportDecaysBetweenPairedObservations(t *testing.T) {
	now := testNow()
	var speed streamSpeedStats
	speed.record(100, 50, now)
	speed.record(100, 50, now.Add(time.Hour))
	if speed.samples <= 1 || speed.samples >= 2 {
		t.Fatalf("expected decayed support between one and two: %v", speed.samples)
	}
	before := speed
	speed.record(500, 10, now)
	if speed.at != before.at || speed.samples != before.samples || speed.ttftMs != before.ttftMs || speed.tps != before.tps {
		t.Fatal("out-of-order sample changed the latest evidence")
	}
}
