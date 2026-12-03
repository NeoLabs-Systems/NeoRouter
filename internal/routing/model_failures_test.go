package routing

import (
	"testing"
	"time"
)

// Two connections of one provider serving the same model.
func sameModelTwice(f *fixture) (*Entry, *Entry, *Entry) {
	google := func(e *Entry) { e.ProviderKey = "google"; e.DefinitionID = "google" }
	first := f.entry("gemini-flash", "google-1", google)
	second := f.entry("gemini-flash", "google-2", google)
	other := f.entry("other-model", "other")
	return first, second, other
}

func TestAModelThatFailedIsNotRetriedThroughAnotherConnection(t *testing.T) {
	for _, kind := range []Kind{KindBadRequest, KindServer, KindTimeout} {
		f := newFixture(t)
		now := testNow()
		first, second, other := sameModelTwice(f)
		plan := mustPlan(t, f.svc, PlanOptions{
			UserID: "u", Key: testKey("balanced"), Request: planRequest("hi"), RequestedModel: "auto",
			InputTokens: 10, Random: func() float64 { return 0 }, Now: now,
		})
		plan.NoteFailure(first, kind)
		ctx := plan.Context()
		if got := f.svc.Rejection(second, ctx, now); got != "model_failing" {
			t.Fatalf("%s: same model on another connection = %q, want model_failing", kind, got)
		}
		if got := f.svc.Rejection(other, ctx, now); got != "" {
			t.Fatalf("%s: another model = %q, want usable", kind, got)
		}
	}
	// Limits belong to one connection: the model stays usable elsewhere.
	f := newFixture(t)
	now := testNow()
	first, second, _ := sameModelTwice(f)
	plan := mustPlan(t, f.svc, PlanOptions{
		UserID: "u", Key: testKey("balanced"), Request: planRequest("hi"), RequestedModel: "auto",
		InputTokens: 10, Random: func() float64 { return 0 }, Now: now,
	})
	plan.NoteFailure(first, KindRateLimit)
	if got := f.svc.Rejection(second, plan.Context(), now); got != "" {
		t.Fatalf("rate limit on one connection rejected the other: %q", got)
	}
}

func TestAnOverloadedModelIsParkedOnEveryConnectionForAWhile(t *testing.T) {
	f := newFixture(t)
	now := testNow()
	first, second, other := sameModelTwice(f)
	f.svc.OnFailure(first, Failure{Kind: KindServer, Message: "This model is currently experiencing high demand. Please try again later."}, FailureOptions{Now: now})
	plan := mustPlan(t, f.svc, PlanOptions{
		UserID: "u", Key: testKey("balanced"), Request: planRequest("hi"), RequestedModel: "auto",
		InputTokens: 10, Random: func() float64 { return 0 }, Now: now,
	})
	if got := f.svc.Rejection(second, plan.Context(), now); got != "model_overloaded" {
		t.Fatalf("other connection during overload = %q, want model_overloaded", got)
	}
	if got := f.svc.Rejection(other, plan.Context(), now); got != "" {
		t.Fatalf("another model during overload = %q", got)
	}
	// Still a last resort, and free again after the pause.
	plan.LastResort = true
	if got := f.svc.Rejection(second, plan.Context(), now); got == "model_overloaded" {
		t.Fatalf("an overloaded model must stay available as a last resort")
	}
	plan.LastResort = false
	later := now.Add(time.Duration(overloadPauseMs+1) * time.Millisecond)
	if until := f.svc.overloadedUntil(second, later); until != 0 {
		t.Fatalf("still parked after the pause")
	}
	// An ordinary server error does not park the model for other requests.
	f2 := newFixture(t)
	a, b, _ := sameModelTwice(f2)
	f2.svc.OnFailure(a, Failure{Kind: KindServer, Message: "internal error"}, FailureOptions{Now: now})
	if until := f2.svc.overloadedUntil(b, now); until != 0 {
		t.Fatalf("a plain server error parked the model")
	}
}

func TestTheRequestedModelIsStillTriedOnEveryConnection(t *testing.T) {
	f := newFixture(t)
	now := testNow()
	first, second, _ := sameModelTwice(f)
	plan := mustPlan(t, f.svc, PlanOptions{
		UserID: "u", Key: testKey("balanced"), Request: planRequest("hi"), RequestedModel: second.ID,
		InputTokens: 10, Random: func() float64 { return 0 }, Now: now,
	})
	plan.NoteFailure(first, KindServer)
	if got := f.svc.Rejection(second, plan.Context(), now); got != "" {
		t.Fatalf("the model the client asked for = %q, want usable", got)
	}
}
