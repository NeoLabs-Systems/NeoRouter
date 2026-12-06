package catalog

// PrivacyGates mirrors providers.PrivacyGates for catalog API responses without
// coupling internal/catalog to internal/providers.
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

// ModelPrivacy holds per-model privacy fields reported by a provider's live API.
type ModelPrivacy struct {
	TrainsOnData       *bool  `json:"trainsOnData,omitempty"`
	Retention          string `json:"retention,omitempty"`
	RetentionDays      *int   `json:"retentionDays,omitempty"`
	HasStrictZDR       bool   `json:"hasStrictZdr,omitempty"`
	HasSafetyRetention bool   `json:"hasSafetyRetention,omitempty"`
	Notes              string `json:"notes,omitempty"`
}

// PrivacyScore mirrors providers.PrivacyScore for catalog API responses.
// A nil Score means undefined and is treated as 0 for minimum-privacy checks.
type PrivacyScore struct {
	Score  *int         `json:"score"`
	Source string       `json:"source"`
	Gates  PrivacyGates `json:"gates"`
}

// PrivacyEvaluator computes one catalog model's privacy score and breakdown.
// Injected by internal/app from providers.EvaluateModelPrivacy.
type PrivacyEvaluator func(definitionID, billingMode string, isFree bool, accountPrivacyModel string, manualScore *int, zdr *OpenRouterZDRInfo, apiPrivacy *ModelPrivacy) *PrivacyScore

func optionString(optionsJSON, key string) string {
	obj := parseJSONObject(optionsJSON)
	if text, ok := obj[key].(string); ok {
		return text
	}
	return ""
}

func rawModelPrivacy(raw map[string]any) *ModelPrivacy {
	nested, ok := raw["privacy"].(map[string]any)
	if !ok || len(nested) == 0 {
		return nil
	}
	out := &ModelPrivacy{}
	if v, ok := nested["trainsOnData"].(bool); ok {
		out.TrainsOnData = &v
	}
	if v, ok := nested["retention"].(string); ok {
		out.Retention = v
	}
	if v, ok := nested["retentionDays"].(float64); ok {
		d := int(v)
		out.RetentionDays = &d
	}
	if v, ok := nested["hasStrictZdr"].(bool); ok {
		out.HasStrictZDR = v
	}
	if v, ok := nested["hasSafetyRetention"].(bool); ok {
		out.HasSafetyRetention = v
	}
	if v, ok := nested["notes"].(string); ok {
		out.Notes = v
	}
	return out
}
