package adapters

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func TestCodexUsageURL(t *testing.T) {
	cases := map[string]string{
		"https://chatgpt.com/backend-api/codex":  "https://chatgpt.com/backend-api/wham/usage",
		"https://chatgpt.com/backend-api/codex/": "https://chatgpt.com/backend-api/wham/usage",
		"https://codex.example.test":             "https://codex.example.test/api/codex/usage",
	}
	for base, want := range cases {
		if got := codexUsageURL(base); got != want {
			t.Errorf("%s: %q, want %q", base, got, want)
		}
	}
}

func TestCodexFetchQuotaReadsThePlanWindows(t *testing.T) {
	// A weekly window that ChatGPT renewed early: the probe sees it at once.
	upstream := newChatProvider(t, func(w http.ResponseWriter, r *http.Request, call chatCall) {
		if call.path != "/backend-api/wham/usage" {
			http.NotFound(w, r)
			return
		}
		if call.headers.Get("Authorization") != "Bearer access-1" || call.headers.Get("chatgpt-account-id") != "acct-1" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"plan_type":"plus","rate_limit":{"allowed":true,"limit_reached":false,
			"primary_window":{"used_percent":25,"limit_window_seconds":18000,"reset_after_seconds":3600,"reset_at":1800000000},
			"secondary_window":{"used_percent":3,"limit_window_seconds":604800,"reset_after_seconds":600000}}}`))
	})
	adapter := codexAdapterFor(t, upstream.url(), &fakeCodexSignIn{access: "access-1", accountID: "acct-1"})
	windows, err := adapter.FetchQuota(context.Background())
	if err != nil {
		t.Fatalf("FetchQuota: %v", err)
	}
	if len(windows) != 2 {
		t.Fatalf("windows = %+v", windows)
	}
	five, week := windows[0], windows[1]
	if five.Metric != "plan_5h" || *five.Remaining != 75 || *five.Limit != 100 || *five.ResetAt != 1800000000000 {
		t.Errorf("5h = %+v", five)
	}
	if week.Metric != "plan_week" || *week.Remaining != 97 || week.ResetAt == nil {
		t.Errorf("week = %+v", week)
	}
	if at := time.UnixMilli(*week.ResetAt); time.Until(at) < 6*24*time.Hour {
		t.Errorf("week reset = %v", at)
	}
}

func TestCodexUsageWithoutWindowsIsEmpty(t *testing.T) {
	if windows := codexUsageWindows(map[string]any{"plan_type": "free"}, time.Now()); len(windows) != 0 {
		t.Errorf("windows = %+v", windows)
	}
}
