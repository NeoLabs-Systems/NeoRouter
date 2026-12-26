package sandbox

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// meteredAdapter is a provider that reports usage and billed CPU time.
type meteredAdapter struct {
	*fakeSandboxAdapter
	live    *providers.SandboxLiveUsage
	liveErr error
	reads   int
	cpu     float64
	metered bool
	cpuErr  error
}

func (m *meteredAdapter) SandboxUsage(context.Context) (*providers.SandboxLiveUsage, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reads++
	return m.live, m.liveErr
}

func (m *meteredAdapter) SandboxCPUSeconds(_ context.Context, upstreamID string) (float64, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if slices.Contains(m.deleted, upstreamID) {
		return 0, true, errors.New("gone")
	}
	return m.cpu, m.metered, m.cpuErr
}

func allowanceOf(t *testing.T, h *testHarness, slug string) ProviderStatus {
	t.Helper()
	overview, err := h.svc.OverviewFor(context.Background(), "u1")
	if err != nil {
		t.Fatal(err)
	}
	for _, provider := range overview.Providers {
		if provider.Slug == slug {
			return provider
		}
	}
	t.Fatalf("no provider %s", slug)
	return ProviderStatus{}
}

func usd(amount float64) *float64 { return &amount }

func TestOverviewShowsWhatTheProviderReports(t *testing.T) {
	h := newHarness(t)
	daytona := &meteredAdapter{fakeSandboxAdapter: h.daytona, live: &providers.SandboxLiveUsage{RemainingUSD: usd(50)}}
	h.accounts.adapters["acc-daytona"] = daytona

	got := allowanceOf(t, h, "daytona").Allowance
	if got.Source != SourceProvider || got.Total != 200 || got.Remaining != 50 || got.Used != 150 || got.RemainingRatio != 0.25 || got.CheckedAt == nil || *got.CheckedAt != h.now.UnixMilli() {
		t.Fatalf("reported allowance = %+v", got)
	}
	if other := allowanceOf(t, h, "freestyle").Allowance; other.Source != SourceEstimate || other.CheckedAt != nil || other.Remaining != 200 {
		t.Fatalf("estimated allowance = %+v", other)
	}
	if daytona.reads != 1 {
		t.Fatalf("read %d times within the TTL", daytona.reads)
	}

	// A failed read keeps the last figures for a while, then the estimate.
	daytona.mu.Lock()
	daytona.live, daytona.liveErr = nil, errors.New("down")
	daytona.mu.Unlock()
	h.now = h.now.Add(liveUsageTTL)
	if got := allowanceOf(t, h, "daytona").Allowance; got.Source != SourceProvider || got.Remaining != 50 {
		t.Fatalf("after one failure = %+v", got)
	}
	h.now = h.now.Add(liveUsageMaxAge)
	if got := allowanceOf(t, h, "daytona").Allowance; got.Source != SourceEstimate || got.Remaining != 200 {
		t.Fatalf("after an hour of failures = %+v", got)
	}

	// Credit spent elsewhere takes a free account out of the running.
	daytona.mu.Lock()
	daytona.live, daytona.liveErr = &providers.SandboxLiveUsage{RemainingUSD: usd(0)}, nil
	daytona.mu.Unlock()
	h.now = h.now.Add(liveUsageTTL)
	if got := allowanceOf(t, h, "daytona"); got.Eligible || got.SkipReason == nil || *got.SkipReason != "allowance_exhausted" {
		t.Fatalf("an empty account is still eligible: %+v", got)
	}
}

func TestApplyLive(t *testing.T) {
	credit := &providers.SandboxAllowance{Metric: "credit_usd", Amount: 30, Period: "monthly"}
	hours := &providers.SandboxAllowance{Metric: "vcpu_hours", Amount: 20, Period: "monthly"}
	reset := int64(99)
	for name, test := range map[string]struct {
		live      providers.SandboxLiveUsage
		allowance *providers.SandboxAllowance
		free      bool
		want      AllowanceSnapshot
	}{
		"only the cost": {
			providers.SandboxLiveUsage{UsedUSD: usd(12)}, credit, true,
			AllowanceSnapshot{Source: SourceProvider, Total: 30, Used: 12, Remaining: 18, RemainingRatio: 0.6, EstimatedHours: 180},
		},
		"a cost with no known limit says nothing": {
			providers.SandboxLiveUsage{UsedUSD: usd(12)}, hours, true, AllowanceSnapshot{},
		},
		"its own limit and reset": {
			providers.SandboxLiveUsage{LimitUSD: usd(5), UsedUSD: usd(5), ResetsAt: &reset}, hours, true,
			AllowanceSnapshot{Source: SourceProvider, Total: 5, Used: 5, Exhausted: true, ResetsAt: &reset},
		},
		"more than the plan includes": {
			providers.SandboxLiveUsage{RemainingUSD: usd(80)}, credit, true,
			AllowanceSnapshot{Source: SourceProvider, Remaining: 80, RemainingRatio: 1, EstimatedHours: 800},
		},
		"paid by invoice": {
			providers.SandboxLiveUsage{RemainingUSD: usd(-3)}, nil, false,
			AllowanceSnapshot{Source: SourceProvider},
		},
	} {
		t.Run(name, func(t *testing.T) {
			var got AllowanceSnapshot
			got.applyLive(&test.live, time.UnixMilli(7), test.allowance, test.free)
			if test.want.Source != "" {
				at := int64(7)
				test.want.Metric = "credit_usd"
				if got.CheckedAt == nil || *got.CheckedAt != at {
					t.Fatalf("checkedAt = %v", got.CheckedAt)
				}
				got.CheckedAt = nil
			}
			if got != test.want {
				t.Fatalf("got  %+v\nwant %+v", got, test.want)
			}
		})
	}
}

func TestMeteredCPUTimeIsRecordedInsteadOfTheClock(t *testing.T) {
	h := newHarness(t)
	freestyle := &meteredAdapter{fakeSandboxAdapter: h.freestyle, metered: true, cpu: 36}
	h.accounts.adapters["acc-free"] = freestyle
	ctx := context.Background()
	started, err := h.svc.Start(ctx, enabledKey("k1"), "", StartInput{VCPUs: 2, MemoryMiB: 2048})
	if err != nil {
		t.Fatal(err)
	}
	used := func() float64 {
		usage, err := h.svc.accountUsage(ctx, "acc-free", "2026-12")
		if err != nil {
			t.Fatal(err)
		}
		return usage.VCPUSeconds
	}
	h.now = h.now.Add(time.Minute)
	_ = h.svc.Reap(ctx)
	if got := used(); got != 36 {
		t.Fatalf("recorded %v vCPU-seconds, want 36", got)
	}
	// A reading that fails is made up for by the next one, and the last one
	// is taken before the sandbox is gone.
	freestyle.cpuErr = errors.New("down")
	h.now = h.now.Add(time.Minute)
	_ = h.svc.Reap(ctx)
	if got := used(); got != 36 {
		t.Fatalf("recorded %v vCPU-seconds after a failure, want 36", got)
	}
	freestyle.cpuErr, freestyle.cpu = nil, 90
	h.now = h.now.Add(time.Minute)
	rec, err := h.svc.findForUser(ctx, "u1", started.Sandbox.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.stopRecord(ctx, rec, StatusStopped, "user"); err != nil {
		t.Fatal(err)
	}
	if got := used(); got != 90 {
		t.Fatalf("recorded %v vCPU-seconds in all, want 90", got)
	}
}
