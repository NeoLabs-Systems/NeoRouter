package gateway

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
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
