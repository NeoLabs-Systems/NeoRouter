package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neolabs-go/storekeep"
	"github.com/NeoLabs-Systems/neorouter/internal/backup"
)

const day = 24 * time.Hour

// storagePlan is what NeoRouter lets go over time. Only rows with no lasting
// value are listed. Left out on purpose: budget_ledger (a one-time key budget
// sums every row), team_audit, discovery_news and peer_usage_daily, and the
// tables whose owners already trim them (quota_buckets, slot_utilization,
// login_failures, sessions and sign-in challenges).
// NEOROUTER_KEEP_DAYS_<TABLE> changes an age; 0 turns the rule off.
func storagePlan(db *dbx.DB, backupsDir string, getenv func(string) string, log *slog.Logger) storekeep.Plan {
	return storekeep.Plan{
		DB:   db.W,
		Path: db.Path,
		Tables: []storekeep.Table{
			// The request log behind Usage and Analytics, whose views end at
			// 30 days; 90 days is the age it always had.
			{Table: "requests", Column: "created_at", Unit: storekeep.UnixMillis, Keep: 90 * day},
			// Finished video jobs; the upstream result links expire long before.
			{Table: "media_jobs", Column: "created_at", Unit: storekeep.UnixMillis,
				Where: "status IN ('completed', 'failed')", Keep: 180 * day},
			// Email links are retired, never deleted, once used or expired.
			{Table: "user_email_tokens", Column: "expires_at", Unit: storekeep.Text, Keep: 30 * day},
		},
		Backups:   backup.Rotations(backupsDir),
		EnvPrefix: "NEOROUTER",
		Getenv:    getenv,
		Log:       log,
	}
}

// startStorageUpkeep runs the plan daily alongside the other workers.
func (d *deps) startStorageUpkeep(ctx context.Context) {
	if !d.cfg().WorkersEnabled {
		return
	}
	storekeep.Start(ctx, storagePlan(d.db, d.cfg().Paths.Backups, d.getenv, d.log))
}
