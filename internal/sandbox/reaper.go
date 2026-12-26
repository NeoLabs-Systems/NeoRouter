package sandbox

import (
	"context"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// Reap inspects every active sandbox: accrues elapsed vCPU/memory/USD usage
// into SQLite, and stops any sandbox whose idle timeout or maximum lifetime
// has expired. Safe to call on a short periodic timer (e.g. every 30s).
func (s *Service) Reap(ctx context.Context) error {
	active, err := s.listAllActive(ctx)
	if err != nil {
		return err
	}
	now := s.now()
	nowMS := now.UnixMilli()
	for i := range active {
		rec := &active[i]
		idleExceeded := nowMS-rec.LastActivityAt >= int64(rec.IdleTimeoutSec)*1000
		lifeExceeded := nowMS-rec.CreatedAt >= int64(rec.MaxLifetimeSec)*1000
		if idleExceeded {
			if _, err := s.stopRecord(ctx, rec, StatusExpired, "idle_timeout"); err != nil {
				s.log.Warn("sandbox: failed to reap idle sandbox", "sandboxId", rec.ID, "error", err)
			}
			continue
		}
		if lifeExceeded {
			if _, err := s.stopRecord(ctx, rec, StatusExpired, "max_lifetime"); err != nil {
				s.log.Warn("sandbox: failed to reap expired sandbox", "sandboxId", rec.ID, "error", err)
			}
			continue
		}
		s.accrueRecord(ctx, rec, now)
	}
	return nil
}

// accrueRecord advances resource accounting for a running sandbox from its
// last_accrued_at timestamp to now.
func (s *Service) accrueRecord(ctx context.Context, rec *Record, now time.Time) {
	nowMS := now.UnixMilli()
	elapsedMS := nowMS - rec.LastAccruedAt
	if elapsedMS <= 0 {
		return
	}
	elapsedSec := float64(elapsedMS) / 1000.0
	deltaVCPUSec := elapsedSec * rec.VCPUs
	memGiB := float64(rec.MemoryMiB) / 1024.0
	deltaMemGiBSec := elapsedSec * memGiB

	var deltaCostUSD float64
	periodKey := now.UTC().Format("2006-01")
	if rec.AccountID != nil && *rec.AccountID != "" && s.accounts != nil {
		if adapter := s.accounts.Adapter(*rec.AccountID); adapter != nil {
			def := adapter.Definition()
			if def.Sandbox != nil {
				periodKey = PeriodKey(def.Sandbox.Allowance, now)
				deltaCostUSD = (elapsedSec / 3600.0) * hourlyCost(def.Sandbox, rec.VCPUs, rec.MemoryMiB)
			}
			if meter, ok := adapter.(providers.SandboxMeter); ok {
				meterCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
				measured, metered, err := meter.SandboxCPUSeconds(meterCtx, rec.UpstreamID)
				cancel()
				if err != nil {
					// Nothing is recorded, so the next reading covers this time.
					s.log.Warn("sandbox: failed to read billed CPU time", "sandboxId", rec.ID, "error", err)
					return
				}
				if metered {
					deltaVCPUSec = max(0, measured-rec.AccruedVCPUSec)
					if def.Sandbox != nil {
						deltaCostUSD = deltaVCPUSec/3600.0*def.Sandbox.Rates.VCPUHourUSD + deltaMemGiBSec/3600.0*def.Sandbox.Rates.MemoryGiBHourUSD
					}
				}
			}
		}
	}
	if err := s.recordAccrual(ctx, rec, periodKey, deltaVCPUSec, deltaMemGiBSec, deltaCostUSD, nowMS); err != nil {
		s.log.Warn("sandbox: failed to accrue resource usage", "sandboxId", rec.ID, "error", err)
	}
}
