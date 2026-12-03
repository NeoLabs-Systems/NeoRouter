package providers

import "testing"

func boolPtr(v bool) *bool { return &v }
func intPtr(v int) *int    { return &v }

func TestEvaluatePrivacyLogicGates(t *testing.T) {
	t.Run("local provider scores 10", func(t *testing.T) {
		def := Definition{ID: "ollama", Category: CategoryLocal}
		got := EvaluatePrivacy(def, "free_tier", true, "", nil, nil)
		if got.Score == nil || *got.Score != 10 {
			t.Fatalf("score = %v, want 10", got.Score)
		}
		if got.Source != "local" || !got.Gates.Local {
			t.Fatalf("unexpected source/gates: %+v", got)
		}
	})

	t.Run("pool partner is undefined and effective 0", func(t *testing.T) {
		def := Definition{ID: "neorouter_peer", Category: CategoryPool}
		got := EvaluatePrivacy(def, "free_tier", true, "", nil, nil)
		if got.Score != nil || got.EffectiveScore() != 0 {
			t.Fatalf("score = %v, effective = %d, want nil / 0", got.Score, got.EffectiveScore())
		}
		if got.Source != "pool" {
			t.Fatalf("source = %q, want pool", got.Source)
		}
	})

	t.Run("unknown custom provider is undefined and effective 0", func(t *testing.T) {
		def := Definition{ID: "custom_openai", Category: CategoryCustom}
		got := EvaluatePrivacy(def, "paid", false, "", nil, nil)
		if got.Score != nil || got.EffectiveScore() != 0 {
			t.Fatalf("score = %v, effective = %d, want nil / 0", got.Score, got.EffectiveScore())
		}
	})

	t.Run("direct ZDR + compliance clamps to 9", func(t *testing.T) {
		def := Definition{
			ID:       "mistral",
			Category: CategoryPaid,
			Privacy: &PrivacyPolicy{
				TrainsOnData: boolPtr(false),
				Retention:    RetentionZero,
				Jurisdiction: "eu",
				Compliance:   []string{"gdpr"},
			},
		}
		got := EvaluatePrivacy(def, "paid", false, "", nil, nil)
		if got.Score == nil || *got.Score != 9 {
			t.Fatalf("score = %v, want 9", got.Score)
		}
	})

	t.Run("direct bounded retention + compliance scores 7", func(t *testing.T) {
		def := Definition{
			ID:       "anthropic",
			Category: CategoryPaid,
			Privacy: &PrivacyPolicy{
				TrainsOnData:  boolPtr(false),
				Retention:     RetentionBounded,
				RetentionDays: intPtr(30),
				Compliance:    []string{"soc2"},
			},
		}
		got := EvaluatePrivacy(def, "paid", false, "", nil, nil)
		if got.Score == nil || *got.Score != 7 {
			t.Fatalf("score = %v, want 7", got.Score)
		}
	})

	t.Run("free tier override drops google free to 0 while paid is 7", func(t *testing.T) {
		def := Definition{
			ID:       "google",
			Category: CategoryFree,
			Privacy: &PrivacyPolicy{
				TrainsOnData:  boolPtr(false),
				Retention:     RetentionBounded,
				RetentionDays: intPtr(55),
				Compliance:    []string{"soc2"},
				FreeTier: &PrivacyPolicy{
					TrainsOnData: boolPtr(true),
					Retention:    RetentionUnknown,
				},
			},
		}
		freeGot := EvaluatePrivacy(def, "free_tier", true, "", nil, nil)
		if freeGot.Score == nil || *freeGot.Score != 0 || !freeGot.Gates.FreeTierApplied {
			t.Fatalf("free score = %+v, want 0 with FreeTierApplied", freeGot)
		}
		paidGot := EvaluatePrivacy(def, "paid", false, "", nil, nil)
		if paidGot.Score == nil || *paidGot.Score != 7 || paidGot.Gates.FreeTierApplied {
			t.Fatalf("paid score = %+v, want 7 without FreeTierApplied", paidGot)
		}
	})

	t.Run("openrouter live ZDR upgrades paid model to 8 and safety to 6", func(t *testing.T) {
		def := Definition{
			ID:       "openrouter",
			Category: CategoryAggregator,
			Privacy: &PrivacyPolicy{
				TrainsOnData: boolPtr(false),
				Retention:    RetentionUnknown,
				FreeTier: &PrivacyPolicy{
					TrainsOnData: boolPtr(true),
					Retention:    RetentionUnknown,
				},
			},
		}
		zdrGot := EvaluatePrivacy(def, "paid", false, "", nil, &OpenRouterZDRHint{HasStrictZDR: true})
		if zdrGot.Score == nil || *zdrGot.Score != 8 || zdrGot.Source != "openrouter_zdr" {
			t.Fatalf("zdr score = %+v, want 8 from openrouter_zdr", zdrGot)
		}
		safetyGot := EvaluatePrivacy(def, "paid", false, "", nil, &OpenRouterZDRHint{HasSafetyRetention: true})
		if safetyGot.Score == nil || *safetyGot.Score != 6 || safetyGot.Source != "openrouter_zdr" {
			t.Fatalf("safety score = %+v, want 6 from openrouter_zdr", safetyGot)
		}
		freeGot := EvaluatePrivacy(def, "paid", true, "", nil, &OpenRouterZDRHint{HasStrictZDR: true})
		if freeGot.Score == nil || *freeGot.Score != 0 {
			t.Fatalf("free openrouter model score = %+v, want 0", freeGot)
		}
	})

	t.Run("account privacyModel preset and per-model manual override precedence", func(t *testing.T) {
		def := Definition{ID: "custom_openai", Category: CategoryCustom}
		presetGot := EvaluatePrivacy(def, "paid", false, PrivacyModelLocal, nil, nil)
		if presetGot.Score == nil || *presetGot.Score != 10 || presetGot.Source != "account_override" {
			t.Fatalf("preset local = %+v, want 10 from account_override", presetGot)
		}
		zdrPreset := EvaluatePrivacy(def, "paid", false, PrivacyModelZDR, nil, nil)
		if zdrPreset.Score == nil || *zdrPreset.Score != 9 || zdrPreset.Source != "account_override" {
			t.Fatalf("preset zdr = %+v, want 9 from account_override", zdrPreset)
		}
		manualGot := EvaluatePrivacy(def, "paid", false, PrivacyModelLocal, intPtr(4), nil)
		if manualGot.Score == nil || *manualGot.Score != 4 || manualGot.Source != "manual" {
			t.Fatalf("manual = %+v, want 4 from manual", manualGot)
		}
	})

	t.Run("per-model providers do not get downvoted at account level", func(t *testing.T) {
		def := Definition{
			ID:       "openrouter",
			Category: CategoryAggregator,
			Privacy: &PrivacyPolicy{
				PerModel:     true,
				TrainsOnData: boolPtr(false),
				Retention:    RetentionUnknown,
			},
		}
		got := EvaluateAccountPrivacy(def, "paid", "")
		if got.Score != nil || got.Source != "per_model" || !got.Gates.PerModel {
			t.Fatalf("account privacy = %+v, want nil score with source=per_model and PerModel=true", got)
		}
	})

	t.Run("per-model API privacy metadata scores directly from API", func(t *testing.T) {
		def := Definition{
			ID:       "nous",
			Category: CategoryPaid,
			Privacy:  &PrivacyPolicy{PerModel: true, TrainsOnData: boolPtr(false), Retention: RetentionUnknown},
		}
		got := EvaluateModelPrivacy(def, "paid", false, "", nil, nil, &ModelPrivacy{HasStrictZDR: true})
		if got.Score == nil || *got.Score != 9 || got.Source != "provider_api" {
			t.Fatalf("api ZDR model = %+v, want 9 from provider_api", got)
		}
	})
}
