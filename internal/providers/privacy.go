package providers

import "strings"

// Retention values in a provider's privacy policy.
const (
	RetentionZero    = "zero"
	RetentionSafety  = "safety"
	RetentionBounded = "bounded"
	RetentionUnknown = "unknown"
)

// PrivacyModel presets selectable for custom providers and account-level overrides
// (stored in provider_accounts.options_json["privacyModel"]).
const (
	PrivacyModelLocal      = "local"
	PrivacyModelZDR        = "zdr"
	PrivacyModelBounded    = "bounded"
	PrivacyModelNoTraining = "no_training"
	PrivacyModelTrains     = "trains"
	PrivacyModelUnknown    = "unknown"
)

// PrivacyPolicy describes a provider's documented data-handling policy.
type PrivacyPolicy struct {
	PerModel      bool           `json:"perModel,omitempty"`
	TrainsOnData  *bool          `json:"trainsOnData,omitempty"`
	Retention     string         `json:"retention,omitempty"`     // zero | safety | bounded | unknown
	RetentionDays *int           `json:"retentionDays,omitempty"` // e.g., 30, 55
	Jurisdiction  string         `json:"jurisdiction,omitempty"`  // eu | us | cn | global
	Compliance    []string       `json:"compliance,omitempty"`    // gdpr | soc2 | hipaa | dpa
	PolicyURL     string         `json:"policyUrl,omitempty"`
	Notes         string         `json:"notes,omitempty"`
	FreeTier      *PrivacyPolicy `json:"freeTier,omitempty"`
	// ZeroRetentionGroups are the listing's model groups the provider promises
	// zero retention for, when it does not promise it for every model.
	ZeroRetentionGroups []string `json:"zeroRetentionGroups,omitempty"`
}

// ModelPrivacy holds per-model privacy fields fetched directly from a
// provider's API (e.g., OpenRouter /endpoints/zdr or /models metadata on Nous
// and other multi-model endpoints).
type ModelPrivacy struct {
	TrainsOnData       *bool  `json:"trainsOnData,omitempty"`
	Retention          string `json:"retention,omitempty"`
	RetentionDays      *int   `json:"retentionDays,omitempty"`
	HasStrictZDR       bool   `json:"hasStrictZdr,omitempty"`
	HasSafetyRetention bool   `json:"hasSafetyRetention,omitempty"`
	Notes              string `json:"notes,omitempty"`
}

// PrivacyGates are the structured logic-gate results behind a PrivacyScore,
// shown in the UI breakdown tooltip and dialog.
type PrivacyGates struct {
	Local           bool     `json:"local"`
	PerModel        bool     `json:"perModel,omitempty"`
	NoTraining      *bool    `json:"noTraining"`
	Retention       string   `json:"retention"`
	RetentionDays   *int     `json:"retentionDays,omitempty"`
	DirectProvider  bool     `json:"directProvider"`
	Compliance      []string `json:"compliance,omitempty"`
	Jurisdiction    string   `json:"jurisdiction,omitempty"`
	FreeTierApplied bool     `json:"freeTierApplied,omitempty"`
	PolicyURL       string   `json:"policyUrl,omitempty"`
	Notes           string   `json:"notes,omitempty"`
}

// PrivacyScore is the evaluated 0–10 privacy rating for a provider account or
// model. A nil Score means undefined (unknown policy) or per-model, and is
// treated as 0 for minimum-privacy enforcement.
type PrivacyScore struct {
	Score  *int         `json:"score"`
	Source string       `json:"source"` // local | manual | account_override | provider_api | openrouter_zdr | provider_policy | per_model | pool | unknown
	Gates  PrivacyGates `json:"gates"`
}

// EffectiveScore returns the numeric 0–10 score, treating undefined (nil) as 0.
func (p PrivacyScore) EffectiveScore() int {
	if p.Score == nil {
		return 0
	}
	return *p.Score
}

// OpenRouterZDRHint carries live Zero Data Retention status for one OpenRouter
// model from GET /api/v1/endpoints/zdr.
type OpenRouterZDRHint struct {
	HasStrictZDR       bool
	HasSafetyRetention bool
}

// ValidPrivacyModel reports whether value is an accepted options.privacyModel preset.
func ValidPrivacyModel(value string) bool {
	switch value {
	case "", PrivacyModelLocal, PrivacyModelZDR, PrivacyModelBounded,
		PrivacyModelNoTraining, PrivacyModelTrains, PrivacyModelUnknown:
		return true
	}
	return false
}

// EvaluateAccountPrivacy computes the provider-level privacy badge shown on the
// Providers screen. For multi-model providers where privacy varies per model
// (such as OpenRouter and Nous) and no explicit account privacyModel override
// is set, it returns a neutral "per_model" state instead of downvoting the
// provider itself.
func EvaluateAccountPrivacy(def Definition, billingMode string, accountPrivacyModel string) PrivacyScore {
	if strings.TrimSpace(accountPrivacyModel) == "" && def.Privacy != nil && def.Privacy.PerModel {
		direct := def.Category != CategoryAggregator && def.Category != CategoryPool
		return PrivacyScore{
			Score:  nil,
			Source: "per_model",
			Gates: PrivacyGates{
				PerModel:       true,
				DirectProvider: direct,
				Retention:      RetentionUnknown,
				PolicyURL:      def.Privacy.PolicyURL,
				Notes:          "Privacy varies per model on this provider. Check the Models screen for individual model scores.",
			},
		}
	}
	return EvaluatePrivacy(def, billingMode, false, accountPrivacyModel, nil, nil)
}

// EvaluatePrivacy computes the 0–10 privacy score and logic-gate breakdown for
// an account or model. Precedence:
//  1. Per-model manual override (manualScore, 0..10)
//  2. Per-account privacyModel preset (options.privacyModel)
//  3. Local category (10/10) or Pool partner (undefined/0)
//  4. Live per-model API privacy data (OpenRouter ZDR / provider listing API)
//  5. Curated provider policy in definitions.json (with freeTier override when applicable)
func EvaluatePrivacy(def Definition, billingMode string, isFree bool, accountPrivacyModel string, manualScore *int, zdr *OpenRouterZDRHint) PrivacyScore {
	return EvaluateModelPrivacy(def, billingMode, isFree, accountPrivacyModel, manualScore, zdr, nil)
}

// EvaluateModelPrivacy is EvaluatePrivacy with optional per-model privacy
// metadata extracted directly from the provider's live API listing.
func EvaluateModelPrivacy(def Definition, billingMode string, isFree bool, accountPrivacyModel string, manualScore *int, zdr *OpenRouterZDRHint, apiPrivacy *ModelPrivacy) PrivacyScore {
	direct := def.Category != CategoryAggregator && def.Category != CategoryPool

	// 1. Per-model manual score override wins over everything else.
	if manualScore != nil {
		clamped := clampPrivacyScore(*manualScore)
		base := evaluateBasePrivacy(def, billingMode, isFree, accountPrivacyModel, zdr, apiPrivacy, direct)
		base.Score = &clamped
		base.Source = "manual"
		return base
	}

	return evaluateBasePrivacy(def, billingMode, isFree, accountPrivacyModel, zdr, apiPrivacy, direct)
}

func evaluateBasePrivacy(def Definition, billingMode string, isFree bool, accountPrivacyModel string, zdr *OpenRouterZDRHint, apiPrivacy *ModelPrivacy, direct bool) PrivacyScore {
	preset := strings.TrimSpace(accountPrivacyModel)
	if preset != "" {
		return evaluatePreset(preset, direct, def.Privacy)
	}

	// Gate 0: Local / Self-hosted providers never send prompts off the host.
	if def.Category == CategoryLocal {
		score := 10
		noTrain := true
		return PrivacyScore{
			Score:  &score,
			Source: "local",
			Gates: PrivacyGates{
				Local:          true,
				NoTraining:     &noTrain,
				Retention:      RetentionZero,
				DirectProvider: true,
				Notes:          "Runs locally; prompts never leave your host.",
			},
		}
	}

	// Gate 1: Pool partners relay requests to another NeoRouter peer.
	if def.Category == CategoryPool || def.ID == "neorouter_peer" {
		return PrivacyScore{
			Score:  nil,
			Source: "pool",
			Gates: PrivacyGates{
				Local:          false,
				NoTraining:     nil,
				Retention:      RetentionUnknown,
				DirectProvider: false,
				Notes:          "Relayed through a pool partner; data handling depends on the peer.",
			},
		}
	}

	// Gate 2: Free-tier resolution (either account is free_tier or model is free).
	policy := def.Privacy
	freeTierApplied := false
	if policy != nil && policy.FreeTier != nil && (billingMode == string(BillingFreeTier) || isFree) {
		merged := mergeFreeTierPolicy(policy, policy.FreeTier)
		policy = &merged
		freeTierApplied = true
	}

	// Gate 3: Live per-model API privacy data (from authenticated /endpoints/zdr
	// or per-model fields in /models).
	if !freeTierApplied && apiPrivacy != nil {
		var policyURL string
		if def.Privacy != nil {
			policyURL = def.Privacy.PolicyURL
		}
		if apiPrivacy.HasStrictZDR || apiPrivacy.HasSafetyRetention {
			noTrain := true
			retention := RetentionSafety
			score := 6
			if direct {
				score = 7
			}
			notes := apiPrivacy.Notes
			if apiPrivacy.HasStrictZDR {
				retention = RetentionZero
				score = 8
				if direct {
					score = 9
				}
				if notes == "" {
					notes = "API reports Zero Data Retention (no training, zero data retention)."
				}
			} else if notes == "" {
				notes = "API reports Safety Retention (no training, abuse-only retention)."
			}
			source := "provider_api"
			if def.ID == "openrouter" {
				source = "openrouter_zdr"
			}
			return PrivacyScore{
				Score:  &score,
				Source: source,
				Gates: PrivacyGates{
					Local:          false,
					NoTraining:     &noTrain,
					Retention:      retention,
					DirectProvider: direct,
					PolicyURL:      policyURL,
					Notes:          notes,
				},
			}
		}
		if apiPrivacy.TrainsOnData != nil {
			return scoreFromPolicy(&PrivacyPolicy{
				TrainsOnData:  apiPrivacy.TrainsOnData,
				Retention:     apiPrivacy.Retention,
				RetentionDays: apiPrivacy.RetentionDays,
				PolicyURL:     policyURL,
				Notes:         apiPrivacy.Notes,
			}, direct, false, "provider_api")
		}
	}

	// Gate 4: OpenRouter global cached ZDR index upgrades paid OpenRouter models.
	if def.ID == "openrouter" && !freeTierApplied && !isFree && zdr != nil {
		noTrain := true
		retention := RetentionUnknown
		score := 3
		notes := "Paid OpenRouter model; ZDR not confirmed for this endpoint."
		if zdr.HasStrictZDR {
			retention = RetentionZero
			score = 8
			notes = "OpenRouter ZDR-eligible endpoint (no training, zero data retention)."
		} else if zdr.HasSafetyRetention {
			retention = RetentionSafety
			score = 6
			notes = "OpenRouter Safety Retention endpoint (no training, abuse-only retention)."
		}
		var policyURL string
		if def.Privacy != nil {
			policyURL = def.Privacy.PolicyURL
		}
		return PrivacyScore{
			Score:  &score,
			Source: "openrouter_zdr",
			Gates: PrivacyGates{
				Local:          false,
				NoTraining:     &noTrain,
				Retention:      retention,
				DirectProvider: false,
				PolicyURL:      policyURL,
				Notes:          notes,
			},
		}
	}

	return scoreFromPolicy(policy, direct, freeTierApplied, "provider_policy")
}

func evaluatePreset(preset string, direct bool, basePolicy *PrivacyPolicy) PrivacyScore {
	var policyURL string
	if basePolicy != nil {
		policyURL = basePolicy.PolicyURL
	}
	switch preset {
	case PrivacyModelLocal:
		score := 10
		noTrain := true
		return PrivacyScore{
			Score:  &score,
			Source: "account_override",
			Gates: PrivacyGates{
				Local:          true,
				NoTraining:     &noTrain,
				Retention:      RetentionZero,
				DirectProvider: true,
				PolicyURL:      policyURL,
				Notes:          "Configured as local / self-hosted endpoint.",
			},
		}
	case PrivacyModelZDR:
		trains := false
		return scoreFromPolicy(&PrivacyPolicy{
			TrainsOnData: &trains,
			Retention:    RetentionZero,
			PolicyURL:    policyURL,
			Notes:        "Configured as Zero Data Retention (no training).",
		}, direct, false, "account_override")
	case PrivacyModelBounded:
		trains := false
		return scoreFromPolicy(&PrivacyPolicy{
			TrainsOnData: &trains,
			Retention:    RetentionBounded,
			PolicyURL:    policyURL,
			Notes:        "Configured as bounded retention (no training).",
		}, direct, false, "account_override")
	case PrivacyModelNoTraining:
		trains := false
		return scoreFromPolicy(&PrivacyPolicy{
			TrainsOnData: &trains,
			Retention:    RetentionUnknown,
			PolicyURL:    policyURL,
			Notes:        "Configured as no training (retention unknown).",
		}, direct, false, "account_override")
	case PrivacyModelTrains:
		trains := true
		return scoreFromPolicy(&PrivacyPolicy{
			TrainsOnData: &trains,
			Retention:    RetentionUnknown,
			PolicyURL:    policyURL,
			Notes:        "Configured as may train on prompts.",
		}, direct, false, "account_override")
	default: // PrivacyModelUnknown
		return PrivacyScore{
			Score:  nil,
			Source: "account_override",
			Gates: PrivacyGates{
				Local:          false,
				NoTraining:     nil,
				Retention:      RetentionUnknown,
				DirectProvider: direct,
				PolicyURL:      policyURL,
				Notes:          "Privacy policy marked unknown.",
			},
		}
	}
}

func scoreFromPolicy(policy *PrivacyPolicy, direct, freeTierApplied bool, source string) PrivacyScore {
	if policy == nil || policy.TrainsOnData == nil {
		var policyURL, notes string
		if policy != nil {
			policyURL = policy.PolicyURL
			notes = policy.Notes
		}
		return PrivacyScore{
			Score:  nil,
			Source: "unknown",
			Gates: PrivacyGates{
				Local:           false,
				NoTraining:      nil,
				Retention:       RetentionUnknown,
				DirectProvider:  direct,
				FreeTierApplied: freeTierApplied,
				PolicyURL:       policyURL,
				Notes:           notes,
			},
		}
	}

	retention := policy.Retention
	if retention == "" {
		retention = RetentionUnknown
	}
	noTrain := !*policy.TrainsOnData

	var score int
	if *policy.TrainsOnData {
		// Gate 4: Trains on prompts -> hard cap 0..1.
		if retention == RetentionBounded || retention == RetentionSafety || retention == RetentionZero {
			score = 1
		} else {
			score = 0
		}
	} else {
		// Gate 5: Does not train -> base score by retention tier.
		switch retention {
		case RetentionZero:
			score = 8
		case RetentionSafety:
			score = 6
		case RetentionBounded:
			score = 5
		default:
			score = 3
		}
		// Gate 6: Modifiers (clamped to max 9 for cloud providers).
		if direct {
			score++
		}
		if hasStrongCompliance(policy.Jurisdiction, policy.Compliance) {
			score++
		}
		if score > 9 {
			score = 9
		}
	}

	var compliance []string
	if len(policy.Compliance) > 0 {
		compliance = append([]string(nil), policy.Compliance...)
	}

	return PrivacyScore{
		Score:  &score,
		Source: source,
		Gates: PrivacyGates{
			Local:           false,
			NoTraining:      &noTrain,
			Retention:       retention,
			RetentionDays:   policy.RetentionDays,
			DirectProvider:  direct,
			Compliance:      compliance,
			Jurisdiction:    policy.Jurisdiction,
			FreeTierApplied: freeTierApplied,
			PolicyURL:       policy.PolicyURL,
			Notes:           policy.Notes,
		},
	}
}

func mergeFreeTierPolicy(base, free *PrivacyPolicy) PrivacyPolicy {
	out := *free
	if out.PolicyURL == "" {
		out.PolicyURL = base.PolicyURL
	}
	if out.Jurisdiction == "" {
		out.Jurisdiction = base.Jurisdiction
	}
	return out
}

func hasStrongCompliance(jurisdiction string, compliance []string) bool {
	if strings.EqualFold(jurisdiction, "eu") || strings.EqualFold(jurisdiction, "eea") {
		return true
	}
	for _, item := range compliance {
		switch strings.ToLower(item) {
		case "gdpr", "soc2", "hipaa", "dpa":
			return true
		}
	}
	return false
}

func clampPrivacyScore(score int) int {
	if score < 0 {
		return 0
	}
	if score > 10 {
		return 10
	}
	return score
}
