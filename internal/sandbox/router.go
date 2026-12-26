package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
	"github.com/NeoLabs-Systems/neorouter/internal/providers"
	"github.com/NeoLabs-Systems/neorouter/internal/routerkeys"
	"github.com/NeoLabs-Systems/neorouter/internal/usage"
)

// StartInput is POST /v1/sandboxes (and sandbox_start over MCP).
type StartInput struct {
	Provider       string            `json:"provider,omitempty"`
	Image          string            `json:"image,omitempty"`
	VCPUs          float64           `json:"vcpus,omitempty"`
	MemoryMiB      int               `json:"memory_mib,omitempty"`
	IdleTimeoutSec int               `json:"idle_timeout_seconds,omitempty"`
	Env            map[string]string `json:"env,omitempty"`
}

// SandboxView is a sandbox as returned by /v1/sandboxes and management APIs.
type SandboxView struct {
	ID             string  `json:"id"`
	Object         string  `json:"object"`
	Status         string  `json:"status"`
	Provider       string  `json:"provider"`
	ProviderLabel  string  `json:"provider_label,omitempty"`
	KeyName        string  `json:"key_name,omitempty"`
	Image          string  `json:"image,omitempty"`
	VCPUs          float64 `json:"vcpus"`
	MemoryMiB      int     `json:"memory_mib"`
	IdleTimeoutSec int     `json:"idle_timeout_seconds"`
	CreatedAt      int64   `json:"created_at"`
	LastActivityAt int64   `json:"last_activity_at"`
	IdleExpiresAt  int64   `json:"idle_expires_at"`
	StoppedAt      *int64  `json:"stopped_at,omitempty"`
	StopReason     *string `json:"stop_reason,omitempty"`
	IsFree         bool    `json:"is_free"`
	CommandCount   int     `json:"command_count"`
	AutoStopMode   string  `json:"autostop_mode,omitempty"`
	AutoStopReason string  `json:"autostop_reason,omitempty"`
	AccruedVCPUHrs float64 `json:"accrued_vcpu_hours"`
	AccruedCostUSD float64 `json:"accrued_cost_usd"`
	ErrorMessage   *string `json:"error,omitempty"`
}

// StartResult returns the started sandbox plus routing attempt trail.
type StartResult struct {
	Sandbox SandboxView
	Trail   []TrailEntry
}

// TrailEntry records one provider attempt made while starting a sandbox.
type TrailEntry struct {
	Provider string `json:"provider"`
	Outcome  string `json:"outcome"`
	Detail   string `json:"detail,omitempty"`
}

// candidate is one ranked provider account ready to start a sandbox.
type candidate struct {
	account   AccountInfo
	allowance AllowanceSnapshot
	tier      int // 0 = renewing monthly free, 1 = one-time free credit, 2 = paid
	isFree    bool
	active    int
	reason    string
}

func (s *Service) rankCandidates(ctx context.Context, userID string, key *routerkeys.Row, in StartInput, now time.Time) ([]candidate, []candidate, error) {
	if s.accounts == nil {
		return nil, nil, nil
	}
	accounts, err := s.accounts.ListSandboxAccounts(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	activeCounts, err := s.activeCountByAccount(ctx, userID)
	if err != nil {
		return nil, nil, err
	}

	var budgetRemaining *float64
	if key != nil && key.BudgetUSD != nil && s.budget != nil {
		spent, err := s.budget.Spent(key.ID, key.BudgetPeriod, now)
		if err == nil {
			rem := *key.BudgetUSD - spent
			budgetRemaining = &rem
		}
	}

	pinned := strings.TrimSpace(strings.ToLower(in.Provider))
	if pinned == "auto" {
		pinned = ""
	}

	var eligible, skipped []candidate
	for _, acct := range accounts {
		snap, err := s.snapshotAllowance(ctx, acct, in.VCPUs, in.MemoryMiB, now)
		if err != nil {
			return nil, nil, err
		}
		isFree := acct.BillingMode == providers.BillingFreeTier
		isPlan := acct.BillingMode == providers.BillingPlan
		tier := 3 // paid
		if isFree {
			if acct.Definition.Sandbox != nil && acct.Definition.Sandbox.Allowance != nil && acct.Definition.Sandbox.Allowance.Period == "one_time" {
				tier = 1
			} else {
				tier = 0
			}
		} else if isPlan {
			tier = 2
		}
		cand := candidate{
			account:   acct,
			allowance: snap,
			tier:      tier,
			isFree:    isFree,
			active:    activeCounts[acct.ID],
		}

		if pinned != "" && strings.ToLower(acct.DefinitionID) != pinned && strings.ToLower(acct.Slug) != pinned && strings.ToLower(acct.ID) != pinned {
			cand.reason = "not_requested"
			skipped = append(skipped, cand)
			continue
		}
		if !acct.Enabled || acct.Status == "invalid" || acct.Status == "disabled" {
			cand.reason = "account_unavailable"
			skipped = append(skipped, cand)
			continue
		}
		if key != nil {
			tiers := key.TiersForCapability(routerkeys.ServiceSandbox)
			if !tiers.Enabled {
				cand.reason = "key_disallows_sandboxes"
				skipped = append(skipped, cand)
				continue
			}
			if isFree && !tiers.AllowFree {
				cand.reason = "key_disallows_free"
				skipped = append(skipped, cand)
				continue
			}
			if isPlan && !tiers.AllowPlan {
				cand.reason = "key_disallows_plan"
				skipped = append(skipped, cand)
				continue
			}
			if !isFree && !isPlan && !tiers.AllowPaid {
				cand.reason = "key_disallows_paid"
				skipped = append(skipped, cand)
				continue
			}
			if !isFree && !isPlan && budgetRemaining != nil && *budgetRemaining <= 0 {
				cand.reason = "budget_exhausted"
				skipped = append(skipped, cand)
				continue
			}
		}
		if spec := acct.Definition.Sandbox; spec != nil {
			if spec.MaxConcurrent > 0 && cand.active >= spec.MaxConcurrent {
				cand.reason = "provider_concurrency_full"
				skipped = append(skipped, cand)
				continue
			}
			if in.VCPUs > 0 && spec.MaxVCPUs > 0 && in.VCPUs > spec.MaxVCPUs {
				cand.reason = "vcpus_too_large"
				skipped = append(skipped, cand)
				continue
			}
			if in.MemoryMiB > 0 && spec.MaxMemoryMiB > 0 && in.MemoryMiB > spec.MaxMemoryMiB {
				cand.reason = "memory_too_large"
				skipped = append(skipped, cand)
				continue
			}
		}
		if isFree && snap.Exhausted {
			cand.reason = "allowance_exhausted"
			skipped = append(skipped, cand)
			continue
		}
		eligible = append(eligible, cand)
	}

	sort.SliceStable(eligible, func(i, j int) bool {
		a, b := eligible[i], eligible[j]
		if a.tier != b.tier {
			return a.tier < b.tier
		}
		if a.tier < 2 {
			// Within free tiers: prefer more estimated remaining sandbox-hours.
			if a.allowance.EstimatedHours != b.allowance.EstimatedHours {
				return a.allowance.EstimatedHours > b.allowance.EstimatedHours
			}
			return a.active < b.active
		}
		// Within paid tier: prefer lower hourly cost.
		if a.allowance.HourlyCostUSD != b.allowance.HourlyCostUSD {
			return a.allowance.HourlyCostUSD < b.allowance.HourlyCostUSD
		}
		return a.active < b.active
	})

	return eligible, skipped, nil
}

// Start creates a cloud sandbox for key, falling back across eligible providers
// if startup fails.
func (s *Service) Start(ctx context.Context, key *routerkeys.Row, requestID string, in StartInput) (*StartResult, error) {
	if key == nil || !key.AllowSandboxes() {
		return nil, httpserver.New(http.StatusForbidden, "SANDBOX_FORBIDDEN", "This router key is not allowed to use sandboxes.")
	}
	rules := s.RulesFor(ctx, key.UserID)

	// Atomically reserve a global active-sandbox slot for this user.
	if err := s.reserveSlot(ctx, key.UserID, rules.MaxConcurrent); err != nil {
		return nil, err
	}
	defer s.releaseSlot(key.UserID)

	now := s.now()
	eligible, skipped, err := s.rankCandidates(ctx, key.UserID, key, in, now)
	if err != nil {
		return nil, err
	}
	if len(eligible) == 0 {
		if len(skipped) == 0 {
			return nil, httpserver.New(http.StatusServiceUnavailable, "NO_SANDBOX_PROVIDER", "No sandbox provider is connected.")
		}
		return nil, httpserver.New(http.StatusServiceUnavailable, "NO_SANDBOX_AVAILABLE", "No connected sandbox provider can start a sandbox right now.")
	}

	var trail []TrailEntry
	var lastErr error
	for _, cand := range eligible {
		adapter := s.accounts.Adapter(cand.account.ID)
		sandboxer, ok := adapter.(providers.Sandboxer)
		if !ok || adapter == nil {
			trail = append(trail, TrailEntry{Provider: cand.account.Slug, Outcome: "skipped", Detail: "adapter unavailable"})
			continue
		}
		vcpus, memMiB := defaultSize(cand.account.Definition.Sandbox, in.VCPUs, in.MemoryMiB)
		image := strings.TrimSpace(in.Image)
		if image == "" && cand.account.Definition.Sandbox != nil {
			image = cand.account.Definition.Sandbox.DefaultImage
		}

		remRatio := -1.0
		if cand.isFree && cand.allowance.Total > 0 {
			remRatio = cand.allowance.RemainingRatio
		}
		candIdleSec, autoMode, autoReason := s.ComputeIdleTimeout(ctx, key.UserID, key.ID, rules, 0, 0, remRatio)
		if in.IdleTimeoutSec > 0 {
			candIdleSec = clampInt(in.IdleTimeoutSec, MinIdleTimeoutSec, rules.IdleTimeoutSec)
			autoMode = AutoStopFixed
			autoReason = fmt.Sprintf("requested %s", formatShortDuration(candIdleSec))
		}

		instance, createErr := sandboxer.CreateSandbox(ctx, providers.SandboxCreateRequest{
			Image:          image,
			VCPUs:          vcpus,
			MemoryMiB:      memMiB,
			IdleTimeoutSec: candIdleSec,
			Env:            in.Env,
		})
		if createErr != nil {
			lastErr = createErr
			trail = append(trail, TrailEntry{Provider: cand.account.Slug, Outcome: "failed", Detail: createErr.Error()})
			continue
		}

		id, idErr := newSandboxID()
		if idErr != nil {
			_ = sandboxer.DeleteSandbox(context.Background(), instance.UpstreamID)
			return nil, idErr
		}
		metaBytes := []byte("{}")
		if len(instance.Meta) > 0 {
			if encoded, err := json.Marshal(instance.Meta); err == nil {
				metaBytes = encoded
			}
		}
		nowMS := s.now().UnixMilli()
		actualVCPUs := instance.VCPUs
		if actualVCPUs <= 0 {
			actualVCPUs = vcpus
		}
		actualMem := instance.MemoryMiB
		if actualMem <= 0 {
			actualMem = memMiB
		}
		actualImage := instance.Image
		if actualImage == "" {
			actualImage = image
		}
		acctID := cand.account.ID
		keyID := key.ID
		rec := &Record{
			ID:             id,
			UserID:         key.UserID,
			RouterKeyID:    &keyID,
			AccountID:      &acctID,
			DefinitionID:   cand.account.DefinitionID,
			UpstreamID:     instance.UpstreamID,
			Status:         StatusRunning,
			Image:          actualImage,
			VCPUs:          actualVCPUs,
			MemoryMiB:      actualMem,
			IdleTimeoutSec: candIdleSec,
			MaxLifetimeSec: rules.MaxLifetimeSec,
			CreatedAt:      nowMS,
			LastActivityAt: nowMS,
			LastAccruedAt:  nowMS,
			IsFree:         cand.isFree,
			AutoStopMode:   autoMode,
			AutoStopReason: autoReason,
			MetaJSON:       string(metaBytes),
		}
		if err := s.insertRecord(ctx, rec); err != nil {
			_ = sandboxer.DeleteSandbox(context.Background(), instance.UpstreamID)
			return nil, err
		}

		trail = append(trail, TrailEntry{Provider: cand.account.Slug, Outcome: "ok"})
		s.logUsage(key, requestID, cand.account, "sandbox_create", 0, 0, cand.isFree, nowMS, nil)

		return &StartResult{
			Sandbox: s.viewOf(rec, cand.account.Slug, cand.account.Label, key.Name),
			Trail:   trail,
		}, nil
	}

	msg := "Every sandbox provider failed to start a sandbox."
	if lastErr != nil {
		if pe := providers.AsProviderError(lastErr); pe != nil && pe.Message != "" {
			msg = pe.Message
		}
	}
	return nil, httpserver.New(http.StatusBadGateway, "SANDBOX_START_FAILED", msg)
}

func (s *Service) reserveSlot(ctx context.Context, userID string, maxConcurrent int) error {
	s.startMu.Lock()
	defer s.startMu.Unlock()
	active, err := s.activeCountForUser(ctx, userID)
	if err != nil {
		return err
	}
	if active+s.inFlight[userID] >= maxConcurrent {
		return httpserver.New(http.StatusTooManyRequests, "SANDBOX_CONCURRENCY_LIMIT",
			fmt.Sprintf("At most %d sandboxes may run at once. Stop an existing sandbox or raise the limit.", maxConcurrent))
	}
	s.inFlight[userID]++
	return nil
}

func (s *Service) releaseSlot(userID string) {
	s.startMu.Lock()
	defer s.startMu.Unlock()
	if s.inFlight[userID] > 1 {
		s.inFlight[userID]--
	} else {
		delete(s.inFlight, userID)
	}
}

// stickyAdapter resolves the provider adapter bound to an existing sandbox.
// Running sandboxes never fall back to another provider.
func (s *Service) stickyAdapter(rec *Record) (providers.Sandboxer, error) {
	if rec.Status != StatusRunning && rec.Status != StatusStarting {
		return nil, httpserver.New(http.StatusConflict, "SANDBOX_NOT_RUNNING", fmt.Sprintf("This sandbox is %s.", rec.Status))
	}
	if rec.AccountID == nil || *rec.AccountID == "" || s.accounts == nil {
		return nil, httpserver.New(http.StatusGone, "SANDBOX_PROVIDER_GONE", "The provider account running this sandbox was removed.")
	}
	adapter := s.accounts.Adapter(*rec.AccountID)
	sandboxer, ok := adapter.(providers.Sandboxer)
	if !ok || adapter == nil {
		return nil, httpserver.New(http.StatusGone, "SANDBOX_PROVIDER_GONE", "The provider account running this sandbox was removed.")
	}
	return sandboxer, nil
}

// ListForKey returns sandboxes created by key.
func (s *Service) ListForKey(ctx context.Context, key *routerkeys.Row, includeStopped bool) ([]SandboxView, error) {
	if key == nil || !key.AllowSandboxes() {
		return nil, httpserver.New(http.StatusForbidden, "SANDBOX_FORBIDDEN", "This router key is not allowed to use sandboxes.")
	}
	recs, err := s.listForKey(ctx, key.UserID, key.ID, includeStopped)
	if err != nil {
		return nil, err
	}
	labels := s.accountLabels(ctx, key.UserID)
	out := make([]SandboxView, 0, len(recs))
	for i := range recs {
		info := labels[derefStr(recs[i].AccountID)]
		out = append(out, s.viewOf(&recs[i], info.slug, info.label, key.Name))
	}
	return out, nil
}

// GetForKey returns one sandbox owned by key.
func (s *Service) GetForKey(ctx context.Context, key *routerkeys.Row, id string) (*SandboxView, error) {
	if key == nil || !key.AllowSandboxes() {
		return nil, httpserver.New(http.StatusForbidden, "SANDBOX_FORBIDDEN", "This router key is not allowed to use sandboxes.")
	}
	rec, err := s.findForKey(ctx, key.UserID, key.ID, id)
	if err != nil {
		return nil, err
	}
	labels := s.accountLabels(ctx, key.UserID)
	info := labels[derefStr(rec.AccountID)]
	v := s.viewOf(rec, info.slug, info.label, key.Name)
	return &v, nil
}

// Exec runs a command inside a running sandbox owned by key.
func (s *Service) Exec(ctx context.Context, key *routerkeys.Row, id string, req providers.SandboxExecRequest) (*providers.SandboxExecResult, error) {
	if key == nil || !key.AllowSandboxes() {
		return nil, httpserver.New(http.StatusForbidden, "SANDBOX_FORBIDDEN", "This router key is not allowed to use sandboxes.")
	}
	if strings.TrimSpace(req.Command) == "" {
		return nil, httpserver.New(http.StatusBadRequest, "VALIDATION_ERROR", "command: Required")
	}
	if req.Timeout <= 0 {
		req.Timeout = DefaultExecTimeout
	}
	if req.Timeout > MaxExecTimeout {
		req.Timeout = MaxExecTimeout
	}
	rec, err := s.findForKey(ctx, key.UserID, key.ID, id)
	if err != nil {
		return nil, err
	}
	sandboxer, err := s.stickyAdapter(rec)
	if err != nil {
		return nil, err
	}
	nowBefore := s.now().UnixMilli()
	s.observeActivityGap(ctx, rec, nowBefore)
	_ = s.touchActivity(ctx, rec.ID, nowBefore)
	execCtx, cancel := context.WithTimeout(ctx, req.Timeout+5*time.Second)
	defer cancel()
	res, err := sandboxer.Exec(execCtx, rec.UpstreamID, req)
	nowAfter := s.now().UnixMilli()
	durMS := nowAfter - nowBefore
	if res != nil && res.DurationMS > 0 {
		durMS = res.DurationMS
	}
	s.recordSandboxActivity(ctx, rec, nowAfter, durMS)
	if err != nil {
		return nil, translateProviderError(err)
	}
	return res, nil
}

// ReadFile reads one file from a running sandbox owned by key.
func (s *Service) ReadFile(ctx context.Context, key *routerkeys.Row, id, path string) ([]byte, error) {
	if key == nil || !key.AllowSandboxes() {
		return nil, httpserver.New(http.StatusForbidden, "SANDBOX_FORBIDDEN", "This router key is not allowed to use sandboxes.")
	}
	clean, err := cleanSandboxPath(path)
	if err != nil {
		return nil, err
	}
	rec, err := s.findForKey(ctx, key.UserID, key.ID, id)
	if err != nil {
		return nil, err
	}
	sandboxer, err := s.stickyAdapter(rec)
	if err != nil {
		return nil, err
	}
	nowMS := s.now().UnixMilli()
	s.observeActivityGap(ctx, rec, nowMS)
	s.recordSandboxActivity(ctx, rec, nowMS, 0)
	data, err := sandboxer.ReadFile(ctx, rec.UpstreamID, clean)
	if err != nil {
		return nil, translateProviderError(err)
	}
	if len(data) > MaxFileBytes {
		return nil, httpserver.New(http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "The file exceeds the 10 MB transfer limit.")
	}
	return data, nil
}

// WriteFile writes one file inside a running sandbox owned by key.
func (s *Service) WriteFile(ctx context.Context, key *routerkeys.Row, id, path string, data []byte) error {
	if key == nil || !key.AllowSandboxes() {
		return httpserver.New(http.StatusForbidden, "SANDBOX_FORBIDDEN", "This router key is not allowed to use sandboxes.")
	}
	if len(data) > MaxFileBytes {
		return httpserver.New(http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "The file exceeds the 10 MB transfer limit.")
	}
	clean, err := cleanSandboxPath(path)
	if err != nil {
		return err
	}
	rec, err := s.findForKey(ctx, key.UserID, key.ID, id)
	if err != nil {
		return err
	}
	sandboxer, err := s.stickyAdapter(rec)
	if err != nil {
		return err
	}
	nowMS := s.now().UnixMilli()
	s.observeActivityGap(ctx, rec, nowMS)
	s.recordSandboxActivity(ctx, rec, nowMS, 0)
	if err := sandboxer.WriteFile(ctx, rec.UpstreamID, clean, data); err != nil {
		return translateProviderError(err)
	}
	return nil
}

func (s *Service) recordSandboxActivity(ctx context.Context, rec *Record, atMS, execDurationMS int64) {
	if rec == nil {
		return
	}
	idleSec := rec.IdleTimeoutSec
	mode := rec.AutoStopMode
	reason := rec.AutoStopReason
	if mode != AutoStopFixed {
		rules := s.RulesFor(ctx, rec.UserID)
		remRatio := s.accountRemainingRatio(ctx, rec)
		idleSec, mode, reason = s.ComputeIdleTimeout(ctx, rec.UserID, derefStr(rec.RouterKeyID), rules, rec.CommandCount+1, execDurationMS, remRatio)
	}
	_ = s.touchActivityAdaptive(ctx, rec, atMS, execDurationMS, idleSec, mode, reason)
}

func (s *Service) accountRemainingRatio(ctx context.Context, rec *Record) float64 {
	if !rec.IsFree || rec.AccountID == nil || *rec.AccountID == "" || s.accounts == nil {
		return -1
	}
	accounts, err := s.accounts.ListSandboxAccounts(ctx, rec.UserID)
	if err != nil {
		return -1
	}
	for _, acct := range accounts {
		if acct.ID == *rec.AccountID {
			snap, err := s.snapshotAllowance(ctx, acct, rec.VCPUs, rec.MemoryMiB, s.now())
			if err == nil && snap.Total > 0 {
				return snap.RemainingRatio
			}
			return -1
		}
	}
	return -1
}

// StopForKey stops and deletes a sandbox started by key.
func (s *Service) StopForKey(ctx context.Context, key *routerkeys.Row, id string) (*SandboxView, error) {
	if key == nil || !key.AllowSandboxes() {
		return nil, httpserver.New(http.StatusForbidden, "SANDBOX_FORBIDDEN", "This router key is not allowed to use sandboxes.")
	}
	rec, err := s.findForKey(ctx, key.UserID, key.ID, id)
	if err != nil {
		return nil, err
	}
	return s.stopRecord(ctx, rec, StatusStopped, "user")
}

// StopForUser force-stops any sandbox in userID's space (management UI button).
func (s *Service) StopForUser(ctx context.Context, userID, id string) (*SandboxView, error) {
	rec, err := s.findForUser(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	return s.stopRecord(ctx, rec, StatusStopped, "owner")
}

func (s *Service) stopRecord(ctx context.Context, rec *Record, finalStatus, reason string) (*SandboxView, error) {
	if rec.Status == StatusStopped || rec.Status == StatusExpired || rec.Status == StatusFailed {
		labels := s.accountLabels(ctx, rec.UserID)
		info := labels[derefStr(rec.AccountID)]
		v := s.viewOf(rec, info.slug, info.label, s.resolveKeyName(ctx, rec.RouterKeyID))
		return &v, nil
	}

	// Its billed CPU time can only be read while the sandbox exists.
	s.accrueRecord(ctx, rec, s.now())
	var stopErrMsg *string
	if rec.AccountID != nil && *rec.AccountID != "" && s.accounts != nil {
		if adapter := s.accounts.Adapter(*rec.AccountID); adapter != nil {
			if sandboxer, ok := adapter.(providers.Sandboxer); ok {
				delCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
				err := sandboxer.DeleteSandbox(delCtx, rec.UpstreamID)
				cancel()
				if err != nil {
					s.log.Warn("sandbox: upstream delete failed during stop", "sandboxId", rec.ID, "error", err)
					msg := err.Error()
					stopErrMsg = &msg
				}
			}
		}
	}

	now := s.now()
	nowMS := now.UnixMilli()
	if err := s.markStopped(ctx, rec.ID, finalStatus, reason, stopErrMsg, nowMS); err != nil {
		return nil, err
	}
	rec.Status = finalStatus
	rec.StoppedAt = &nowMS
	rec.StopReason = &reason
	rec.ErrorMessage = stopErrMsg
	s.observeSessionEnd(ctx, rec, reason, now)

	// Record paid spend in the router key's budget ledger if applicable.
	if !rec.IsFree && rec.AccruedCostUSD > 0 && rec.RouterKeyID != nil && s.budget != nil {
		if err := s.budget.Record(*rec.RouterKeyID, rec.ID, rec.AccruedCostUSD, now); err != nil {
			s.log.Warn("sandbox: failed to record budget spend", "sandboxId", rec.ID, "error", err)
		}
	}

	labels := s.accountLabels(ctx, rec.UserID)
	info := labels[derefStr(rec.AccountID)]
	v := s.viewOf(rec, info.slug, info.label, s.resolveKeyName(ctx, rec.RouterKeyID))
	return &v, nil
}

type accountLabel struct {
	slug  string
	label string
}

func (s *Service) accountLabels(ctx context.Context, userID string) map[string]accountLabel {
	out := map[string]accountLabel{}
	if s.accounts == nil {
		return out
	}
	list, err := s.accounts.ListSandboxAccounts(ctx, userID)
	if err != nil {
		return out
	}
	for _, a := range list {
		out[a.ID] = accountLabel{slug: a.Slug, label: a.Label}
	}
	return out
}

func (s *Service) resolveKeyName(ctx context.Context, keyID *string) string {
	if keyID == nil || *keyID == "" || s.keyName == nil {
		return ""
	}
	return s.keyName(ctx, *keyID)
}

func (s *Service) viewOf(rec *Record, providerSlug, providerLabel, keyName string) SandboxView {
	if providerSlug == "" {
		providerSlug = rec.DefinitionID
	}
	if providerLabel == "" {
		providerLabel = providerSlug
	}
	return SandboxView{
		ID:             rec.ID,
		Object:         "sandbox",
		Status:         rec.Status,
		Provider:       providerSlug,
		ProviderLabel:  providerLabel,
		KeyName:        keyName,
		Image:          rec.Image,
		VCPUs:          rec.VCPUs,
		MemoryMiB:      rec.MemoryMiB,
		IdleTimeoutSec: rec.IdleTimeoutSec,
		CreatedAt:      rec.CreatedAt,
		LastActivityAt: rec.LastActivityAt,
		IdleExpiresAt:  rec.LastActivityAt + int64(rec.IdleTimeoutSec)*1000,
		StoppedAt:      rec.StoppedAt,
		StopReason:     rec.StopReason,
		IsFree:         rec.IsFree,
		CommandCount:   rec.CommandCount,
		AutoStopMode:   rec.AutoStopMode,
		AutoStopReason: rec.AutoStopReason,
		AccruedVCPUHrs: round4(rec.AccruedVCPUSec / 3600.0),
		AccruedCostUSD: round4(rec.AccruedCostUSD),
		ErrorMessage:   rec.ErrorMessage,
	}
}

func (s *Service) logUsage(key *routerkeys.Row, requestID string, acct AccountInfo, format string, units, costUSD float64, isFree bool, nowMS int64, errCode *string) {
	if s.usage == nil || key == nil {
		return
	}
	status := "success"
	httpStatus := int64(http.StatusOK)
	if errCode != nil {
		status = "error"
		httpStatus = int64(http.StatusBadGateway)
	}
	acctID := acct.ID
	modelLabel := acct.Slug + "/sandbox"
	keyID := key.ID
	_ = s.usage.Log(usage.Entry{
		ID:             requestID,
		UserID:         key.UserID,
		RouterKeyID:    &keyID,
		CreatedAt:      nowMS,
		APIFormat:      format,
		Capability:     "sandbox",
		RequestedModel: "auto",
		ModelLabel:     &modelLabel,
		AccountID:      &acctID,
		Status:         status,
		HTTPStatus:     &httpStatus,
		ErrorCode:      errCode,
		CostUSD:        costUSD,
		IsFree:         isFree,
		Units:          units,
		Attempts:       1,
	})
}

func cleanSandboxPath(raw string) (string, error) {
	if strings.ContainsRune(raw, 0) {
		return "", httpserver.New(http.StatusBadRequest, "INVALID_PATH", "File path contains an invalid character.")
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", httpserver.New(http.StatusBadRequest, "INVALID_PATH", "File path is required.")
	}
	return trimmed, nil
}

func translateProviderError(err error) error {
	var he *httpserver.HttpError
	if errors.As(err, &he) {
		return he
	}
	if pe := providers.AsProviderError(err); pe != nil {
		switch pe.Kind {
		case providers.KindAuth:
			return httpserver.New(http.StatusBadGateway, "SANDBOX_AUTH_FAILED", pe.Message)
		case providers.KindRateLimit, providers.KindPayment:
			return httpserver.New(http.StatusTooManyRequests, "SANDBOX_RATE_LIMITED", pe.Message)
		case providers.KindBadRequest:
			return httpserver.New(http.StatusBadRequest, "SANDBOX_BAD_REQUEST", pe.Message)
		case providers.KindNotFound:
			return httpserver.New(http.StatusNotFound, "SANDBOX_RESOURCE_NOT_FOUND", pe.Message)
		case providers.KindTimeout:
			return httpserver.New(http.StatusGatewayTimeout, "SANDBOX_TIMEOUT", pe.Message)
		default:
			return httpserver.New(http.StatusBadGateway, "SANDBOX_UPSTREAM_ERROR", pe.Message)
		}
	}
	return httpserver.New(http.StatusBadGateway, "SANDBOX_UPSTREAM_ERROR", err.Error())
}

func derefStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
