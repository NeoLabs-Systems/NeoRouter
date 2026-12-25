package sandbox

import (
	"context"
	"testing"
	"time"
)

func TestSmartAutoStopLearnsCadenceAndConservesAllowance(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	userID := "u1"
	keyID := "key-1"

	rules := h.svc.RulesFor(ctx, userID)
	if rules.AutoStopMode != AutoStopSmart {
		t.Fatalf("default AutoStopMode = %q, want %q", rules.AutoStopMode, AutoStopSmart)
	}

	// Startup grace (0 commands) should be tighter than the 10-minute ceiling.
	startupSec, mode, reason := h.svc.ComputeIdleTimeout(ctx, userID, keyID, rules, 0, 0, 1.0)
	if mode != AutoStopSmart || startupSec >= rules.IdleTimeoutSec {
		t.Fatalf("startup grace = (%d, %s, %s), want smart < %d", startupSec, mode, reason, rules.IdleTimeoutSec)
	}

	// Simulate a fast burst script key (short 10s pauses, 2 cmds/session).
	rec := &Record{
		ID:             "sbx_burst",
		UserID:         userID,
		RouterKeyID:    &keyID,
		VCPUs:          2,
		IdleTimeoutSec: startupSec,
		AutoStopMode:   AutoStopSmart,
		CommandCount:   1,
		LastActivityAt: h.now.UnixMilli(),
	}
	for i := 0; i < 6; i++ {
		h.now = h.now.Add(10 * time.Second)
		h.svc.observeActivityGap(ctx, rec, h.now.UnixMilli())
		rec.LastActivityAt = h.now.UnixMilli()
		rec.CommandCount++
	}
	rec.CommandCount = 2
	for i := 0; i < 4; i++ {
		h.svc.observeSessionEnd(ctx, rec, "idle_timeout", h.now)
	}

	burstSec, _, burstReason := h.svc.ComputeIdleTimeout(ctx, userID, keyID, rules, 2, 0, 1.0)
	if burstSec > 180 {
		t.Fatalf("burst pattern idle = %ds (%s), want <= 180s", burstSec, burstReason)
	}

	// Low remaining free allowance (<15%) tightens further (down to SmartMinIdleSec floor).
	lowSec, _, lowReason := h.svc.ComputeIdleTimeout(ctx, userID, keyID, rules, 2, 0, 0.10)
	if lowSec > burstSec || lowSec < SmartMinIdleSec {
		t.Fatalf("low allowance idle = %ds (%s), want between %d and %d", lowSec, lowReason, SmartMinIdleSec, burstSec)
	}

	// Heavy long-running exec (>30s) adds grace time.
	heavySec, _, _ := h.svc.ComputeIdleTimeout(ctx, userID, keyID, rules, 2, 45_000, 1.0)
	if heavySec <= burstSec {
		t.Fatalf("heavy exec idle = %ds, want > burst idle %ds", heavySec, burstSec)
	}

	// Learning summary should report observed samples and saved vCPU-hours.
	summary := h.svc.LearningOverview(ctx, userID, rules)
	if summary.TotalSamples < 6 || summary.TotalSessions < 4 || summary.EstimatedSavedVCPUHours <= 0 {
		t.Fatalf("unexpected learning summary: %+v", summary)
	}

	// Switching to fixed mode honors exact IdleTimeoutSec ceiling.
	fixedMode := AutoStopFixed
	updated, err := h.svc.UpdateRules(ctx, userID, RulesPatch{AutoStopMode: &fixedMode})
	if err != nil {
		t.Fatalf("UpdateRules fixed: %v", err)
	}
	fixedSec, fMode, _ := h.svc.ComputeIdleTimeout(ctx, userID, keyID, updated, 0, 0, 0.05)
	if fMode != AutoStopFixed || fixedSec != updated.IdleTimeoutSec {
		t.Fatalf("fixed mode = (%d, %s), want (%d, fixed)", fixedSec, fMode, updated.IdleTimeoutSec)
	}
}
