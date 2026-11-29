package app

// The last seams: the request-log counters the processing page shows and the
// boot sequence.

import (
	"context"

	"github.com/NeoLabs-Systems/neorouter/internal/processing"
)

// processingStats is the /api/v1/processing/stats query: what the shield and
// the compressor did over the last 30 days.
func (d *deps) processingStats(ctx context.Context, userID string, sinceMillis int64) (processing.Stats, error) {
	stats := processing.Stats{Days: 30}
	row := d.db.R.QueryRowContext(ctx,
		`SELECT COUNT(*), SUM(redacted_count > 0), SUM(redacted_count),
			SUM(compression_saved_tokens > 0), SUM(compression_saved_tokens)
		 FROM requests WHERE user_id = ? AND created_at >= ?`, userID, sinceMillis)
	var requests, protected, redacted, compressed, saved *int64
	if err := row.Scan(&requests, &protected, &redacted, &compressed, &saved); err != nil {
		return stats, err
	}
	stats.Requests = intOr(requests)
	stats.ProtectedRequests = intOr(protected)
	stats.Redacted = intOr(redacted)
	stats.CompressedRequests = intOr(compressed)
	stats.SavedTokens = intOr(saved)
	return stats, nil
}

func intOr(value *int64) int {
	if value == nil {
		return 0
	}
	return int(*value)
}

// startReporting runs the boot sequence: the routing initializer, the
// scheduler, the privacy filter and local models resuming, the pool relays, the
// sampler the public status page reads, and telemetry.
func (d *deps) startReporting(ctx context.Context) {
	if err := d.Routing.Initialize(ctx); err != nil {
		d.log.Warn("routing initialize", "error", err)
	}
	d.Scheduler.Start(ctx)
	d.Processing.Privacy.Resume(ctx)
	d.Local.Resume(ctx)
	d.Pools.StartRelays(ctx)

	history := d.Status.History
	history.Start(ctx, func(sampleCtx context.Context) (string, error) {
		return d.Status.Public(sampleCtx).Status, nil
	})
	d.startTelemetry(ctx)
}
