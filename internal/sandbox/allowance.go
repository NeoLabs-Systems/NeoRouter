package sandbox

import (
	"context"
	"math"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// PeriodKey returns the SQLite bucket key for an allowance period:
// "YYYY-MM" in UTC for monthly renewing allowances, "lifetime" for one-time credits.
func PeriodKey(allowance *providers.SandboxAllowance, now time.Time) string {
	if allowance == nil {
		return now.UTC().Format("2006-01")
	}
	if allowance.Period == "one_time" {
		return "lifetime"
	}
	return now.UTC().Format("2006-01")
}

// NextMonthReset returns the start of the next UTC calendar month (unix ms).
func NextMonthReset(now time.Time) int64 {
	u := now.UTC()
	next := time.Date(u.Year(), u.Month()+1, 1, 0, 0, 0, 0, time.UTC)
	return next.UnixMilli()
}

// AllowanceSnapshot summarizes what an account has left in its current window.
type AllowanceSnapshot struct {
	Metric          string  `json:"metric"` // vcpu_hours | credit_usd | ""
	Period          string  `json:"period"` // monthly | one_time | ""
	Total           float64 `json:"total"`
	Used            float64 `json:"used"`
	Remaining       float64 `json:"remaining"`
	RemainingRatio  float64 `json:"remainingRatio"`
	EstimatedHours  float64 `json:"estimatedHours"`
	ResetsAt        *int64  `json:"resetsAt"`
	HardStop        bool    `json:"hardStop"`
	Exhausted       bool    `json:"exhausted"`
	MemoryTotalGiBH float64 `json:"memoryTotalGibHours,omitempty"`
	MemoryUsedGiBH  float64 `json:"memoryUsedGibHours,omitempty"`
	HourlyCostUSD   float64 `json:"hourlyCostUsd"`
	Note            *string `json:"note"`
	// Source says who the figures come from: provider | estimate.
	Source string `json:"source"`
	// CheckedAt is when the provider reported them (unix ms), nil for an
	// estimate.
	CheckedAt *int64 `json:"checkedAt"`
}

// defaultSize returns the effective VM size (vCPUs, memoryMiB) for a request
// against a sandbox definition.
func defaultSize(spec *providers.SandboxSpec, reqVCPUs float64, reqMemoryMiB int) (float64, int) {
	vcpus := reqVCPUs
	if vcpus <= 0 {
		if spec != nil && spec.Rates.DefaultVCPUs > 0 {
			vcpus = spec.Rates.DefaultVCPUs
		} else {
			vcpus = 2
		}
	}
	mem := reqMemoryMiB
	if mem <= 0 {
		if spec != nil && spec.Rates.DefaultMemoryMiB > 0 {
			mem = spec.Rates.DefaultMemoryMiB
		} else {
			mem = 2048
		}
	}
	return vcpus, mem
}

// hourlyCost calculates estimated USD per hour for a VM size on def.
func hourlyCost(spec *providers.SandboxSpec, vcpus float64, memoryMiB int) float64 {
	if spec == nil {
		return 0
	}
	memGiB := float64(memoryMiB) / 1024.0
	return vcpus*spec.Rates.VCPUHourUSD + memGiB*spec.Rates.MemoryGiBHourUSD
}

// snapshotAllowance is what one connected sandbox account has left: as the
// provider reports it, or else as estimated from the sandboxes started here.
func (s *Service) snapshotAllowance(ctx context.Context, acct AccountInfo, reqVCPUs float64, reqMemoryMiB int, now time.Time) (AllowanceSnapshot, error) {
	snap, err := s.estimateAllowance(ctx, acct, reqVCPUs, reqMemoryMiB, now)
	if err != nil {
		return snap, err
	}
	if live, readAt := s.liveFor(acct.ID); live != nil {
		var allowance *providers.SandboxAllowance
		if acct.Definition.Sandbox != nil {
			allowance = acct.Definition.Sandbox.Allowance
		}
		snap.applyLive(live, readAt, allowance, acct.BillingMode == providers.BillingFreeTier)
	}
	return snap, nil
}

// estimateAllowance computes remaining allowance and comparable sandbox-hours
// from the usage recorded here.
func (s *Service) estimateAllowance(ctx context.Context, acct AccountInfo, reqVCPUs float64, reqMemoryMiB int, now time.Time) (AllowanceSnapshot, error) {
	spec := acct.Definition.Sandbox
	vcpus, memMiB := defaultSize(spec, reqVCPUs, reqMemoryMiB)
	memGiB := float64(memMiB) / 1024.0
	costPerHour := hourlyCost(spec, vcpus, memMiB)

	snap := AllowanceSnapshot{
		HourlyCostUSD: round4(costPerHour),
		Source:        SourceEstimate,
	}
	if acct.Definition.Billing.Note != "" {
		note := acct.Definition.Billing.Note
		snap.Note = &note
	}
	if spec == nil || spec.Allowance == nil {
		snap.RemainingRatio = 1
		return snap, nil
	}
	al := spec.Allowance
	periodKey := PeriodKey(al, now)
	usage, err := s.accountUsage(ctx, acct.ID, periodKey)
	if err != nil {
		return AllowanceSnapshot{}, err
	}
	snap.Metric = al.Metric
	snap.Period = al.Period
	snap.Total = al.Amount
	snap.HardStop = al.HardStop
	if al.Period == "monthly" {
		reset := NextMonthReset(now)
		snap.ResetsAt = &reset
	}

	switch al.Metric {
	case "vcpu_hours":
		usedVCPUH := usage.VCPUSeconds / 3600.0
		remVCPUH := math.Max(0, al.Amount-usedVCPUH)
		snap.Used = round4(usedVCPUH)
		snap.Remaining = round4(remVCPUH)
		ratio := 0.0
		if al.Amount > 0 {
			ratio = remVCPUH / al.Amount
		}
		estHours := remVCPUH / math.Max(0.25, vcpus)
		if al.MemoryGiBHours > 0 {
			usedMemH := usage.MemoryGiBSeconds / 3600.0
			remMemH := math.Max(0, al.MemoryGiBHours-usedMemH)
			snap.MemoryTotalGiBH = al.MemoryGiBHours
			snap.MemoryUsedGiBH = round4(usedMemH)
			memRatio := remMemH / al.MemoryGiBHours
			if memRatio < ratio {
				ratio = memRatio
			}
			memHours := remMemH / math.Max(0.25, memGiB)
			if memHours < estHours {
				estHours = memHours
			}
		}
		snap.RemainingRatio = round4(clamp01(ratio))
		snap.EstimatedHours = round4(estHours)
		snap.Exhausted = remVCPUH <= 0.001 || (al.MemoryGiBHours > 0 && al.MemoryGiBHours-usage.MemoryGiBSeconds/3600.0 <= 0.001)
	case "credit_usd":
		usedUSD := usage.EstimatedUSD
		remUSD := math.Max(0, al.Amount-usedUSD)
		snap.Used = round4(usedUSD)
		snap.Remaining = round4(remUSD)
		if al.Amount > 0 {
			snap.RemainingRatio = round4(clamp01(remUSD / al.Amount))
		}
		snap.EstimatedHours = round4(remUSD / fallbackCost(costPerHour))
		snap.Exhausted = remUSD <= 0.001
	}
	return snap, nil
}

func round4(v float64) float64 { return math.Round(v*1e4) / 1e4 }

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
