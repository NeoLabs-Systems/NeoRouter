package app

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neorouter/internal/budget"
	"github.com/NeoLabs-Systems/neorouter/internal/providers"
	"github.com/NeoLabs-Systems/neorouter/internal/sandbox"
	"github.com/NeoLabs-Systems/neorouter/internal/settings"
	"github.com/NeoLabs-Systems/neorouter/internal/usage"
)

// sandboxAccounts adapts providers.Service + providers.Registry to sandbox.Accounts.
type sandboxAccounts struct {
	accounts *providers.Service
	registry *providers.Registry
}

func (a sandboxAccounts) ListSandboxAccounts(ctx context.Context, userID string) ([]sandbox.AccountInfo, error) {
	list, err := a.accounts.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	var out []sandbox.AccountInfo
	for _, acct := range list {
		def, ok := a.registry.Get(acct.DefinitionID)
		if !ok || def.Category != providers.CategorySandbox {
			continue
		}
		out = append(out, sandbox.AccountInfo{
			ID:           acct.ID,
			UserID:       userID,
			DefinitionID: acct.DefinitionID,
			Slug:         acct.Slug,
			Label:        acct.Label,
			BillingMode:  acct.BillingMode,
			Enabled:      acct.Enabled,
			Status:       acct.Status,
			Definition:   def,
		})
	}
	return out, nil
}

func (a sandboxAccounts) Adapter(accountID string) providers.Adapter {
	runtime, err := a.accounts.Runtime(context.Background(), accountID)
	if err != nil || runtime == nil {
		return nil
	}
	adapter, err := a.accounts.AdapterFor(context.Background(), runtime)
	if err != nil {
		return nil
	}
	return adapter
}

// sandboxSettings adapts settings.Service to sandbox.Settings.
type sandboxSettings struct {
	svc *settings.Service
}

func (s sandboxSettings) GetUser(ctx context.Context, userID, key string) (json.RawMessage, bool, error) {
	return s.svc.GetUserSetting(ctx, userID, key)
}

func (s sandboxSettings) SetUser(ctx context.Context, userID, key string, value any) error {
	return s.svc.SetUserSetting(ctx, userID, key, value)
}

// sandboxBudget adapts budget.Service to sandbox.Budget.
type sandboxBudget struct {
	svc *budget.Service
}

func (b sandboxBudget) Spent(routerKeyID, budgetPeriod string, now time.Time) (float64, error) {
	return b.svc.Spent(budget.Key{ID: routerKeyID, BudgetPeriod: budgetPeriod}, now)
}

func (b sandboxBudget) Record(routerKeyID, requestID string, amountUSD float64, _ time.Time) error {
	return b.svc.Record(budget.Key{ID: routerKeyID}, amountUSD, requestID)
}

// sandboxUsage adapts usage.Service to sandbox.Usage.
type sandboxUsage struct {
	svc *usage.Service
}

func (u sandboxUsage) Log(entry usage.Entry) error {
	return u.svc.Record(entry)
}

func sandboxKeyName(db *dbx.DB) func(ctx context.Context, keyID string) string {
	return func(ctx context.Context, keyID string) string {
		var name string
		if err := db.R.QueryRowContext(ctx, `SELECT name FROM router_keys WHERE id = ?`, keyID).Scan(&name); err != nil {
			return ""
		}
		return name
	}
}

func sandboxSpace(r *http.Request) (sandbox.Space, bool) {
	space, ok := providersSpace(r)
	if !ok {
		return sandbox.Space{}, false
	}
	return sandbox.Space{OwnerID: space.OwnerID, ActorID: space.ActorID, IsOwner: space.IsOwner, Role: space.Role}, true
}
