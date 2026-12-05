package routing

import (
	"testing"
	"time"
)

// TestAlwaysTryPreferredSkipsHealth: a group that insists on its preferred
// account still attempts it while it is cooling down or has an open breaker, and
// the sibling takes over the moment that attempt fails.
func TestAlwaysTryPreferredSkipsHealth(t *testing.T) {
	f, makePlan := groupsFixture(t)
	allow := true
	yes := true
	saved := mustSaveGroup(t, f, GroupInput{
		Name: "work", Accounts: []string{"a", "b"},
		PreferredAccount: strPtr("a"), AlwaysTryPreferred: &yes, AllowMetered: &allow,
	})
	now := time.Now()
	if choice := makePlan("pool:work").Next(NextOptions{Now: now}); choice == nil || choice.Entry.AccountID != "a" {
		t.Fatalf("the preferred account is tried first: %v", choice)
	}

	// Poison the preferred model: without the option its health holds it back.
	reason := "rate_limited"
	cooling := now.Add(30 * time.Minute).UnixMilli()
	for _, entry := range makePlan("pool:work").Entries {
		if entry.AccountID == "a" {
			f.svc.stats.recordFailure(entry.Ref, FailureRecord{
				CountsForBreaker: true,
				CooldownUntil:    cooling,
				CooldownReason:   &reason,
			}, now)
		}
	}
	if choice := makePlan("pool:work").Next(NextOptions{Now: now}); choice == nil || choice.Entry.AccountID != "a" {
		t.Fatalf("alwaysTryPreferred must still attempt the preferred account: %v", choice)
	}

	// Negative control: turn the option off and the cooling account is skipped,
	// so the poisoned row - not some other factor - is what decides the pick.
	off := false
	mustSaveGroup(t, f, GroupInput{
		Name: "work", Accounts: []string{"a", "b"},
		PreferredAccount: strPtr("a"), AlwaysTryPreferred: &off, AllowMetered: &allow,
	}, &saved.ID)
	if choice := makePlan("pool:work").Next(NextOptions{Now: now}); choice != nil && choice.Entry.AccountID == "a" {
		t.Fatalf("without alwaysTryPreferred a cooling preferred account is skipped: %v", choice)
	}
}

// The option only applies to the account it names: a cooling fallback is still
// rejected while the preferred account serves.
func TestAlwaysTryPreferredLeavesOtherAccountsToTheirHealth(t *testing.T) {
	f, makePlan := groupsFixture(t)
	allow := true
	yes := true
	mustSaveGroup(t, f, GroupInput{
		Name: "work", Accounts: []string{"a", "b"},
		PreferredAccount: strPtr("a"), AlwaysTryPreferred: &yes, AllowMetered: &allow,
	})
	now := time.Now()
	reason := "rate_limited"
	for _, entry := range makePlan("pool:work").Entries {
		if entry.AccountID == "b" {
			f.svc.stats.recordFailure(entry.Ref, FailureRecord{
				CooldownUntil:  now.Add(30 * time.Minute).UnixMilli(),
				CooldownReason: &reason,
			}, now)
		}
	}
	plan := makePlan("pool:work")
	first := plan.Next(NextOptions{Now: now})
	if first == nil || first.Entry.AccountID != "a" {
		t.Fatalf("first choice = %v, want a", first)
	}
	// a is leased now, so b would be next - but b is cooling and is not the
	// preferred account, so there is nothing left to try.
	release := f.svc.Lease(first.Entry)
	defer release()
	if choice := plan.Next(NextOptions{Now: now}); choice != nil && choice.Entry.AccountID == "b" {
		t.Fatalf("a cooling non-preferred account stays rejected: %v", choice)
	}
}
