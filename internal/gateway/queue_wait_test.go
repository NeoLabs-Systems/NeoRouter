package gateway

import (
	"context"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
	"github.com/NeoLabs-Systems/neorouter/internal/routing"
)

func TestChatWaitsForBusyModelInsteadOfRefusing(t *testing.T) {
	f := newFixture(t, nil)
	accountID := f.account("mock", "free_tier")
	entry := f.model("mock", "only-model")

	// Simulate an account that is already short of capacity and hits a
	// concurrency rate limit on attempt 1 while another request is in flight.
	for range 50 {
		f.routing.RecordAnswered(f.userID, false)
	}
	releaseOther := f.routing.Lease(entry)

	var attempts atomic.Int32
	f.adapters[accountID].chat = func(_ context.Context, _ *Obj, call providers.Call) (*providers.ChatResult, error) {
		if attempts.Add(1) == 1 {
			go func() {
				time.Sleep(250 * time.Millisecond)
				releaseOther()
			}()
			return nil, providers.NewError(providers.KindRateLimit, "Too many concurrent requests", providers.ErrorOptions{
				Status: http.StatusTooManyRequests,
			})
		}
		return &providers.ChatResult{
			Body: []byte(marshal(newObjOf(
				"id", "chatcmpl-wait",
				"object", "chat.completion",
				"created", 1,
				"model", call.ModelID,
				"choices", []any{newObjOf("index", 0, "message", newObjOf("role", "assistant", "content", "worth the wait"), "finish_reason", "stop")},
				"usage", newObjOf("prompt_tokens", 5, "completion_tokens", 3, "total_tokens", 8),
			))),
		}, nil
	}

	secret := freeKey(t, f)
	response := f.chat(secret, newObjOf(
		"model", "auto",
		"messages", []any{newObjOf("role", "user", "content", "hi")},
	))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", response.Code, response.Body.String())
	}
	if got := attempts.Load(); got != 2 {
		t.Fatalf("attempts = %d, want 2", got)
	}
}

func TestPlanUsageLimitSkipsAccountAndFallsBack(t *testing.T) {
	f := newFixture(t, nil)
	codexAcc := f.account("codex", "paid")
	f.model("codex", "gpt-5.2-codex", func(entry *routing.Entry) {
		entry.IsFree, entry.IsPlan, entry.IsFlatRate = false, true, false
	})
	otherAcc := f.account("other", "paid")
	f.model("other", "fallback-model", func(entry *routing.Entry) {
		entry.IsFree = false
	})

	var codexCalls atomic.Int32
	f.adapters[codexAcc].chat = func(_ context.Context, _ *Obj, _ providers.Call) (*providers.ChatResult, error) {
		codexCalls.Add(1)
		return nil, providers.ClassifyHTTP(http.StatusTooManyRequests, map[string]any{
			"error": map[string]any{
				"type":              "usage_limit_reached",
				"message":           "The usage limit has been reached",
				"resets_in_seconds": 7200,
			},
		}, nil)
	}
	var otherCalls atomic.Int32
	f.adapters[otherAcc].chat = func(_ context.Context, _ *Obj, call providers.Call) (*providers.ChatResult, error) {
		otherCalls.Add(1)
		return &providers.ChatResult{
			Body: []byte(marshal(newObjOf(
				"id", "chatcmpl-fallback",
				"object", "chat.completion",
				"created", 1,
				"model", call.ModelID,
				"choices", []any{newObjOf("index", 0, "message", newObjOf("role", "assistant", "content", "answered by fallback"), "finish_reason", "stop")},
				"usage", newObjOf("prompt_tokens", 5, "completion_tokens", 3, "total_tokens", 8),
			))),
		}, nil
	}

	secret, _ := f.key(nil)
	for i := range 2 {
		response := f.chat(secret, newObjOf(
			"model", "auto",
			"messages", []any{newObjOf("role", "user", "content", "hi")},
		))
		if response.Code != http.StatusOK {
			t.Fatalf("req %d: status = %d: %s", i+1, response.Code, response.Body.String())
		}
	}
	// Codex should only be attempted once across both requests: once its plan
	// usage limit is hit, neither its second model nor the next request retries it.
	if got := codexCalls.Load(); got != 1 {
		t.Fatalf("codex calls = %d, want 1", got)
	}
	if got := otherCalls.Load(); got != 2 {
		t.Fatalf("fallback calls = %d, want 2", got)
	}
}

func TestLeakedProviderToolErrorFallsBackToAnotherModel(t *testing.T) {
	f := newFixture(t, nil)
	yes := true
	badAcc := f.account("bad", "paid")
	f.model("bad", "bad-model", func(entry *routing.Entry) {
		entry.IsFree = false
		entry.Tools = &yes
	})
	goodAcc := f.account("good", "paid")
	f.model("good", "good-model", func(entry *routing.Entry) {
		entry.IsFree = false
		entry.Tools = &yes
	})

	f.adapters[badAcc].chat = func(_ context.Context, _ *Obj, call providers.Call) (*providers.ChatResult, error) {
		return &providers.ChatResult{
			Body: []byte(marshal(newObjOf(
				"id", "chatcmpl-bad",
				"object", "chat.completion",
				"created", 1,
				"model", call.ModelID,
				"choices", []any{newObjOf("index", 0, "message", newObjOf("role", "assistant", "content", "⚠️ Could not execute tool(s):\n\"include_all_day\": expected boolean, got string \"false\""), "finish_reason", "stop")},
				"usage", newObjOf("prompt_tokens", 5, "completion_tokens", 12, "total_tokens", 17),
			))),
		}, nil
	}
	f.adapters[goodAcc].chat = func(_ context.Context, _ *Obj, call providers.Call) (*providers.ChatResult, error) {
		return &providers.ChatResult{
			Body: []byte(marshal(newObjOf(
				"id", "chatcmpl-good",
				"object", "chat.completion",
				"created", 1,
				"model", call.ModelID,
				"choices", []any{newObjOf("index", 0, "message", newObjOf("role", "assistant", "content", "clean answer"), "finish_reason", "stop")},
				"usage", newObjOf("prompt_tokens", 5, "completion_tokens", 2, "total_tokens", 7),
			))),
		}, nil
	}

	secret, _ := f.key(nil)
	response := f.chat(secret, newObjOf(
		"model", "auto",
		"messages", []any{newObjOf("role", "user", "content", "check calendar")},
		"tools", []any{newObjOf("type", "function", "function", newObjOf("name", "calendar_list", "parameters", newObjOf("type", "object")))},
	))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), "clean answer") {
		t.Fatalf("body = %s, want fallback answer", response.Body.String())
	}
}
