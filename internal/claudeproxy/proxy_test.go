package claudeproxy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestClassifyModel(t *testing.T) {
	cfg, err := normalizeConfig(Config{
		GatewayURL:         "http://127.0.0.1:4600",
		APIKey:             "nrt_test_key",
		PassthroughPattern: `^fable$`,
		Models:             []string{"custom-local"},
	})
	if err != nil {
		t.Fatalf("normalizeConfig: %v", err)
	}

	cases := []struct {
		model string
		want  Target
	}{
		{"", TargetAnthropic},
		{"opus", TargetAnthropic},
		{"sonnet", TargetAnthropic},
		{"haiku", TargetAnthropic},
		{"opusplan", TargetAnthropic},
		{"default", TargetAnthropic},
		{"opus[1m]", TargetAnthropic},
		{"claude-opus-4-6", TargetAnthropic},
		{"claude-sonnet-4-6[1m]", TargetAnthropic},
		{"claude-haiku-4-5-20251001", TargetAnthropic},
		{"fable", TargetAnthropic},
		{"auto", TargetNeoRouter},
		{"auto:fast", TargetNeoRouter},
		{"auto-free:best", TargetNeoRouter},
		{"auto-free-pool:fast", TargetNeoRouter},
		{"auto-pool", TargetNeoRouter},
		{"pool:coding", TargetNeoRouter},
		{"qwen-coder", TargetNeoRouter},
		{"gpt-oss", TargetNeoRouter},
		{"deepseek", TargetNeoRouter},
		{"custom-local", TargetNeoRouter},
		{"ollama/qwen-coder", TargetNeoRouter},
		{"openrouter/deepseek/deepseek-r1", TargetNeoRouter},
		{"anthropic/claude-sonnet-4-6", TargetNeoRouter},
	}
	for _, tc := range cases {
		if got := cfg.ClassifyModel(tc.model); got != tc.want {
			t.Errorf("ClassifyModel(%q) = %q, want %q", tc.model, got, tc.want)
		}
	}
}

func TestResolveNeoRouterModel(t *testing.T) {
	catalog := []CatalogModel{
		{ID: "auto", Name: "Auto", Auto: true, KeyDefault: true},
		{ID: "ollama/qwen-coder", Name: "Qwen Coder"},
		{ID: "openrouter/openai/gpt-oss:120b", Name: "GPT OSS"},
		{ID: "deepseek/deepseek-chat", Name: "DeepSeek Chat"},
		{ID: "groq/llama-3.3-70b", Name: "Llama Groq"},
		{ID: "together/llama-3.3-70b", Name: "Llama Together"},
	}

	cases := []struct {
		in   string
		want string
	}{
		{"auto", "auto"},
		{"auto:fast", "auto:fast"},
		{"auto-free-pool:fast", "auto-free-pool:fast"},
		{"auto-pool", "auto-pool"},
		{"pool:dev", "pool:dev"},
		{"ollama/qwen-coder", "ollama/qwen-coder"},
		{"qwen-coder", "ollama/qwen-coder"},
		{"gpt-oss", "openrouter/openai/gpt-oss:120b"},
		{"deepseek", "deepseek/deepseek-chat"},
		// Shared across multiple providers: kept bare so NeoRouter ranks both.
		{"llama-3.3-70b", "llama-3.3-70b"},
		{"unknown-model", "unknown-model"},
	}
	for _, tc := range cases {
		if got := ResolveNeoRouterModel(tc.in, catalog); got != tc.want {
			t.Errorf("ResolveNeoRouterModel(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestPickerOffersPoolAutoTiers(t *testing.T) {
	catalog := []CatalogModel{
		{ID: "auto", Name: "Auto", Auto: true, KeyDefault: true},
		{ID: "auto-free-pool", Name: "Auto (free and pooled)", Auto: true},
		{ID: "auto-pool", Name: "Auto (pooled only)", Auto: true},
		{ID: "auto-free-pool:fast", Name: "Auto (Fast, free and pooled models only)", Auto: true},
	}
	options := SelectPickerOptions(Config{}, catalog)
	got := map[string]bool{}
	for _, option := range options {
		got[option.Model] = true
	}
	for _, want := range []string{"auto", "auto-free-pool", "auto-pool"} {
		if !got[want] {
			t.Errorf("picker missing %q: %+v", want, options)
		}
	}
	if got["auto-free-pool:fast"] {
		t.Errorf("picker included a combinatorial variant: %+v", options)
	}
}

func TestSanitizeForAnthropicPreservesNativeAndCleansForeign(t *testing.T) {
	// Pure Anthropic request stays byte-for-byte identical.
	nativeRaw := []byte(`{"model":"claude-opus-4-6","messages":[{"role":"assistant","content":[{"type":"thinking","thinking":"let me check","signature":"ErUBValidAnthropicSig=="},{"type":"text","text":"done"}]}]}`)
	gotNative, cleaned := SanitizeForAnthropic(nativeRaw)
	if cleaned != 0 || !bytes.Equal(gotNative, nativeRaw) {
		t.Fatalf("native payload was modified: cleaned=%d got=%s", cleaned, gotNative)
	}

	// Mixed session with unsigned thinking, extra fields, and invalid tool_use.id characters.
	mixed := map[string]any{
		"model": "claude-opus-4-6",
		"messages": []any{
			map[string]any{
				"role":              "assistant",
				"reasoning_content": "leaked",
				"content": []any{
					map[string]any{"type": "thinking", "thinking": "unsigned local reasoning", "signature": ""},
					map[string]any{
						"type":                     "tool_use",
						"id":                       "functions.Bash:0",
						"name":                     "Bash",
						"input":                    map[string]any{"command": "ls"},
						"provider_specific_fields": map[string]any{"x": 1},
					},
				},
			},
			map[string]any{
				"role": "user",
				"content": []any{
					map[string]any{
						"type":        "tool_result",
						"tool_use_id": "functions.Bash:0",
						"content":     "ok",
					},
				},
			},
			map[string]any{
				"role": "assistant",
				"content": []any{
					map[string]any{"type": "thinking", "thinking": "interrupted turn"},
				},
			},
		},
	}
	rawMixed, _ := json.Marshal(mixed)
	sanitized, count := SanitizeForAnthropic(rawMixed)
	if count < 5 {
		t.Fatalf("expected >= 5 cleaned items, got %d", count)
	}

	var decoded map[string]any
	if err := json.Unmarshal(sanitized, &decoded); err != nil {
		t.Fatalf("unmarshal sanitized: %v", err)
	}
	msgs := decoded["messages"].([]any)
	first := msgs[0].(map[string]any)
	if _, exists := first["reasoning_content"]; exists {
		t.Error("reasoning_content was not stripped from message")
	}
	firstBlocks := first["content"].([]any)
	if len(firstBlocks) != 1 {
		t.Fatalf("expected unsigned thinking removed, got %d blocks", len(firstBlocks))
	}
	toolUse := firstBlocks[0].(map[string]any)
	if _, exists := toolUse["provider_specific_fields"]; exists {
		t.Error("provider_specific_fields was not stripped")
	}
	remappedID := toolUse["id"].(string)
	if !validAnthropicToolID.MatchString(remappedID) {
		t.Errorf("remapped tool_use.id %q does not match Anthropic pattern", remappedID)
	}

	secondBlocks := msgs[1].(map[string]any)["content"].([]any)
	toolResult := secondBlocks[0].(map[string]any)
	if toolResult["tool_use_id"] != remappedID {
		t.Errorf("tool_result.tool_use_id = %v, want %q", toolResult["tool_use_id"], remappedID)
	}

	// Thinking-only interrupted assistant message receives non-empty fallback text block.
	thirdBlocks := msgs[2].(map[string]any)["content"].([]any)
	if len(thirdBlocks) != 1 || thirdBlocks[0].(map[string]any)["type"] != "text" {
		t.Errorf("thinking-only message content = %+v", thirdBlocks)
	}
}

type recordedCall struct {
	Method  string
	Path    string
	Headers http.Header
	Body    []byte
}

func TestProxyHybridRoutingCredentialIsolationAndStreaming(t *testing.T) {
	const (
		anthropicToken = "sk-ant-oat01-SUBSCRIPTION_SECRET"
		neorouterKey   = "nrt_NEOROUTER_GATEWAY_SECRET"
	)

	var mu sync.Mutex
	var anthropicCalls []recordedCall
	var neorouterCalls []recordedCall

	anthropicSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		anthropicCalls = append(anthropicCalls, recordedCall{
			Method:  r.Method,
			Path:    r.URL.RequestURI(),
			Headers: r.Header.Clone(),
			Body:    body,
		})
		mu.Unlock()

		switch r.URL.Path {
		case "/v1/models":
			writeJSON(w, http.StatusOK, map[string]any{
				"data": []any{
					map[string]any{"type": "model", "id": "claude-opus-4-6", "display_name": "Claude Opus 4.6", "created_at": "2026-01-01T00:00:00Z"},
				},
				"has_more": false,
			})
		case "/v1/messages/count_tokens":
			writeJSON(w, http.StatusOK, map[string]any{"input_tokens": 42})
		case "/v1/messages":
			w.Header().Set("Content-Type", "text/event-stream")
			flusher := w.(http.Flusher)
			fmt.Fprint(w, "event: message_start\ndata: {\"type\":\"message_start\"}\n\n")
			flusher.Flush()
			fmt.Fprint(w, "event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n")
			flusher.Flush()
		case "/api/oauth/profile":
			writeJSON(w, http.StatusOK, map[string]any{"plan": "max"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer anthropicSrv.Close()

	neorouterSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		neorouterCalls = append(neorouterCalls, recordedCall{
			Method:  r.Method,
			Path:    r.URL.RequestURI(),
			Headers: r.Header.Clone(),
			Body:    body,
		})
		mu.Unlock()

		switch r.URL.Path {
		case "/v1/models":
			writeJSON(w, http.StatusOK, map[string]any{
				"object": "list",
				"data": []any{
					map[string]any{
						"id": "auto", "name": "Auto (Balanced)", "owned_by": "neorouter",
						"neorouter": map[string]any{"auto": true, "keyDefault": true},
					},
					map[string]any{
						"id": "ollama/qwen-coder", "name": "Qwen Coder (Ollama)", "owned_by": "ollama",
						"context_length": 32768, "max_output_tokens": 8192, "supports_tools": true,
					},
					map[string]any{
						"id": "deepseek/deepseek-chat", "name": "DeepSeek V3", "owned_by": "deepseek",
						"context_length": 128000, "max_output_tokens": 8192, "supports_tools": true,
					},
				},
			})
		case "/v1/messages/count_tokens":
			writeJSON(w, http.StatusOK, map[string]any{"input_tokens": 19})
		case "/v1/messages":
			w.Header().Set("Content-Type", "text/event-stream")
			flusher := w.(http.Flusher)
			fmt.Fprint(w, "event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"delta\":{\"type\":\"text_delta\",\"text\":\"hi from qwen\"}}\n\n")
			flusher.Flush()
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer neorouterSrv.Close()

	proxy, err := New(Options{
		Config: Config{
			Port:         DefaultPort,
			GatewayURL:   neorouterSrv.URL + "/v1",
			APIKey:       neorouterKey,
			AnthropicURL: anthropicSrv.URL,
		},
		Version: "0.2.2-test",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- proxy.Serve(ctx, listener) }()
	baseURL := "http://" + listener.Addr().String()

	client := &http.Client{Timeout: 5 * time.Second}
	send := func(method, path string, body any, extra map[string]string) (*http.Response, []byte) {
		t.Helper()
		var rdr io.Reader
		if body != nil {
			encoded, err := json.Marshal(body)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			rdr = bytes.NewReader(encoded)
		}
		req, err := http.NewRequest(method, baseURL+path, rdr)
		if err != nil {
			t.Fatalf("new request: %v", err)
		}
		req.Header.Set("Authorization", "Bearer "+anthropicToken)
		req.Header.Set("Cookie", "sessionKey=sk-ant-sid01-SECRET")
		req.Header.Set("Anthropic-Beta", "oauth-2025-04-20,interleaved-thinking-2025-05-14")
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		for k, v := range extra {
			req.Header.Set(k, v)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("do %s %s: %v", method, path, err)
		}
		defer resp.Body.Close()
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("read %s %s: %v", method, path, err)
		}
		return resp, raw
	}

	// 1. GET /v1/models merges Anthropic + NeoRouter + unambiguous short alias "qwen-coder".
	resp, raw := send(http.MethodGet, "/v1/models", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /v1/models = %d: %s", resp.StatusCode, raw)
	}
	var models AnthropicModelList
	if err := json.Unmarshal(raw, &models); err != nil {
		t.Fatalf("decode models: %v", err)
	}
	gotIDs := map[string]bool{}
	for _, m := range models.Data {
		gotIDs[m.ID] = true
	}
	for _, want := range []string{"claude-opus-4-6", "auto", "ollama/qwen-coder", "qwen-coder", "deepseek/deepseek-chat"} {
		if !gotIDs[want] {
			t.Errorf("/v1/models missing %q: %+v", want, models.Data)
		}
	}

	// 2. Turn 1 on short NeoRouter alias "qwen-coder" -> rewritten to "ollama/qwen-coder",
	//    streamed back, with Anthropic OAuth & Cookie completely stripped.
	resp, raw = send(http.MethodPost, "/v1/messages", map[string]any{
		"model":    "qwen-coder",
		"stream":   true,
		"messages": []any{map[string]any{"role": "user", "content": "write code"}},
	}, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), "hi from qwen") {
		t.Fatalf("NeoRouter /v1/messages = %d: %s", resp.StatusCode, raw)
	}

	// 3. Token counting on NeoRouter model "deepseek" -> routes to NeoRouter.
	resp, raw = send(http.MethodPost, "/v1/messages/count_tokens", map[string]any{
		"model":    "deepseek",
		"messages": []any{map[string]any{"role": "user", "content": "count me"}},
	}, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"input_tokens":19`) {
		t.Fatalf("NeoRouter count_tokens = %d: %s", resp.StatusCode, raw)
	}

	// 4. Message Threads rejected on NeoRouter model so Claude Code sends full history.
	resp, raw = send(http.MethodPost, "/v1/messages", map[string]any{
		"model":    "qwen-coder",
		"thread":   map[string]any{"type": "continuation"},
		"messages": []any{map[string]any{"role": "user", "content": "delta"}},
	}, nil)
	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(string(raw), "thread_unsupported_request") {
		t.Fatalf("thread guardrail = %d: %s", resp.StatusCode, raw)
	}

	// 5. Turn 2 switching back to native Claude ("claude-opus-4-6") with unsigned
	//    thinking from Turn 1 -> sanitized and routed to Anthropic with user's OAuth.
	resp, raw = send(http.MethodPost, "/v1/messages", map[string]any{
		"model":  "claude-opus-4-6",
		"stream": true,
		"messages": []any{
			map[string]any{"role": "user", "content": "write code"},
			map[string]any{
				"role": "assistant",
				"content": []any{
					map[string]any{"type": "thinking", "thinking": "qwen thoughts", "signature": ""},
					map[string]any{"type": "text", "text": "here is code"},
				},
			},
			map[string]any{"role": "user", "content": "review it"},
		},
	}, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), "message_start") {
		t.Fatalf("Anthropic /v1/messages = %d: %s", resp.StatusCode, raw)
	}

	// 6. Non-messages Claude Code endpoint (/api/oauth/profile) passes straight to Anthropic.
	resp, raw = send(http.MethodGet, "/api/oauth/profile", nil, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"plan":"max"`) {
		t.Fatalf("Anthropic passthrough = %d: %s", resp.StatusCode, raw)
	}

	// 7. Browser / DNS-rebinding requests are rejected with 403.
	resp, _ = send(http.MethodGet, "/v1/models", nil, map[string]string{"Origin": "https://evil.example"})
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("Origin request status = %d, want 403", resp.StatusCode)
	}
	resp, _ = send(http.MethodGet, "/health", nil, map[string]string{"Sec-Fetch-Site": "cross-site"})
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("Sec-Fetch request status = %d, want 403", resp.StatusCode)
	}

	// 8. Verify strict credential isolation across every recorded upstream call.
	mu.Lock()
	nrSnapshot := append([]recordedCall(nil), neorouterCalls...)
	anSnapshot := append([]recordedCall(nil), anthropicCalls...)
	mu.Unlock()

	if len(nrSnapshot) != 3 { // /v1/models, /v1/messages, /v1/messages/count_tokens
		t.Fatalf("NeoRouter call count = %d, want 3", len(nrSnapshot))
	}
	for _, call := range nrSnapshot {
		for k, vals := range call.Headers {
			joined := strings.Join(vals, " ")
			if strings.Contains(joined, anthropicToken) || strings.Contains(joined, "sk-ant-") || strings.Contains(joined, "oauth-") {
				t.Fatalf("Anthropic credential leaked to NeoRouter on %s header %s: %q", call.Path, k, joined)
			}
		}
		if got := call.Headers.Get("Authorization"); got != "Bearer "+neorouterKey {
			t.Errorf("NeoRouter %s Authorization = %q, want Bearer key", call.Path, got)
		}
	}
	// Check model rewrite on the NeoRouter /v1/messages call.
	if !strings.Contains(string(nrSnapshot[1].Body), `"model":"ollama/qwen-coder"`) {
		t.Errorf("NeoRouter /v1/messages body did not rewrite short alias: %s", nrSnapshot[1].Body)
	}

	for _, call := range anSnapshot {
		for k, vals := range call.Headers {
			joined := strings.Join(vals, " ")
			if strings.Contains(joined, neorouterKey) {
				t.Fatalf("NeoRouter key leaked to Anthropic on %s header %s", call.Path, k)
			}
		}
		if got := call.Headers.Get("Authorization"); got != "Bearer "+anthropicToken {
			t.Errorf("Anthropic %s Authorization = %q, want subscription token", call.Path, got)
		}
		if call.Path == "/v1/messages" && strings.Contains(string(call.Body), "qwen thoughts") {
			t.Errorf("unsigned thinking leaked to Anthropic: %s", call.Body)
		}
	}

	// 9. /health exposes counters and zero secrets.
	resp, raw = send(http.MethodGet, "/health", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("/health = %d: %s", resp.StatusCode, raw)
	}
	if strings.Contains(string(raw), anthropicToken) || strings.Contains(string(raw), neorouterKey) {
		t.Fatalf("/health leaked secret: %s", raw)
	}
	var health HealthSnapshot
	if err := json.Unmarshal(raw, &health); err != nil {
		t.Fatalf("decode health: %v", err)
	}
	if health.AnthropicRequests != 2 || health.NeoRouterRequests != 2 || health.SanitizedRequests != 1 {
		t.Errorf("health counters = %+v", health)
	}

	cancel()
	if err := <-done; err != nil {
		t.Fatalf("Serve shutdown: %v", err)
	}
}

func TestSettingsApplyReconcileAndRemove(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o700); err != nil {
		t.Fatal(err)
	}
	initial := `{
  "alwaysThinkingEnabled": true,
  "env": {
    "ANTHROPIC_AUTH_TOKEN": "nrt_old_direct_key",
    "CUSTOM_VAR": "keep"
  },
  "modelPicker": {
    "options": [
      {"model": "my-custom", "label": "My Custom", "description": "user row", "behavesAs": "opus"},
      {"model": "stale-neorouter", "label": "Stale", "description": "via NeoRouter", "behavesAs": "sonnet"}
    ]
  }
}
`
	if err := os.WriteFile(settingsPath, []byte(initial), 0o640); err != nil {
		t.Fatal(err)
	}

	res, err := ApplySettings(settingsPath, SettingsOptions{
		ProxyURL:      "http://127.0.0.1:4601",
		SubagentModel: "auto:fast",
		Picker: []PickerOption{
			{Model: "auto", Label: "Auto · NeoRouter"},
			{Model: "ollama/qwen-coder", Label: "Qwen Coder · NeoRouter"},
		},
	})
	if err != nil {
		t.Fatalf("ApplySettings: %v", err)
	}
	if !res.Changed || !res.ClearedRouter || res.PickerAdded != 2 || res.PickerRemoved != 1 {
		t.Fatalf("unexpected SettingsResult: %+v", res)
	}

	st, err := os.Stat(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0o640 {
		t.Errorf("permissions = %o, want 0640 preserved", st.Mode().Perm())
	}

	configured, count := InspectSettings(settingsPath, "http://127.0.0.1:4601")
	if !configured || count != 2 {
		t.Errorf("InspectSettings = (%v, %d), want (true, 2)", configured, count)
	}

	raw, _ := os.ReadFile(settingsPath)
	var parsed map[string]any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed["alwaysThinkingEnabled"] != true {
		t.Error("alwaysThinkingEnabled was lost")
	}
	envMap := parsed["env"].(map[string]any)
	if envMap["ANTHROPIC_BASE_URL"] != "http://127.0.0.1:4601" {
		t.Errorf("ANTHROPIC_BASE_URL = %v", envMap["ANTHROPIC_BASE_URL"])
	}
	if _, hasOldToken := envMap["ANTHROPIC_AUTH_TOKEN"]; hasOldToken {
		t.Error("stale nrt_ ANTHROPIC_AUTH_TOKEN was not cleared")
	}
	if envMap["CUSTOM_VAR"] != "keep" || envMap["CLAUDE_CODE_SUBAGENT_MODEL"] != "auto:fast" {
		t.Errorf("env = %+v", envMap)
	}

	// Uninstall removes NeoRouter URL and managed picker rows while preserving user rows.
	removed, err := RemoveSettings(settingsPath, "http://127.0.0.1:4601")
	if err != nil || !removed {
		t.Fatalf("RemoveSettings = (%v, %v)", removed, err)
	}
	configured, count = InspectSettings(settingsPath, "http://127.0.0.1:4601")
	if configured || count != 0 {
		t.Errorf("InspectSettings after remove = (%v, %d)", configured, count)
	}
	rawAfter, _ := os.ReadFile(settingsPath)
	if !strings.Contains(string(rawAfter), "my-custom") || strings.Contains(string(rawAfter), "ollama/qwen-coder") {
		t.Errorf("after RemoveSettings:\n%s", rawAfter)
	}
}

func TestConfigSaveLoadAndReload(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, "claude-proxy.env")

	initial := Config{
		Port:          4611,
		GatewayURL:    "https://router.example.com/v1/",
		APIKey:        "nrt_abc123",
		Models:        []string{"auto", "qwen-coder"},
		SubagentModel: "auto:fast",
	}
	if err := Save(envPath, initial); err != nil {
		t.Fatalf("Save: %v", err)
	}
	info, err := os.Stat(envPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("env file mode = %o, want 0600", info.Mode().Perm())
	}

	loaded, err := Load(envPath, func(string) string { return "" })
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.Port != 4611 || loaded.GatewayURL != "https://router.example.com" || loaded.APIKey != "nrt_abc123" {
		t.Fatalf("loaded = %+v", loaded)
	}

	proxy, err := New(Options{
		Config:     loaded,
		ConfigFile: envPath,
		Getenv:     func(string) string { return "" },
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	updated := loaded
	updated.GatewayURL = "https://router2.example.com"
	if err := Save(envPath, updated); err != nil {
		t.Fatal(err)
	}
	if err := proxy.Reload(); err != nil {
		t.Fatalf("Reload: %v", err)
	}
	if got := proxy.Config().GatewayURL; got != "https://router2.example.com" {
		t.Errorf("reloaded GatewayURL = %q", got)
	}
}
