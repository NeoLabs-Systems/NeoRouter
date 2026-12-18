package routing

import (
	"testing"
	"time"
)

type waitingConcurrencyDefinition struct {
	entered chan struct{}
	release chan struct{}
}

func (p waitingConcurrencyDefinition) DocumentedConcurrency(*Entry) int {
	close(p.entered)
	<-p.release
	return 0
}

func TestLearnedConcurrencyReadCapturesProtectedSnapshot(t *testing.T) {
	definition := waitingConcurrencyDefinition{make(chan struct{}), make(chan struct{})}
	tracker := newConcurrencyTracker(nil, definition)
	now := time.Unix(10, 0)
	model := &Entry{AccountID: "provider"}
	tracker.learned[model.AccountID] = &learnedConcurrency{limit: 2, at: now.UnixMilli(), successes: successesToProbeUp - 1}
	result := make(chan *ConcurrencyLimit, 1)
	go func() { result <- tracker.limitFor(model, now) }()
	<-definition.entered
	inFlight := 2
	tracker.onSuccess(model, &inFlight, now)
	close(definition.release)
	got := <-result
	if got == nil || got.Limit != 2 || got.Source != "learned" {
		t.Fatalf("want learned snapshot taken before provider lookup, got %+v", got)
	}
}
