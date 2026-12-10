package privacy

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/kit"
)

const stored = `{"settings":{"privacy":{"enabled":false,"modes":{"email":"restore","card":"hide"},"customTerms":[],"allowTerms":[],"ai":{"enabled":false}},
"compression":{"level":"off","engines":{},"minTokens":2000,"targetTokens":null,"keepRecent":6}}}`

func fake(t *testing.T, put *map[string]any) context.Context {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/processing/settings", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, stored) })
	mux.HandleFunc("PUT /api/v1/processing/settings", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(put)
		out, _ := json.Marshal(map[string]any{"settings": *put})
		w.Write(out)
	})
	mux.HandleFunc("GET /api/v1/processing/stats", func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, `{"days":30,"requests":120,"protectedRequests":40,"redacted":55,"compressedRequests":30,"savedTokens":48000}`)
	})
	return kit.With(context.Background(), mux, httptest.NewRequest(http.MethodGet, "/", nil))
}

func tool(t *testing.T, name string) *agent.Tool {
	r := agent.NewRegistry()
	Register(r)
	tl, ok := r.Tool(name)
	if !ok {
		t.Fatalf("no tool %s", name)
	}
	return tl
}

func TestReadAndStats(t *testing.T) {
	var put map[string]any
	ctx := fake(t, &put)
	res, err := tool(t, "get_privacy_settings").Run(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	data := res.Data.(map[string]any)
	if data["privacyEnabled"] != false || data["compressionLevel"] != "off" || len(res.UI) != 2 {
		t.Fatalf("data = %v ui = %v", data, res.UI)
	}
	res, err = tool(t, "privacy_stats").Run(ctx, nil)
	if err != nil || res.UI[0].Type != "stats" || res.UI[0].Stats[3].Value != "48.0k" {
		t.Fatalf("stats = %+v, %v", res, err)
	}
}

func TestUpdateMergesIntoTheStoredSettings(t *testing.T) {
	var put map[string]any
	ctx := fake(t, &put)
	args := map[string]any{"privacyEnabled": true, "modes": map[string]any{"person": "HIDE"}, "compressionLevel": "balanced", "targetTokens": nil}
	tl := tool(t, "update_privacy_settings")
	if !tl.Write {
		t.Fatal("update must wait for approval")
	}
	rows := tl.Confirm(args)
	if len(rows.Rows) != 4 || rows.Rows[1].Value != "person: HIDE" {
		t.Fatalf("confirm = %+v", rows)
	}
	if _, err := tl.Run(ctx, args); err != nil {
		t.Fatal(err)
	}
	privacy := put["privacy"].(map[string]any)
	modes := privacy["modes"].(map[string]any)
	compression := put["compression"].(map[string]any)
	if privacy["enabled"] != true || modes["person"] != "hide" || modes["card"] != "hide" || modes["email"] != "restore" {
		t.Fatalf("privacy = %v", privacy)
	}
	if compression["level"] != "balanced" || compression["keepRecent"] != float64(6) || compression["minTokens"] != float64(2000) {
		t.Fatalf("compression = %v", compression)
	}
}
