package routing

import (
	"fmt"
	"math"
	"testing"
)

func TestDemandInsightShowsRhythmAndAnswerLengths(t *testing.T) {
	f := newFixture(t)
	now := testNow()
	if empty := f.svc.DemandInsight("u", now); len(empty.Week) != 0 || empty.Ready || len(empty.ByTask) != 0 {
		t.Fatalf("no history: %+v", empty)
	}
	for i := 0; i < predictionMinSamples+2; i++ {
		insertPredictionUsage(t, f, fmt.Sprint(i), "u", "chat", "success", 100, 64, now)
	}
	f.svc.demand.reset() // the empty read above is cached
	insight := f.svc.DemandInsight("u", now)
	if !insight.Ready || insight.Typical != 64 || len(insight.ByTask) != 1 || insight.ByTask[0].Task != "chat" || insight.ByTask[0].Tokens != 64 {
		t.Fatalf("insight = %+v", insight)
	}
	if len(insight.BySize) != 1 || insight.BySize[0].Size != 7 || len(insight.Groups) != 1 {
		t.Fatalf("sizes = %+v, groups = %+v", insight.BySize, insight.Groups)
	}
	if insight.Confidence <= 0 || insight.Confidence >= 1 {
		t.Fatalf("confidence = %v", insight.Confidence)
	}
	// Every request fell in one hour of the week, which gets the whole share.
	sum, peak := 0.0, 0.0
	for _, share := range insight.Week {
		sum += share
		peak = math.Max(peak, share)
	}
	at := now.UTC()
	if len(insight.Week) != 168 || math.Abs(sum-1) > 1e-9 || insight.Week[int(at.Weekday())*24+at.Hour()] != peak || peak < 0.999 {
		t.Fatalf("week sum = %v, peak = %v", sum, peak)
	}
	if other := f.svc.DemandInsight("v", now); len(other.Week) != 0 {
		t.Fatal("another person's history leaked")
	}
}

func TestStreamSpeedReadsTheStreamingMeasurement(t *testing.T) {
	now := testNow()
	var row StatsRow
	if speed := row.StreamSpeed(now); speed.TTFTMs != nil || speed.Confidence != 0 {
		t.Fatalf("blank = %+v", speed)
	}
	row.streamSpeed.record(400, 80, now)
	speed := row.StreamSpeed(now)
	if speed.TTFTMs == nil || *speed.TTFTMs != 400 || speed.TPS == nil || *speed.TPS != 80 || speed.Samples != 1 || speed.Confidence <= 0 {
		t.Fatalf("speed = %+v", speed)
	}
	if m := Memory(); m.OutcomeHalfLifeHours != 24 || m.MinSamples != predictionMinSamples {
		t.Fatalf("memory = %+v", m)
	}
}
