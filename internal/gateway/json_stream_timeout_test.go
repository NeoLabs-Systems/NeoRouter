package gateway

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
	"github.com/NeoLabs-Systems/neorouter/internal/routing"
)

func TestUncommittedJSONStreamStillHasAttemptDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		drained := make(chan struct{})
		provider := &fakeAdapter{stream: func(ctx context.Context, _ *Obj, _ providers.Call, yield func(*Obj) bool) error {
			defer close(drained)
			if yield(BuildChunk("fixture", "fixture", 1, newObjOf("content", "{"), nil, nil)) {
				<-ctx.Done()
			}
			return nil
		}}
		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
		defer cancel()
		start := time.Now()
		_, err := runAttempt(ctx, &routing.Entry{ModelID: "fixture"}, provider, jsonRequest("fixture", true), true, 5*time.Second, "", nil)
		failure := providers.AsProviderError(err)
		if failure == nil || failure.Kind != providers.KindTimeout {
			t.Fatalf("got %v, want upstream timeout", err)
		}
		if elapsed := time.Since(start); elapsed != 5*time.Second {
			t.Fatalf("late termination at %v", elapsed)
		}
		<-drained
	})
}
