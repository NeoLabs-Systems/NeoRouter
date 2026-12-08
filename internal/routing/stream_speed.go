package routing

import "time"

// The existing speed metrics also serve non-streaming requests, whose TPS
// includes first-token latency. Completion forecasts require TTFT and decode
// rate measured on the same successful streaming attempt. Keep this evidence
// in the same model_stats record without changing the catalog's general speed.
type streamSpeedStats struct {
	ttftMs  *float64
	tps     *float64
	samples float64
	at      int64
}

func (s streamSpeedStats) freshness(now time.Time) float64 {
	if !positiveFinite(s.samples) || now.UnixMilli() < s.at {
		return 0
	}
	return pow(0.5, float64(now.UnixMilli()-s.at)/float64(outcomeHalfLifeMs))
}

func (s streamSpeedStats) confidence(now time.Time) float64 {
	return s.freshness(now) * s.samples / (s.samples + policyOutputPriorSamples)
}

func (s *streamSpeedStats) record(ttft, tps float64, now time.Time) {
	if !positiveFinite(ttft) || !positiveFinite(tps) || (s.samples > 0 && now.UnixMilli() < s.at) {
		return
	}
	support := s.samples * s.freshness(now)
	// After a long gap, don't let an obsolete average dominate new evidence.
	if support < 0.5 || s.ttftMs == nil || s.tps == nil ||
		!positiveFinite(*s.ttftMs) || !positiveFinite(*s.tps) {
		s.ttftMs, s.tps = nil, nil
		support = 0
	}
	s.ttftMs = ewmaFloat(s.ttftMs, ttft)
	s.tps = ewmaFloat(s.tps, tps)
	s.samples = support + 1
	s.at = now.UnixMilli()
}
