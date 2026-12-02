package catalog

import (
	"context"
	"net/http"
)

// openRouterZDRURL lists OpenRouter provider endpoints eligible for Zero Data
// Retention (ZDR) or Safety Retention.
const openRouterZDRURL = "https://openrouter.ai/api/v1/endpoints/zdr"

// OpenRouterZDRInfo summarizes the strongest retention guarantee OpenRouter
// reports for one model_id across its ZDR-eligible endpoints.
type OpenRouterZDRInfo struct {
	HasStrictZDR       bool `json:"hasStrictZdr"`
	HasSafetyRetention bool `json:"hasSafetyRetention"`
}

type openRouterZDRSource struct {
	baseURL string
	client  *http.Client
}

type openRouterZDREndpoint struct {
	ModelID         string `json:"model_id"`
	ProviderName    string `json:"provider_name"`
	SafetyRetention bool   `json:"safety_retention"`
}

// fetch reads OpenRouter's ZDR endpoint list and aggregates it by model_id.
func (s openRouterZDRSource) fetch(ctx context.Context) (map[string]OpenRouterZDRInfo, error) {
	var body struct {
		Data []openRouterZDREndpoint `json:"data"`
	}
	if err := fetchJSON(ctx, s.client, s.baseURL, nil, &body); err != nil {
		return nil, sourceError(err, "OpenRouter ZDR")
	}
	out := make(map[string]OpenRouterZDRInfo, len(body.Data))
	for _, ep := range body.Data {
		if ep.ModelID == "" {
			continue
		}
		info := out[ep.ModelID]
		if ep.SafetyRetention {
			info.HasSafetyRetention = true
		} else {
			info.HasStrictZDR = true
		}
		out[ep.ModelID] = info
	}
	return out, nil
}
