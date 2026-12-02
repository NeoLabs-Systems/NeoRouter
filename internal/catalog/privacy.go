package catalog

// PrivacyGates mirrors providers.PrivacyGates for catalog API responses without
// coupling internal/catalog to internal/providers.
type PrivacyGates struct {
	Local           bool     `json:"local"`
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

// PrivacyScore mirrors providers.PrivacyScore for catalog API responses.
// A nil Score means undefined and is treated as 0 for minimum-privacy checks.
type PrivacyScore struct {
	Score  *int         `json:"score"`
	Source string       `json:"source"`
	Gates  PrivacyGates `json:"gates"`
}

// PrivacyEvaluator computes one catalog model's privacy score and breakdown.
// Injected by internal/app from providers.EvaluatePrivacy.
type PrivacyEvaluator func(definitionID, billingMode string, isFree bool, accountPrivacyModel string, manualScore *int, zdr *OpenRouterZDRInfo) *PrivacyScore

func optionString(optionsJSON, key string) string {
	obj := parseJSONObject(optionsJSON)
	if text, ok := obj[key].(string); ok {
		return text
	}
	return ""
}
