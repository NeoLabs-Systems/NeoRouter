package adapters

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// FetchQuota reads the plan's Codex limits from the usage endpoint the Codex
// client's /status reads. ChatGPT also reports them on every answer, but a
// window that is used up gets no answers, and ChatGPT sometimes renews a
// window early: this probe is how an early renewal is seen.
func (a *codexAdapter) FetchQuota(ctx context.Context) ([]providers.QuotaWindow, error) {
	headers, err := a.codexHeaders(ctx, nil)
	if err != nil {
		return nil, err
	}
	response, err := a.request(ctx, codexUsageURL(a.baseURL), providers.Request{Method: http.MethodGet, Headers: httpHeaders(headers)}, validationTimeoutMS*time.Millisecond)
	if err != nil {
		return nil, err
	}
	return codexUsageWindows(response.Data, time.Now()), nil
}

// codexUsageURL is the usage endpoint next to a Codex base URL: the ChatGPT
// backend serves it as /wham/usage, the Codex API as /api/codex/usage.
func codexUsageURL(baseURL string) string {
	root := strings.TrimSuffix(strings.TrimRight(baseURL, "/"), "/codex")
	if strings.Contains(root, "/backend-api") {
		return root + "/wham/usage"
	}
	return root + "/api/codex/usage"
}

// codexUsageWindows turns the usage answer's primary and secondary windows
// into plan windows, as percentages left.
func codexUsageWindows(body any, now time.Time) []providers.QuotaWindow {
	data, _ := body.(map[string]any)
	limits, _ := data["rate_limit"].(map[string]any)
	var out []providers.QuotaWindow
	for _, slot := range []string{"primary_window", "secondary_window"} {
		window, _ := limits[slot].(map[string]any)
		used, ok := window["used_percent"].(float64)
		if !ok {
			continue
		}
		seconds, _ := window["limit_window_seconds"].(float64)
		var resetAt *int64
		if at, ok := window["reset_at"].(float64); ok && at > 0 {
			value := int64(at * 1000)
			resetAt = &value
		} else if after, ok := window["reset_after_seconds"].(float64); ok && after > 0 {
			value := now.Add(time.Duration(after * float64(time.Second))).UnixMilli()
			resetAt = &value
		}
		limit, remaining := 100.0, max(0, min(100, 100-used))
		out = append(out, providers.QuotaWindow{Metric: codexWindowMetric(seconds / 60), Limit: &limit, Remaining: &remaining, ResetAt: resetAt})
	}
	return out
}

// codexWindowMetric names a window by its length, as the answer headers are
// read: up to six hours is the 5-hour window, up to eight days the weekly one.
func codexWindowMetric(minutes float64) string {
	switch {
	case minutes > 0 && minutes <= 6*60:
		return "plan_5h"
	case minutes > 0 && minutes <= 8*24*60:
		return "plan_week"
	}
	return "plan_month"
}
