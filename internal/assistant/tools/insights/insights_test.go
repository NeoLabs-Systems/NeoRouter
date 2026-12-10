package insights

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/kit"
)

func fakeAPI(seen *[]string) *http.ServeMux {
	mux := http.NewServeMux()
	record := func(r *http.Request) { *seen = append(*seen, r.URL.Path+"?"+r.URL.RawQuery) }
	mux.HandleFunc("GET /api/v1/usage/summary", func(w http.ResponseWriter, r *http.Request) {
		record(r)
		io.WriteString(w, `{"range":"7d","totals":{"requests":200,"successes":190,"successRate":0.95,"costUsd":1.234,"savedUsd":4.5,"freeRequests":150,"avgLatencyMs":820,"inputTokens":1000,"outputTokens":500},
			"series":[{"bucket":1765152000000,"requests":120},{"bucket":1765238400000,"requests":80}],
			"topModels":[{"model_label":"groq/llama","requests":150,"cost":0}],"errors":[{"error_code":"rate_limited","count":7}]}`)
	})
	mux.HandleFunc("GET /api/v1/usage/analytics", func(w http.ResponseWriter, r *http.Request) {
		record(r)
		io.WriteString(w, `{"byModel":[{"key":"m1","name":"cheap","requests":90,"costUsd":0.1,"successRate":0.9,"latencyP50":500},{"key":"m2","name":"dear","requests":10,"costUsd":2,"successRate":1}]}`)
	})
	mux.HandleFunc("GET /api/v1/usage/logs", func(w http.ResponseWriter, r *http.Request) {
		record(r)
		long := strings.Repeat("x", 300)
		io.WriteString(w, `{"logs":[
			{"errorCode":"rate_limited","model":"groq/llama","errorMessage":"slow down","createdAt":1765238400000},
			{"errorCode":"rate_limited","model":"groq/llama","errorMessage":"slow down","createdAt":1765238500000},
			{"errorCode":"upstream","model":"x/y","errorMessage":"`+long+`","createdAt":1765238300000}]}`)
	})
	mux.HandleFunc("GET /api/v1/usage/health", func(w http.ResponseWriter, r *http.Request) {
		record(r)
		io.WriteString(w, `{"requests":50,"failed":3,"noCapacity":1,"shortOfCapacity":true,"failing":[{"slug":"groq","label":"Groq","attempts":10,"successes":2,"lastProblem":"429"}]}`)
	})
	return mux
}

func run(t *testing.T, seen *[]string, name string, args map[string]any) agent.Result {
	t.Helper()
	r := agent.NewRegistry()
	Register(r)
	tool, _ := r.Tool(name)
	ctx := kit.With(context.Background(), fakeAPI(seen), httptest.NewRequest(http.MethodGet, "/", nil))
	result, err := tool.Run(ctx, args)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return result
}

func TestUsageOverview(t *testing.T) {
	var seen []string
	result := run(t, &seen, "usage_overview", nil)
	if seen[0] != "/api/v1/usage/summary?range=7d" {
		t.Fatalf("called %v", seen)
	}
	data := result.Data.(map[string]any)
	if data["requests"] != 200.0 || data["freeShare"] != 0.75 || data["successRate"] != 0.95 {
		t.Fatalf("data = %+v", data)
	}
	if result.UI[0].Type != "stats" || result.UI[1].Type != "chart" || len(result.UI[1].Labels) != 2 {
		t.Fatalf("ui = %+v", result.UI)
	}
}

func TestSpendBreakdownSortsByCost(t *testing.T) {
	var seen []string
	result := run(t, &seen, "spend_breakdown", map[string]any{"range": "30d", "by": "model"})
	if seen[0] != "/api/v1/usage/analytics?range=30d" {
		t.Fatalf("called %v", seen)
	}
	rows := result.Data.(map[string]any)["rows"].([]map[string]any)
	if rows[0]["name"] != "dear" || rows[1]["latencyP50Ms"] != 500.0 {
		t.Fatalf("rows = %+v", rows)
	}
	if result.UI[0].Type != "table" || result.UI[1].Type != "chart" {
		t.Fatalf("ui = %+v", result.UI)
	}
}

func TestRecentFailuresGroupsAndClips(t *testing.T) {
	var seen []string
	result := run(t, &seen, "recent_failures", nil)
	if seen[0] != "/api/v1/usage/logs?limit=100&status=error" {
		t.Fatalf("called %v", seen)
	}
	data := result.Data.(map[string]any)
	causes := data["recentFailures"].([]map[string]any)
	if len(causes) != 2 || causes[0]["count"] != 2 || len(causes[1]["message"].(string)) > 130 {
		t.Fatalf("causes = %+v", causes)
	}
	health := data["health"].(map[string]any)
	if health["shortOfCapacity"] != true || len(health["failingConnections"].([]map[string]any)) != 1 {
		t.Fatalf("health = %+v", health)
	}
}
