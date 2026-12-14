package catalog

import (
	"context"
	"testing"
	"time"
)

// A recompute waiting for a read connection must not hold the metadata lock:
// requests that hold a connection and then read metadata would otherwise
// deadlock with it, and every later request would hang.
func TestRecomputeCanonicalWaitsForConnectionWithoutHoldingLock(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	env.db.R.SetMaxOpenConns(1)
	held, err := env.db.R.Conn(ctx)
	if err != nil {
		t.Fatalf("take the only read connection: %v", err)
	}

	recomputed := make(chan error, 1)
	go func() { recomputed <- env.svc.Metadata.RecomputeCanonical(ctx, "some-model") }()
	time.Sleep(100 * time.Millisecond) // let the recompute block on the pool

	locked := make(chan struct{})
	go func() {
		env.svc.Metadata.withView(func(*metadataView) {})
		close(locked)
	}()
	select {
	case <-locked:
	case <-time.After(2 * time.Second):
		held.Close()
		t.Fatal("the metadata lock is held while the recompute waits for a connection")
	}

	held.Close()
	select {
	case err := <-recomputed:
		if err != nil {
			t.Fatalf("recompute: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("recompute did not finish once a connection was free")
	}
}
