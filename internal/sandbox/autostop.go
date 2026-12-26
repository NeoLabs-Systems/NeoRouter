package sandbox

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"time"
)

const (
	AutoStopSmart = "smart"
	AutoStopFixed = "fixed"

	SmartMinIdleSec = 90 // 1.5 minutes floor so active agents aren't interrupted

	settingKeyAutoStopMode = "sandbox.autostop_mode"
)

// ActivityProfile holds rolling online statistics for one scope ("global" or
// "key:<router_key_id>") used by the self-learning auto-stop controller.
type ActivityProfile struct {
	UserID            string
	ScopeKey          string
	SampleCount       int
	SessionCount      int
	OrphanCount       int
	GapEWMASec        float64
	GapEWMVarSec      float64
	GapP95Sec         float64
	AvgCmdsPerSession float64
	SavedVCPUSec      float64
	UpdatedAt         int64
}

// LearningSummary exposes the self-learning auto-stop state for the UI.
type LearningSummary struct {
	Mode                    string  `json:"mode"`
	Confidence              string  `json:"confidence"` // warming_up | adapting | learned
	TotalSamples            int     `json:"totalSamples"`
	TotalSessions           int     `json:"totalSessions"`
	LearnedIdleSec          int     `json:"learnedIdleSec"`
	P95GapSec               int     `json:"p95GapSec"`
	AvgCommandsPerSession   float64 `json:"avgCommandsPerSession"`
	EstimatedSavedVCPUHours float64 `json:"estimatedSavedVcpuHours"`
	ProfileCount            int     `json:"profileCount"`
	Summary                 string  `json:"summary"`
}

func normalizeAutoStopMode(raw string) string {
	if raw == AutoStopFixed {
		return AutoStopFixed
	}
	return AutoStopSmart
}

func (s *Service) getActivityProfile(ctx context.Context, userID, scopeKey string) (*ActivityProfile, error) {
	var p ActivityProfile
	err := s.db.R.QueryRowContext(ctx,
		`SELECT user_id, scope_key, sample_count, session_count, orphan_count,
		        gap_ewma_sec, gap_ewmvar_sec, gap_p95_sec, avg_cmds_per_session, saved_vcpu_sec, updated_at
		 FROM sandbox_activity_profiles WHERE user_id = ? AND scope_key = ?`,
		userID, scopeKey).Scan(
		&p.UserID, &p.ScopeKey, &p.SampleCount, &p.SessionCount, &p.OrphanCount,
		&p.GapEWMASec, &p.GapEWMVarSec, &p.GapP95Sec, &p.AvgCmdsPerSession, &p.SavedVCPUSec, &p.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("sandbox: read activity profile: %w", err)
	}
	return &p, nil
}

func (s *Service) upsertActivityProfile(ctx context.Context, p ActivityProfile) error {
	_, err := s.db.W.ExecContext(ctx,
		`INSERT INTO sandbox_activity_profiles
		 (user_id, scope_key, sample_count, session_count, orphan_count,
		  gap_ewma_sec, gap_ewmvar_sec, gap_p95_sec, avg_cmds_per_session, saved_vcpu_sec, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(user_id, scope_key) DO UPDATE SET
		  sample_count = excluded.sample_count,
		  session_count = excluded.session_count,
		  orphan_count = excluded.orphan_count,
		  gap_ewma_sec = excluded.gap_ewma_sec,
		  gap_ewmvar_sec = excluded.gap_ewmvar_sec,
		  gap_p95_sec = excluded.gap_p95_sec,
		  avg_cmds_per_session = excluded.avg_cmds_per_session,
		  saved_vcpu_sec = excluded.saved_vcpu_sec,
		  updated_at = excluded.updated_at`,
		p.UserID, p.ScopeKey, p.SampleCount, p.SessionCount, p.OrphanCount,
		p.GapEWMASec, p.GapEWMVarSec, p.GapP95Sec, p.AvgCmdsPerSession, p.SavedVCPUSec, p.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("sandbox: write activity profile: %w", err)
	}
	return nil
}

func (s *Service) countKeyProfiles(ctx context.Context, userID string) int {
	var n int
	_ = s.db.R.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sandbox_activity_profiles WHERE user_id = ? AND scope_key LIKE 'key:%'`,
		userID).Scan(&n)
	return n
}

// ComputeIdleTimeout calculates the effective idle timeout in seconds, the mode
// applied, and a short human-readable explanation for the current sandbox state.
func (s *Service) ComputeIdleTimeout(
	ctx context.Context,
	userID, keyID string,
	rules Rules,
	cmdCount int,
	lastExecDurationMS int64,
	remainingRatio float64,
) (int, string, string) {
	ceiling := rules.IdleTimeoutSec
	if ceiling < MinIdleTimeoutSec {
		ceiling = DefaultIdleTimeoutSec
	}
	mode := normalizeAutoStopMode(rules.AutoStopMode)
	if mode == AutoStopFixed {
		return ceiling, AutoStopFixed, fmt.Sprintf("fixed %s", formatShortDuration(ceiling))
	}

	floor := SmartMinIdleSec
	if floor > ceiling {
		floor = ceiling
	}

	globalProf, _ := s.getActivityProfile(ctx, userID, "global")
	var keyProf *ActivityProfile
	if keyID != "" {
		keyProf, _ = s.getActivityProfile(ctx, userID, "key:"+keyID)
	}
	blended := blendProfiles(keyProf, globalProf)

	// Before any command has run, protect against orphaned starts with a tighter
	// startup grace window.
	if cmdCount <= 0 {
		startup := int(math.Round(float64(ceiling) * 0.4))
		if startup < 120 {
			startup = 120
		}
		if blended.SessionCount >= 3 && float64(blended.OrphanCount)/float64(blended.SessionCount) > 0.35 {
			startup = minInt(startup, 120)
		}
		if remainingRatio >= 0 && remainingRatio < 0.15 {
			startup = int(math.Round(float64(startup) * 0.75))
		}
		startup = clampIdle(round15(startup), floor, ceiling)
		return startup, AutoStopSmart, "startup grace"
	}

	// No historical gap samples yet: start gently below ceiling while observing.
	if blended.SampleCount == 0 {
		initial := int(math.Round(float64(ceiling) * 0.6))
		if initial < 180 {
			initial = 180
		}
		if remainingRatio >= 0 && remainingRatio < 0.15 {
			initial = int(math.Round(float64(initial) * 0.7))
		}
		initial = clampIdle(round15(initial), floor, ceiling)
		return initial, AutoStopSmart, "learning cadence"
	}

	std := math.Sqrt(math.Max(0, blended.GapEWMVarSec))
	p95 := math.Max(blended.GapP95Sec, blended.GapEWMASec+1.65*std)
	target := p95*1.45 + 45.0
	reason := fmt.Sprintf("learned from %d pauses", blended.SampleCount)

	// Burst / one-shot script detection: very few commands and short pauses.
	if blended.SessionCount >= 3 && blended.AvgCmdsPerSession > 0 && blended.AvgCmdsPerSession <= 2.2 && p95 <= 30 {
		if target > 150 {
			target = 150
		}
		reason = "fast-stop burst pattern"
	}

	// Heavy build/test momentum: give the agent a little extra time to read logs.
	if lastExecDurationMS >= 30_000 {
		target += 60
		reason = "extended after long command"
	}

	// Allowance conservation when remaining free quota is running low.
	if remainingRatio >= 0 && remainingRatio < 0.15 {
		target *= 0.65
		reason = "conserving low allowance"
	}

	sec := clampIdle(round15(int(math.Round(target))), floor, ceiling)
	return sec, AutoStopSmart, reason
}

func blendProfiles(keyProf, globalProf *ActivityProfile) ActivityProfile {
	switch {
	case keyProf == nil && globalProf == nil:
		return ActivityProfile{}
	case keyProf == nil:
		return *globalProf
	case globalProf == nil:
		return *keyProf
	}
	w := math.Min(1.0, float64(keyProf.SampleCount)/6.0)
	if keyProf.SampleCount == 0 {
		w = 0
	}
	sw := math.Min(1.0, float64(keyProf.SessionCount)/4.0)
	return ActivityProfile{
		SampleCount:       keyProf.SampleCount + globalProf.SampleCount,
		SessionCount:      keyProf.SessionCount + globalProf.SessionCount,
		OrphanCount:       keyProf.OrphanCount + globalProf.OrphanCount,
		GapEWMASec:        w*keyProf.GapEWMASec + (1-w)*globalProf.GapEWMASec,
		GapEWMVarSec:      w*keyProf.GapEWMVarSec + (1-w)*globalProf.GapEWMVarSec,
		GapP95Sec:         w*keyProf.GapP95Sec + (1-w)*globalProf.GapP95Sec,
		AvgCmdsPerSession: sw*keyProf.AvgCmdsPerSession + (1-sw)*globalProf.AvgCmdsPerSession,
		SavedVCPUSec:      globalProf.SavedVCPUSec,
	}
}

// observeActivityGap updates both global and per-key rolling gap statistics
// when a running sandbox receives another command or file operation.
func (s *Service) observeActivityGap(ctx context.Context, rec *Record, nowMS int64) {
	if rec == nil || rec.CommandCount < 1 {
		return
	}
	gapSec := float64(nowMS-rec.LastActivityAt) / 1000.0
	if gapSec < 1.0 || gapSec > 3600.0 {
		return
	}
	scopes := []string{"global"}
	if rec.RouterKeyID != nil && *rec.RouterKeyID != "" {
		scopes = append(scopes, "key:"+*rec.RouterKeyID)
	}
	for _, scope := range scopes {
		prof, err := s.getActivityProfile(ctx, rec.UserID, scope)
		if err != nil {
			continue
		}
		if prof == nil {
			prof = &ActivityProfile{UserID: rec.UserID, ScopeKey: scope}
		}
		prof.SampleCount++
		if prof.SampleCount == 1 {
			prof.GapEWMASec = gapSec
			prof.GapEWMVarSec = 0
			prof.GapP95Sec = gapSec
		} else {
			const alpha = 0.22
			diff := gapSec - prof.GapEWMASec
			prof.GapEWMASec += alpha * diff
			prof.GapEWMVarSec = (1 - alpha) * (prof.GapEWMVarSec + alpha*diff*diff)
			// Asymmetric quantile tracker approximating p95: adapts upward quickly
			// on longer agent think-times, decays smoothly when pauses stay short.
			if gapSec > prof.GapP95Sec {
				prof.GapP95Sec += 0.28 * (gapSec - prof.GapP95Sec)
			} else {
				prof.GapP95Sec -= 0.04 * (prof.GapP95Sec - gapSec)
			}
		}
		prof.UpdatedAt = nowMS
		_ = s.upsertActivityProfile(ctx, *prof)
	}
}

// observeSessionEnd updates session-level patterns (commands/session, orphan
// starts, and estimated vCPU-seconds saved compared to the fixed ceiling).
func (s *Service) observeSessionEnd(ctx context.Context, rec *Record, stopReason string, now time.Time) {
	if rec == nil {
		return
	}
	rules := s.RulesFor(ctx, rec.UserID)
	savedVCPUSec := 0.0
	if stopReason == "idle_timeout" && rec.AutoStopMode == AutoStopSmart && rec.IdleTimeoutSec < rules.IdleTimeoutSec {
		savedVCPUSec = float64(rules.IdleTimeoutSec-rec.IdleTimeoutSec) * rec.VCPUs
	}

	scopes := []string{"global"}
	if rec.RouterKeyID != nil && *rec.RouterKeyID != "" {
		scopes = append(scopes, "key:"+*rec.RouterKeyID)
	}
	nowMS := now.UnixMilli()
	for _, scope := range scopes {
		prof, err := s.getActivityProfile(ctx, rec.UserID, scope)
		if err != nil {
			continue
		}
		if prof == nil {
			prof = &ActivityProfile{UserID: rec.UserID, ScopeKey: scope}
		}
		prof.SessionCount++
		if rec.CommandCount == 0 {
			prof.OrphanCount++
		}
		cmds := float64(rec.CommandCount)
		if prof.SessionCount == 1 {
			prof.AvgCmdsPerSession = cmds
		} else {
			prof.AvgCmdsPerSession = 0.75*prof.AvgCmdsPerSession + 0.25*cmds
		}
		if scope == "global" && savedVCPUSec > 0 {
			prof.SavedVCPUSec += savedVCPUSec
		}
		prof.UpdatedAt = nowMS
		_ = s.upsertActivityProfile(ctx, *prof)
	}
}

// LearningOverview builds the self-learning summary shown on the Sandboxes page.
func (s *Service) LearningOverview(ctx context.Context, userID string, rules Rules) LearningSummary {
	mode := normalizeAutoStopMode(rules.AutoStopMode)
	globalProf, _ := s.getActivityProfile(ctx, userID, "global")
	learnedSec, _, _ := s.ComputeIdleTimeout(ctx, userID, "", rules, 1, 0, 1.0)
	out := LearningSummary{
		Mode:           mode,
		Confidence:     "warming_up",
		LearnedIdleSec: learnedSec,
		ProfileCount:   s.countKeyProfiles(ctx, userID),
	}
	if globalProf != nil {
		out.TotalSamples = globalProf.SampleCount
		out.TotalSessions = globalProf.SessionCount
		out.P95GapSec = int(math.Round(globalProf.GapP95Sec))
		out.AvgCommandsPerSession = math.Round(globalProf.AvgCmdsPerSession*10) / 10
		out.EstimatedSavedVCPUHours = math.Round((globalProf.SavedVCPUSec/3600.0)*100) / 100
	}
	switch {
	case out.TotalSamples >= 8:
		out.Confidence = "learned"
	case out.TotalSamples >= 2:
		out.Confidence = "adapting"
	default:
		out.Confidence = "warming_up"
	}
	if mode == AutoStopFixed {
		out.Summary = fmt.Sprintf("Fixed %s idle timeout (learning paused).", formatShortDuration(rules.IdleTimeoutSec))
	} else if out.TotalSamples == 0 {
		out.Summary = fmt.Sprintf("Watching command cadence; starts at %s with a %s ceiling.", formatShortDuration(learnedSec), formatShortDuration(rules.IdleTimeoutSec))
	} else {
		out.Summary = fmt.Sprintf("Learned %s idle stop from %d pauses (p95 gap %s, ceiling %s).",
			formatShortDuration(learnedSec), out.TotalSamples, formatShortDuration(out.P95GapSec), formatShortDuration(rules.IdleTimeoutSec))
	}
	return out
}

func round15(sec int) int {
	return ((sec + 7) / 15) * 15
}

func clampIdle(v, minV, maxV int) int {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func formatShortDuration(sec int) string {
	if sec < 60 {
		return fmt.Sprintf("%ds", sec)
	}
	if sec%60 == 0 {
		return fmt.Sprintf("%dm", sec/60)
	}
	return fmt.Sprintf("%.1fm", float64(sec)/60.0)
}
