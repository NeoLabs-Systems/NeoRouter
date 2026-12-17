package routing

import (
	"testing"
	"time"
)

func TestLiveSnapshotDoesNotAliasChangingAttempts(t *testing.T) {
	svc := New(Options{})
	svc.LiveStarted("user", "request", "app", "")
	svc.LiveAttempt("user", "request", "provider", "model")
	before := svc.ReadLive(t.Context(), "user", 0, 0)
	svc.LiveFailed("user", "request", "provider")
	after := svc.ReadLive(t.Context(), "user", 0, 0)
	if got := before.InFlight[0].Attempts[0].State; got != "running" {
		t.Errorf("prior snapshot was rewritten: %s", got)
	}
	if got := after.InFlight[0].Attempts[0].State; got != "failed" {
		t.Errorf("new snapshot did not record failure: %s", got)
	}
	updates := svc.ReadLive(t.Context(), "user", before.Seq, time.Duration(0))
	if len(updates.Events) != 1 || updates.Events[0].Type != "fail" {
		t.Fatalf("event cursor inconsistent with snapshot: %+v", updates)
	}
}
