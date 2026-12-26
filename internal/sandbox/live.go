package sandbox

import (
	"context"
	"math"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// Where the figures of an AllowanceSnapshot come from.
const (
	// SourceProvider marks figures the provider itself reported.
	SourceProvider = "provider"
	// SourceEstimate marks figures NeoRouter worked out from the sandboxes it
	// started. Usage from outside NeoRouter is missing from them.
	SourceEstimate = "estimate"
)

const (
	// liveUsageTTL is how old a provider's figures may get before they are
	// read again, and liveUsageMaxAge how long they stand in when that fails.
	liveUsageTTL     = 2 * time.Minute
	liveUsageMaxAge  = time.Hour
	liveUsageTimeout = 20 * time.Second
	// liveUsageWait is how long the overview waits for fresh figures.
	liveUsageWait = 3 * time.Second
)

// liveUsage caches what each account's provider reports as left.
type liveUsage struct {
	mu      sync.Mutex
	entries map[string]*liveEntry
}

type liveEntry struct {
	usage   *providers.SandboxLiveUsage // the last figures read, nil when none
	readAt  time.Time                   // when usage was read
	triedAt time.Time                   // when the last read began
	reading chan struct{}               // closed when the running read ends, else nil
}

// refreshLive starts reading an account's figures unless they are fresh. The
// returned channel closes when the read ends; it is nil when there is none.
func (s *Service) refreshLive(accountID string) <-chan struct{} {
	now := s.now()
	s.live.mu.Lock()
	defer s.live.mu.Unlock()
	entry := s.live.entries[accountID]
	if entry == nil {
		entry = &liveEntry{}
		s.live.entries[accountID] = entry
	}
	if entry.reading != nil {
		return entry.reading
	}
	if !entry.triedAt.IsZero() && now.Sub(entry.triedAt) < liveUsageTTL {
		return nil
	}
	done := make(chan struct{})
	entry.reading = done
	go func() {
		usage, err := s.readLive(accountID)
		s.live.mu.Lock()
		defer s.live.mu.Unlock()
		entry.triedAt = now
		if err == nil {
			entry.usage, entry.readAt = usage, now
		} else {
			s.log.Debug("sandbox: provider did not report its usage", "accountId", accountID, "error", err)
		}
		entry.reading = nil
		close(done)
	}()
	return done
}

func (s *Service) readLive(accountID string) (*providers.SandboxLiveUsage, error) {
	meter, ok := s.accounts.Adapter(accountID).(providers.SandboxMeter)
	if !ok {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), liveUsageTimeout)
	defer cancel()
	return meter.SandboxUsage(ctx)
}

// awaitLive brings the figures of all accounts up to date, for as long as a
// person can be kept waiting.
func (s *Service) awaitLive(ctx context.Context, accounts []AccountInfo) {
	ctx, cancel := context.WithTimeout(ctx, liveUsageWait)
	defer cancel()
	var reads []<-chan struct{}
	for _, account := range accounts {
		if account.Enabled {
			if done := s.refreshLive(account.ID); done != nil {
				reads = append(reads, done)
			}
		}
	}
	for _, done := range reads {
		select {
		case <-done:
		case <-ctx.Done():
			return
		}
	}
}

// liveFor is the last known report of an account's provider. It never waits:
// an old one is refreshed behind the caller's back.
func (s *Service) liveFor(accountID string) (*providers.SandboxLiveUsage, time.Time) {
	s.refreshLive(accountID)
	s.live.mu.Lock()
	defer s.live.mu.Unlock()
	entry := s.live.entries[accountID]
	if entry.usage == nil || s.now().Sub(entry.readAt) > liveUsageMaxAge {
		return nil, time.Time{}
	}
	return entry.usage, entry.readAt
}

// applyLive replaces the estimate in snap with what the provider reported.
func (snap *AllowanceSnapshot) applyLive(live *providers.SandboxLiveUsage, readAt time.Time, allowance *providers.SandboxAllowance, free bool) {
	// The size of a credit comes from the provider, or else from the plan as
	// long as the two do not contradict each other.
	total := 0.0
	if live.LimitUSD != nil {
		total = *live.LimitUSD
	} else if allowance != nil && allowance.Metric == "credit_usd" {
		total = allowance.Amount
	}
	var remaining float64
	switch {
	case live.RemainingUSD != nil:
		remaining = math.Max(0, *live.RemainingUSD)
		if live.LimitUSD == nil && remaining > total {
			total = 0
		}
	case live.UsedUSD != nil && total > 0:
		remaining = math.Max(0, total-*live.UsedUSD)
	default:
		return
	}
	used := math.Max(0, total-remaining)
	if live.UsedUSD != nil {
		used = *live.UsedUSD
	}

	checked := readAt.UnixMilli()
	snap.Source, snap.CheckedAt = SourceProvider, &checked
	snap.Metric = "credit_usd"
	snap.Total, snap.Used, snap.Remaining = round4(total), round4(used), round4(remaining)
	snap.MemoryTotalGiBH, snap.MemoryUsedGiBH = 0, 0
	snap.RemainingRatio = 1
	if total > 0 {
		snap.RemainingRatio = round4(clamp01(remaining / total))
	} else if remaining <= 0 {
		snap.RemainingRatio = 0
	}
	snap.EstimatedHours = round4(remaining / fallbackCost(snap.HourlyCostUSD))
	// An account that pays by invoice runs on with nothing left.
	snap.Exhausted = free && remaining <= 0.001
	if live.ResetsAt != nil {
		snap.ResetsAt = live.ResetsAt
	}
}

// fallbackCost is an hourly cost to divide by, for a provider without prices.
func fallbackCost(hourlyUSD float64) float64 {
	if hourlyUSD > 0 {
		return hourlyUSD
	}
	return 0.10
}
