package app

// The routing numbers the models API adds to each row: reliability, speed and
// price scores plus the availability reason. Score the same catalog snapshot
// the management route is presenting.

import (
	"context"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/catalog"
	"github.com/NeoLabs-Systems/neorouter/internal/routing"
)

// catalogMetrics is the routing domain's scores in the shape the models routes
// read them.
type catalogMetrics struct {
	svc *routing.Service
	now func() time.Time
}

func (m catalogMetrics) ModelMetrics(_ context.Context, model catalog.Entry) catalog.ModelMetrics {
	now := time.Now
	if m.now != nil {
		now = m.now
	}
	at := now()
	row := m.svc.ModelStats(model.Ref, at)
	availability := m.svc.ModelAvailability(model.Ref, at)
	// stats_store.availability's exact JSON: {available:false, reason, until}
	// while cooling down or open, {available:true, halfOpen} otherwise.
	var availabilityJSON any
	if availability.Available {
		availabilityJSON = map[string]any{"available": true, "halfOpen": availability.HalfOpen}
	} else {
		availabilityJSON = map[string]any{"available": false, "reason": availability.Reason, "until": availability.Until}
	}

	out := catalog.ModelMetrics{
		Reliability:  routing.Reliability(row, false, nil),
		Availability: availabilityJSON,
		Penalty:      row.Penalty,
		Successes:    row.Successes,
		Failures:     row.Failures,
	}
	entry := routingEntryOf(model)
	out.SpeedScore = routing.SpeedOf(entry, row)
	out.CostScore = m.svc.CostScore(entry, at)
	return out
}

// ClearCooldown tries a model again right away and closes its breaker.
func (m catalogMetrics) ClearCooldown(_ context.Context, ref int64) {
	m.svc.ClearCooldown(ref, time.Now())
}
