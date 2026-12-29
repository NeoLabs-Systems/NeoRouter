package routing

// Groups: what a name routes over.

import (
	"strings"
	"testing"
)

// TestGroupContainsIsAUnionOfAccountsAndModelPatterns pins groups.contains: an
// account includes every model it serves, and a model pattern includes models
// across accounts, so membership is the union of the two.
func TestGroupContainsIsAUnionOfAccountsAndModelPatterns(t *testing.T) {
	f := newFixture(t)
	own := f.entry("own", "a")
	other := f.entry("other", "b")
	group := &Group{Name: "work", Accounts: []string{"a"}, Models: []string{"b/*"}}
	if !f.svc.Contains(group, own) {
		t.Errorf("%s is not in the group by its account", own.ID)
	}
	if !f.svc.Contains(group, other) {
		t.Errorf("%s is not in the group by its model pattern", other.ID)
	}
	stranger := f.entry("stranger", "c")
	if f.svc.Contains(group, stranger) {
		t.Errorf("%s is in the group", stranger.ID)
	}
	if f.svc.Contains(group, nil) || f.svc.Contains(nil, own) {
		t.Error("a missing group or model counts as a member")
	}
}

func TestGroupContainsAutoTiers(t *testing.T) {
	f := newFixture(t)
	ownFree := f.entry("own-free", "own", func(e *Entry) { e.IsFree = true })
	ownPlan := f.entry("own-plan", "own", func(e *Entry) { e.IsPlan = true; e.IsFree = false })
	ownPaid := f.entry("own-paid", "own", func(e *Entry) { e.IsFree = false; e.IsPlan = false })
	pooled := f.entry("shared", "peer", func(e *Entry) { e.DefinitionID = peerDefinition; e.IsFree = true })
	cases := []struct {
		name   string
		models []string
		want   map[*Entry]bool
	}{
		{"auto-free", []string{"auto-free"}, map[*Entry]bool{ownFree: true, ownPlan: false, ownPaid: false, pooled: false}},
		{"auto-free-pool", []string{"auto-free-pool"}, map[*Entry]bool{ownFree: true, ownPlan: false, ownPaid: false, pooled: true}},
		{"auto-pool", []string{"auto-pool"}, map[*Entry]bool{ownFree: false, ownPlan: false, ownPaid: false, pooled: true}},
		{"auto-plan", []string{"auto-plan"}, map[*Entry]bool{ownFree: false, ownPlan: true, ownPaid: false, pooled: false}},
		{"auto-paid", []string{"auto-paid"}, map[*Entry]bool{ownFree: false, ownPlan: false, ownPaid: true, pooled: false}},
		{"auto", []string{"auto"}, map[*Entry]bool{ownFree: true, ownPlan: true, ownPaid: true, pooled: true}},
		{"auto:fast", []string{"auto:fast"}, map[*Entry]bool{ownFree: true, ownPlan: true, ownPaid: true, pooled: true}},
	}
	for _, testCase := range cases {
		group := &Group{Name: "g", Models: testCase.models}
		for entry, want := range testCase.want {
			if got := f.svc.Contains(group, entry); got != want {
				t.Errorf("%s: Contains(%s) = %v, want %v", testCase.name, entry.ID, got, want)
			}
		}
	}
}

func TestGroupAutoMembersSetStyle(t *testing.T) {
	f := newFixture(t)
	group, err := f.svc.SaveGroup("u", GroupInput{Name: "fast-free", Models: []string{"auto-free:fast"}}, nil)
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if group.Profile != nil || groupProfileRef(group) != "fast" {
		t.Fatalf("stored %v, routes with %q; want nothing stored and fast", group.Profile, groupProfileRef(group))
	}
	group, err = f.svc.SaveGroup("u", GroupInput{Name: "fast-all", Models: []string{"auto:fast"}}, nil)
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if group.Profile != nil || groupProfileRef(group) != "fast" {
		t.Fatalf("stored %v, routes with %q; want nothing stored and fast", group.Profile, groupProfileRef(group))
	}
	swapped, err := f.svc.SaveGroup("u", GroupInput{Name: "fast-all", Models: []string{"auto:smart"}, Profile: group.Profile}, &group.ID)
	if err != nil {
		t.Fatalf("swap: %v", err)
	}
	if got := groupProfileRef(swapped); got != "smart" {
		t.Fatalf("after swapping the member, routes with %q, want smart", got)
	}
	group, err = f.svc.SaveGroup("u", GroupInput{Name: "explicit", Models: []string{"auto-free:fast"}, Profile: strPtr("smart")}, nil)
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if group.Profile == nil || *group.Profile != "smart" {
		t.Fatalf("profile = %v, want smart", group.Profile)
	}
	if _, err := f.svc.SaveGroup("u", GroupInput{Name: "conflict", Models: []string{"auto-free:fast", "auto-paid:smart"}}, nil); err == nil || httpCode(err) != 400 {
		t.Fatalf("conflicting auto styles: %v", err)
	}
	if _, err := f.svc.SaveGroup("u", GroupInput{Name: "unknown", Models: []string{"auto:missing"}}, nil); err == nil || httpCode(err) != 400 || !strings.Contains(err.Error(), "Unknown routing profile") {
		t.Fatalf("unknown auto style: %v", err)
	}
}

func TestGroupAutoMembersRoute(t *testing.T) {
	f := newFixture(t)
	ownFree := f.entry("own-free", "own", func(e *Entry) { e.IsFree = true })
	ownPlan := f.entry("own-plan", "own", func(e *Entry) { e.IsPlan = true; e.IsFree = false })
	ownPaid := f.entry("own-paid", "own", func(e *Entry) { e.IsFree = false; e.IsPlan = false })
	pooled := f.entry("shared", "peer", func(e *Entry) { e.DefinitionID = peerDefinition; e.IsFree = true })
	group, err := f.svc.SaveGroup("u", GroupInput{Name: "free-pool", Models: []string{"auto-free-pool"}}, nil)
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	key := testKey("balanced")
	key.PoolAccess = "pool"
	now := testNow()
	plan := mustPlan(t, f.svc, PlanOptions{
		UserID: "u", Key: key, Request: planRequest("hi"), RequestedModel: "pool:" + group.Name,
		InputTokens: 10, Random: fixedRandom, Now: now,
	})
	ranked := plan.Rank(RankOptions{IncludeRejected: true, Sample: false, Now: now})
	byRef := map[int64]*Candidate{}
	for _, item := range ranked {
		byRef[item.Entry.Ref] = item
	}
	if byRef[ownFree.Ref].Rejected != "" || byRef[pooled.Ref].Rejected != "" {
		t.Errorf("free/pool rejected: %q / %q", byRef[ownFree.Ref].Rejected, byRef[pooled.Ref].Rejected)
	}
	if byRef[ownPlan.Ref].Rejected != "outside_routing_group" || byRef[ownPaid.Ref].Rejected != "outside_routing_group" {
		t.Errorf("plan/paid rejected: %q / %q", byRef[ownPlan.Ref].Rejected, byRef[ownPaid.Ref].Rejected)
	}
	fastGroup, err := f.svc.SaveGroup("u", GroupInput{Name: "fast-free", Models: []string{"auto-free:fast"}}, nil)
	if err != nil {
		t.Fatalf("save fast: %v", err)
	}
	fastPlan := mustPlan(t, f.svc, PlanOptions{
		UserID: "u", Key: key, Request: planRequest("hi"), RequestedModel: "pool:" + fastGroup.Name,
		InputTokens: 10, Random: fixedRandom, Now: now,
	})
	if fastPlan.Profile == nil || fastPlan.Profile.ID != "fast" {
		t.Fatalf("profile = %v, want fast", fastPlan.Profile)
	}
}

func TestGroupAutoProfileRef(t *testing.T) {
	if got := groupProfileRef(&Group{Models: []string{"groq/*", "auto-free:fast"}}); got != "fast" {
		t.Fatalf("profile = %q, want fast", got)
	}
	if got := groupProfileRef(&Group{Models: []string{"auto-free", "auto-pool"}}); got != "" {
		t.Fatalf("profile = %q, want empty", got)
	}
}
