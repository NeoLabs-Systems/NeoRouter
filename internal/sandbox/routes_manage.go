package sandbox

import (
	"context"
	"net/http"

	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

// ManageRoutes registers the dashboard API under /api/v1/sandboxes.
func (s *Service) ManageRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/sandboxes/overview", s.guardManage("sandboxes.view", s.handleOverview))
	mux.Handle("DELETE /api/v1/sandboxes/{id}", s.guardManage("sandboxes.manage", s.handleForceStop))
	mux.Handle("PATCH /api/v1/sandboxes/settings", s.guardManage("sandboxes.manage", s.handleUpdateSettings))
}

func (s *Service) guardManage(permission string, handler http.HandlerFunc) http.Handler {
	if s.require == nil {
		return handler
	}
	return s.require(permission)(handler)
}

func (s *Service) resolveSpace(r *http.Request) (Space, error) {
	if s.space == nil {
		return Space{}, httpserver.New(http.StatusUnauthorized, "AUTHENTICATION_REQUIRED", "A valid session is required.")
	}
	space, ok := s.space(r)
	if !ok {
		return Space{}, httpserver.New(http.StatusUnauthorized, "AUTHENTICATION_REQUIRED", "A valid session is required.")
	}
	return space, nil
}

// ProviderStatus is one connected sandbox provider as the overview screen renders it.
type ProviderStatus struct {
	AccountID     string            `json:"accountId"`
	DefinitionID  string            `json:"definitionId"`
	Slug          string            `json:"slug"`
	Label         string            `json:"label"`
	ProviderLabel string            `json:"providerLabel"`
	BillingMode   string            `json:"billingMode"`
	IsFree        bool              `json:"isFree"`
	Enabled       bool              `json:"enabled"`
	Status        string            `json:"status"`
	ActiveCount   int               `json:"activeCount"`
	MaxConcurrent int               `json:"maxConcurrent"`
	Allowance     AllowanceSnapshot `json:"allowance"`
	Eligible      bool              `json:"eligible"`
	SkipReason    *string           `json:"skipReason,omitempty"`
}

// NextProvider names which provider will run the next sandbox.
type NextProvider struct {
	AccountID     string `json:"accountId"`
	Slug          string `json:"slug"`
	Label         string `json:"label"`
	ProviderLabel string `json:"providerLabel"`
	IsFree        bool   `json:"isFree"`
	Period        string `json:"period"`
	Reason        string `json:"reason"`
}

// Overview is GET /api/v1/sandboxes/overview.
type Overview struct {
	Next      *NextProvider    `json:"next"`
	Providers []ProviderStatus `json:"providers"`
	Running   []SandboxView    `json:"running"`
	Rules     Rules            `json:"rules"`
	Learning  LearningSummary  `json:"learning"`
}

// OverviewFor builds the management overview for userID.
func (s *Service) OverviewFor(ctx context.Context, userID string) (Overview, error) {
	now := s.now()
	rules := s.RulesFor(ctx, userID)
	if s.accounts != nil {
		accounts, err := s.accounts.ListSandboxAccounts(ctx, userID)
		if err != nil {
			return Overview{}, err
		}
		s.awaitLive(ctx, accounts)
	}
	eligible, skipped, err := s.rankCandidates(ctx, userID, nil, StartInput{}, now)
	if err != nil {
		return Overview{}, err
	}
	providersList := make([]ProviderStatus, 0, len(eligible)+len(skipped))
	var next *NextProvider
	for i, c := range eligible {
		maxC := 0
		if c.account.Definition.Sandbox != nil {
			maxC = c.account.Definition.Sandbox.MaxConcurrent
		}
		pLabel := c.account.Definition.Label
		if pLabel == "" {
			pLabel = c.account.DefinitionID
		}
		providersList = append(providersList, ProviderStatus{
			AccountID:     c.account.ID,
			DefinitionID:  c.account.DefinitionID,
			Slug:          c.account.Slug,
			Label:         c.account.Label,
			ProviderLabel: pLabel,
			BillingMode:   string(c.account.BillingMode),
			IsFree:        c.isFree,
			Enabled:       c.account.Enabled,
			Status:        c.account.Status,
			ActiveCount:   c.active,
			MaxConcurrent: maxC,
			Allowance:     c.allowance,
			Eligible:      true,
		})
		if i == 0 {
			reason := "highest remaining free allowance"
			if c.tier == 0 {
				reason = "renewing monthly free allowance"
			} else if c.tier == 1 {
				reason = "one-time free credit"
			} else {
				reason = "lowest estimated hourly rate"
			}
			next = &NextProvider{
				AccountID:     c.account.ID,
				Slug:          c.account.Slug,
				Label:         c.account.Label,
				ProviderLabel: pLabel,
				IsFree:        c.isFree,
				Period:        c.allowance.Period,
				Reason:        reason,
			}
		}
	}
	for _, c := range skipped {
		maxC := 0
		if c.account.Definition.Sandbox != nil {
			maxC = c.account.Definition.Sandbox.MaxConcurrent
		}
		pLabel := c.account.Definition.Label
		if pLabel == "" {
			pLabel = c.account.DefinitionID
		}
		reason := c.reason
		providersList = append(providersList, ProviderStatus{
			AccountID:     c.account.ID,
			DefinitionID:  c.account.DefinitionID,
			Slug:          c.account.Slug,
			Label:         c.account.Label,
			ProviderLabel: pLabel,
			BillingMode:   string(c.account.BillingMode),
			IsFree:        c.isFree,
			Enabled:       c.account.Enabled,
			Status:        c.account.Status,
			ActiveCount:   c.active,
			MaxConcurrent: maxC,
			Allowance:     c.allowance,
			Eligible:      false,
			SkipReason:    &reason,
		})
	}

	active, err := s.listActiveForUser(ctx, userID)
	if err != nil {
		return Overview{}, err
	}
	labels := s.accountLabels(ctx, userID)
	running := make([]SandboxView, 0, len(active))
	for i := range active {
		info := labels[derefStr(active[i].AccountID)]
		running = append(running, s.viewOf(&active[i], info.slug, info.label, s.resolveKeyName(ctx, active[i].RouterKeyID)))
	}

	return Overview{
		Next:      next,
		Providers: providersList,
		Running:   running,
		Rules:     rules,
		Learning:  s.LearningOverview(ctx, userID, rules),
	}, nil
}

func (s *Service) handleOverview(w http.ResponseWriter, r *http.Request) {
	space, err := s.resolveSpace(r)
	if err != nil {
		httpserver.WriteError(w, r, s.log, err)
		return
	}
	overview, err := s.OverviewFor(r.Context(), space.OwnerID)
	if err != nil {
		httpserver.WriteError(w, r, s.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, overview)
}

func (s *Service) handleForceStop(w http.ResponseWriter, r *http.Request) {
	space, err := s.resolveSpace(r)
	if err != nil {
		httpserver.WriteError(w, r, s.log, err)
		return
	}
	view, err := s.StopForUser(r.Context(), space.OwnerID, r.PathValue("id"))
	if err != nil {
		httpserver.WriteError(w, r, s.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"sandbox": view})
}

func (s *Service) handleUpdateSettings(w http.ResponseWriter, r *http.Request) {
	space, err := s.resolveSpace(r)
	if err != nil {
		httpserver.WriteError(w, r, s.log, err)
		return
	}
	var patch RulesPatch
	if err := httpserver.ReadJSONManagement(w, r, &patch, httpserver.DefaultJSONBodyLimit); err != nil {
		return
	}
	rules, err := s.UpdateRules(r.Context(), space.OwnerID, patch)
	if err != nil {
		httpserver.WriteError(w, r, s.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"rules":    rules,
		"learning": s.LearningOverview(r.Context(), space.OwnerID, rules),
	})
}
