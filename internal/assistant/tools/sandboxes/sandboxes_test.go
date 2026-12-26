package sandboxes

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/kit"
)

const overviewJSON = `{"next":{"accountId":"a1","label":"Daytona","isFree":true,"reason":"one-time free credit"},
"providers":[
 {"accountId":"a1","label":"Daytona","isFree":true,"eligible":true,"activeCount":1,"allowance":{"metric":"credit_usd","total":200,"remaining":50,"source":"provider","resetsAt":null}},
 {"accountId":"a2","label":"Freestyle","isFree":true,"eligible":true,"activeCount":0,"allowance":{"metric":"vcpu_hours","total":200,"remaining":184.55,"source":"estimate","resetsAt":1798761600000}},
 {"accountId":"a3","label":"Boat","isFree":false,"eligible":true,"activeCount":0,"allowance":{"metric":"credit_usd","total":0,"remaining":6,"source":"provider"}}],
"running":[{"id":"sbx_1","status":"running","provider":"daytona","provider_label":"Daytona","key_name":"Agent","accrued_cost_usd":0.5,"created_at":1000,"idle_expires_at":2000}],
"rules":{"autoStopMode":"smart","maxConcurrent":3}}`

func run(t *testing.T, name string, args map[string]any, api http.HandlerFunc) (agent.Result, error) {
	t.Helper()
	registry := agent.NewRegistry()
	Register(registry)
	tool, ok := registry.Tool(name)
	if !ok {
		t.Fatalf("no tool %s", name)
	}
	return tool.Run(kit.With(context.Background(), api, httptest.NewRequest(http.MethodGet, "/", nil)), args)
}

func TestListShowsWhatIsLeftAndWhoSaysSo(t *testing.T) {
	result, err := run(t, "list_sandboxes", nil, func(w http.ResponseWriter, r *http.Request) {
		if r.Method+" "+r.URL.Path != "GET /api/v1/sandboxes/overview" {
			t.Errorf("called %s %s", r.Method, r.URL.Path)
		}
		_, _ = io.WriteString(w, overviewJSON)
	})
	if err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"Daytona", "$50.00 / $200.00", "from the provider", "1"},
		{"Freestyle", "184.6 / 200 vCPU-h", "estimate", "0"},
		{"Boat", "$6.00", "from the provider", "0"},
	}
	if got := result.UI[0].Rows; !reflect.DeepEqual(got, want) {
		t.Fatalf("providers = %q, want %q", got, want)
	}
	if got := result.UI[1].Rows[0]; got[0] != "sbx_1" || got[2] != "Agent" || result.Summary != "1 running" {
		t.Fatalf("running = %q, %s", got, result.Summary)
	}
	data, _ := json.Marshal(result.Data)
	for _, part := range []string{`"source":"estimate"`, `"source":"provider"`, `"resetsAt":"2027-01-01T00:00:00Z"`} {
		if !strings.Contains(string(data), part) {
			t.Errorf("the model does not see %s in %s", part, data)
		}
	}
}

func TestStopAndRulesCallTheAPI(t *testing.T) {
	var call string
	api := func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		call = r.Method + " " + r.URL.Path + " " + string(body)
		_, _ = io.WriteString(w, `{"sandbox":{"id":"sbx_1","status":"stopped","error":"upstream down"},"rules":{"maxConcurrent":5}}`)
	}
	result, err := run(t, "stop_sandbox", map[string]any{"sandbox": "sbx_1"}, api)
	if err != nil || call != "DELETE /api/v1/sandboxes/sbx_1 " || result.Summary != "Stopped sbx_1" {
		t.Fatalf("stop: %q, %+v, %v", call, result, err)
	}
	if kit.Str(kit.Obj(result.Data), "note") == "" {
		t.Fatal("a failed deletion at the provider goes unmentioned")
	}
	if _, err := run(t, "update_sandbox_rules", map[string]any{"maxConcurrent": 5.0, "other": 1.0}, api); err != nil || call != `PATCH /api/v1/sandboxes/settings {"maxConcurrent":5}` {
		t.Fatalf("rules: %q, %v", call, err)
	}
}

func TestSwitchedOffSaysWhereToTurnItOn(t *testing.T) {
	_, err := run(t, "list_sandboxes", nil, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, `{"error":{"code":"EXTENSION_OFF","message":"Sandboxes is not switched on."}}`)
	})
	if err == nil || !strings.Contains(err.Error(), "Extensions") {
		t.Fatalf("err = %v", err)
	}
}
