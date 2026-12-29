package app

// The providers domain's seams: the provider definition registry's adapter
// factory (chat dialects + media dialects in one), the model listing the catalog
// syncs from, the account limits/quota/router-key records the other domains
// write through, and the SOCKS pool the provider HTTP layer sends public calls
// through.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/catalog"
	"github.com/NeoLabs-Systems/neorouter/internal/providers"
	"github.com/NeoLabs-Systems/neorouter/internal/providers/adapters"
	"github.com/NeoLabs-Systems/neorouter/internal/proxies"
	"github.com/NeoLabs-Systems/neorouter/internal/quota"
)

// persistSecret stores a rotated OAuth secret on a connection: providers renew
// the refresh token on every refresh, so a refresh that is not stored leaves
// the saved connection with a dead one.
func (d *deps) persistSecret(accountID, secret string) error {
	if d.Accounts == nil || d.sealer == nil {
		return nil
	}
	sealed, err := d.sealer.Seal(secret)
	if err != nil {
		return err
	}
	if _, err := d.db.W.Exec(`UPDATE provider_accounts SET secret_encrypted = ? WHERE id = ?`, sealed, accountID); err != nil {
		return fmt.Errorf("app: store refreshed secret: %w", err)
	}
	return nil
}

// mergedFactory builds one providers.AdapterFactory out of the chat dialects
// and the media dialects, trying both before failing.
type mergedFactory struct {
	factory *adapters.Factory
}

func (m mergedFactory) build(def providers.Definition, deps providers.AdapterDeps) (providers.Adapter, error) {
	adapter, err := m.factory.NewAdapter(def, deps)
	if err == nil {
		return adapter, nil
	}
	if !errors.Is(err, adapters.ErrNotChatAdapter) {
		return nil, err
	}
	media, ok, mediaErr := adapters.NewMediaAdapter(def, deps)
	if mediaErr != nil {
		return nil, mediaErr
	}
	if !ok {
		return nil, fmt.Errorf("providers: no adapter for definition %q", def.ID)
	}
	return media, nil
}

// definitionsOf is the provider registry as the catalog reads it
// (registry.get, reduced to what the catalog needs).
type definitionsOf struct {
	registry *providers.Registry
}

func (d definitionsOf) Definition(id string) (catalog.Definition, bool) {
	def, ok := d.registry.Get(id)
	if !ok {
		return catalog.Definition{}, false
	}
	trust := def.Billing.TrustListingFree
	return catalog.Definition{
		ID:       def.ID,
		Label:    def.Label,
		Category: string(def.Category),
		BaseURL:  def.BaseURL,
		Quirks:   catalog.Quirks{NoTools: def.Quirks.NoTools != nil && *def.Quirks.NoTools},
		Billing: catalog.Billing{
			FreeTierAll:      def.Billing.FreeTierAll,
			FreeTierModels:   def.Billing.FreeTierModels,
			AlwaysFree:       def.Billing.AlwaysFree,
			Verify:           def.Billing.Verify != nil,
			LocalOnly:        def.Billing.LocalOnly,
			KeylessOnly:      def.Billing.KeylessOnly,
			TrustListingFree: &trust,
		},
		ModelFacts: modelFactsOf(def.Models.Facts),
	}, true
}

// modelFactsOf adapts the documented per-model limits of a definition to the
// catalog's view, nil when the definition documents none.
func modelFactsOf(facts map[string]providers.ModelFacts) map[string]catalog.ModelFacts {
	if len(facts) == 0 {
		return nil
	}
	adapted := make(map[string]catalog.ModelFacts, len(facts))
	for modelID, entry := range facts {
		adapted[modelID] = catalog.ModelFacts{ContextWindow: entry.ContextWindow, MaxOutput: entry.MaxOutput}
	}
	return adapted
}

// catalogPrivacyEvaluator bridges providers.EvaluateModelPrivacy into catalog.Service
// without importing internal/providers from internal/catalog.
func catalogPrivacyEvaluator(registry *providers.Registry) catalog.PrivacyEvaluator {
	return func(definitionID, billingMode string, isFree bool, accountPrivacyModel string, manualScore *int, zdr *catalog.OpenRouterZDRInfo, apiPrivacy *catalog.ModelPrivacy) *catalog.PrivacyScore {
		def, ok := registry.Get(definitionID)
		if !ok {
			if manualScore != nil {
				v := *manualScore
				return &catalog.PrivacyScore{Score: &v, Source: "manual"}
			}
			return &catalog.PrivacyScore{Score: nil, Source: "unknown"}
		}
		var hint *providers.OpenRouterZDRHint
		if zdr != nil {
			hint = &providers.OpenRouterZDRHint{
				HasStrictZDR:       zdr.HasStrictZDR,
				HasSafetyRetention: zdr.HasSafetyRetention,
			}
		}
		var mp *providers.ModelPrivacy
		if apiPrivacy != nil {
			mp = &providers.ModelPrivacy{
				TrainsOnData:       apiPrivacy.TrainsOnData,
				Retention:          apiPrivacy.Retention,
				RetentionDays:      apiPrivacy.RetentionDays,
				HasStrictZDR:       apiPrivacy.HasStrictZDR,
				HasSafetyRetention: apiPrivacy.HasSafetyRetention,
				Notes:              apiPrivacy.Notes,
			}
		}
		res := providers.EvaluateModelPrivacy(def, billingMode, isFree, accountPrivacyModel, manualScore, hint, mp)
		return &catalog.PrivacyScore{
			Score:  res.Score,
			Source: res.Source,
			Gates: catalog.PrivacyGates{
				Local:           res.Gates.Local,
				PerModel:        res.Gates.PerModel,
				NoTraining:      res.Gates.NoTraining,
				Retention:       res.Gates.Retention,
				RetentionDays:   res.Gates.RetentionDays,
				DirectProvider:  res.Gates.DirectProvider,
				Compliance:      res.Gates.Compliance,
				Jurisdiction:    res.Gates.Jurisdiction,
				FreeTierApplied: res.Gates.FreeTierApplied,
				PolicyURL:       res.Gates.PolicyURL,
				Notes:           res.Gates.Notes,
			},
		}
	}
}

// accountModels lists a connection's models for a catalog sync.
type accountModels struct {
	accounts *providers.Service
	registry *providers.Registry
}

func (m accountModels) ListModels(ctx context.Context, accountID string) ([]catalog.ListedModel, bool, error) {
	runtime, err := m.accounts.Runtime(ctx, accountID)
	if err != nil {
		return nil, false, err
	}
	if runtime == nil || !runtime.Enabled {
		return nil, false, nil
	}
	adapter, err := m.accounts.AdapterFor(ctx, runtime)
	if err != nil {
		return nil, false, err
	}
	if adapter == nil {
		return nil, false, nil
	}
	listed, err := adapter.ListModels(ctx)
	if err != nil {
		return nil, false, err
	}
	out := make([]catalog.ListedModel, 0, len(listed))
	for _, model := range listed {
		out = append(out, listedModel(model))
	}
	return out, true, nil
}

// listedModel is providers.Model as the catalog records it.
func listedModel(model providers.Model) catalog.ListedModel {
	out := catalog.ListedModel{
		ID:              model.ID,
		Name:            model.Name,
		Kind:            model.Kind,
		PriceKnown:      model.PriceKnown,
		PriceIn:         model.PriceIn,
		PriceOut:        model.PriceOut,
		PriceCachedIn:   model.PriceCachedIn,
		PriceCacheWrite: model.PriceCacheWrite,
		FreeHint:        model.FreeHint,
		PaidOnly:        model.PaidOnly,
		Tools:           model.Tools,
		Vision:          model.Vision,
		JSON:            model.JSON,
		Reasoning:       model.Reasoning,
		Decision:        model.Decision,
		UnitPrice:       model.UnitPrice,
		OptIn:           optIn(model.Raw),
		Censorship:      model.Censorship,
	}
	if model.Privacy != nil {
		out.Privacy = &catalog.ModelPrivacy{
			TrainsOnData:       model.Privacy.TrainsOnData,
			Retention:          model.Privacy.Retention,
			RetentionDays:      model.Privacy.RetentionDays,
			HasStrictZDR:       model.Privacy.HasStrictZDR,
			HasSafetyRetention: model.Privacy.HasSafetyRetention,
			Notes:              model.Privacy.Notes,
		}
	}
	out.ContextWindow = int64Ptr(model.ContextWindow)
	out.MaxOutput = int64Ptr(model.MaxOutput)
	if model.PriceUnit != nil {
		out.PriceUnit = *model.PriceUnit
	}
	return out
}

// optIn is a listing entry's optIn flag (the catalog reads it off the raw model
// record).
func optIn(raw map[string]any) bool {
	if raw == nil {
		return false
	}
	value, ok := raw["optIn"].(bool)
	return ok && value
}

func int64Ptr(value *int) *int64 {
	if value == nil {
		return nil
	}
	converted := int64(*value)
	return &converted
}

// accountCatalog is the catalog as the providers domain consumes it when a
// connection is created or its traffic is reclassified.
type accountCatalog struct {
	svc *catalog.Service
}

func (c accountCatalog) SyncAccount(ctx context.Context, accountID string) (any, error) {
	return c.svc.SyncAccount(ctx, accountID)
}

func (c accountCatalog) ReclassifyAccount(ctx context.Context, accountID string) error {
	return c.svc.ReclassifyAccount(ctx, accountID)
}

func (c accountCatalog) FlagModel(ctx context.Context, ref int64, flags map[string]any) (bool, error) {
	return c.svc.FlagModel(ctx, ref, flags)
}

// quotaRecorder is the quota store as the providers domain writes allowance
// observations through.
type quotaRecorder struct {
	svc *quota.Service
}

func (r quotaRecorder) SetState(scope, metric string, obs providers.QuotaObservation, source string, now time.Time) error {
	return r.svc.SetState(scope, metric, quota.Observation{
		Metric:    metric,
		Limit:     obs.Limit,
		Remaining: obs.Remaining,
		ResetAt:   obs.ResetAt,
	}, source, now)
}

// quotaDefinitions is the provider registry as the quota domain reads the
// curated limits of a definition.
type quotaDefinitions struct {
	registry *providers.Registry
}

func (q quotaDefinitions) QuotaDefinition(definitionID string) *quota.Definition {
	def, ok := q.registry.Get(definitionID)
	if !ok {
		return nil
	}
	limits := quota.Limits{
		Pool:      def.Limits.Pool,
		PoolMatch: def.Limits.PoolMatch,
		Defaults:  limitValues(def.Limits.Defaults),
		Account:   limitValues(def.Limits.Account),
		Models:    make([]quota.ModelLimit, 0, len(def.Limits.Models)),
	}
	for _, limit := range def.Limits.Models {
		limits.Models = append(limits.Models, quota.ModelLimit{
			Match:  limit.Match,
			Values: limitValues(limit.LimitSpec),
		})
	}
	return &quota.Definition{
		Limits: limits,
		Header: quota.HeaderConfig{
			HeaderPeriods: map[string]string{
				"requests": def.Quota.HeaderPeriods.Requests,
				"tokens":   def.Quota.HeaderPeriods.Tokens,
			},
			PlainHeaderMetric: def.Quota.PlainHeaderMetric,
		},
	}
}

// limitValues turns a definition's stated limits into the metric map the quota
// domain works with; an unstated metric stays absent.
func limitValues(spec providers.LimitSpec) map[string]float64 {
	values := map[string]float64{}
	add := func(metric string, value int) {
		if value > 0 {
			values[metric] = float64(value)
		}
	}
	add(quota.RPM, spec.RPM)
	add(quota.RPD, spec.RPD)
	add(quota.TPM, spec.TPM)
	add(quota.TPD, spec.TPD)
	add("concurrent", spec.Concurrent)
	return values
}

// withoutTimeout is the client without its whole-request timeout, for the
// proxy pool's direct route: it carries streamed answers, and every call brings
// its own deadline.
func withoutTimeout(client *http.Client) *http.Client {
	copied := *client
	copied.Timeout = 0
	return &copied
}

// proxyPool is the outbound SOCKS pool as the provider HTTP layer uses it.
type proxyPool struct {
	svc *proxies.Service
}

func (p proxyPool) Enabled() bool {
	if p.svc == nil {
		return false
	}
	policy, err := p.svc.PoolPolicy(context.Background())
	return err == nil && policy.Enabled
}

func (p proxyPool) Do(req *http.Request) (*http.Response, error) {
	return p.svc.Fetch(req.Context(), req)
}

func (p proxyPool) DoTLS(req *http.Request, hello providers.TLSClientHelloFunc) (*http.Response, error) {
	return p.svc.FetchTLS(req.Context(), req, hello)
}
