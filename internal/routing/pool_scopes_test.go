package routing

import (
	"testing"
)

// poolScopeFixture has one model of each source: own free, own plan, own paid
// and a pool partner's shared model.
func poolScopeFixture(t *testing.T) (*fixture, map[string]*Entry) {
	t.Helper()
	f := newFixture(t)
	entries := map[string]*Entry{
		"free": f.entry("own-free", "own", func(e *Entry) { e.IsFree = true }),
		"plan": f.entry("own-plan", "own", func(e *Entry) { e.IsPlan = true; e.IsFree = false }),
		"paid": f.entry("own-paid", "own", func(e *Entry) { e.IsFree = false; e.IsPlan = false }),
		"pool": f.entry("shared", "peer", func(e *Entry) { e.DefinitionID = peerDefinition; e.IsFree = true }),
	}
	return f, entries
}

func rankedByRef(t *testing.T, f *fixture, key RouterKey, requested string, keepPrivate bool) map[int64]*Candidate {
	t.Helper()
	now := testNow()
	plan := mustPlan(t, f.svc, PlanOptions{
		UserID: "u", Key: key, Request: planRequest("hi"), RequestedModel: requested,
		InputTokens: 10, Random: fixedRandom, Now: now, KeepPrivate: keepPrivate,
	})
	ranked := plan.Rank(RankOptions{IncludeRejected: true, Sample: false, Now: now})
	out := map[int64]*Candidate{}
	for _, item := range ranked {
		out[item.Entry.Ref] = item
	}
	return out
}

func TestAutoScopesSelectFreeAndPooledModels(t *testing.T) {
	f, entries := poolScopeFixture(t)
	key := testKey("balanced")
	key.PoolAccess = "pool"
	cases := []struct {
		scope   string
		allowed []string
	}{
		{"auto-free", []string{"free"}},
		{"auto-free-pool", []string{"free", "pool"}},
		{"auto-pool", []string{"pool"}},
		{"auto-plan", []string{"plan"}},
		{"auto-paid", []string{"paid"}},
		{"auto", []string{"free", "plan", "paid", "pool"}},
	}
	for _, testCase := range cases {
		ranked := rankedByRef(t, f, key, testCase.scope, false)
		allowed := map[string]bool{}
		for _, name := range testCase.allowed {
			allowed[name] = true
		}
		for name, entry := range entries {
			item := ranked[entry.Ref]
			if item == nil {
				t.Fatalf("%s: %s missing from ranking", testCase.scope, name)
			}
			if allowed[name] {
				if item.Rejected != "" {
					t.Errorf("%s: %s rejected with %q", testCase.scope, name, item.Rejected)
				}
				continue
			}
			if item.Rejected != "other_kind" {
				t.Errorf("%s: %s rejected with %q, want other_kind", testCase.scope, name, item.Rejected)
			}
		}
	}
}

func TestAutoFreePoolRespectsPoolAccessAndPrivacy(t *testing.T) {
	f, entries := poolScopeFixture(t)
	ownKey := testKey("balanced")
	ranked := rankedByRef(t, f, ownKey, "auto-free-pool", false)
	if ranked[entries["free"].Ref].Rejected != "" {
		t.Errorf("own free rejected: %q", ranked[entries["free"].Ref].Rejected)
	}
	if ranked[entries["pool"].Ref].Rejected != "not_in_pool" {
		t.Errorf("pooled with own-only key: %q", ranked[entries["pool"].Ref].Rejected)
	}
	ranked = rankedByRef(t, f, ownKey, "auto-pool", false)
	if ranked[entries["pool"].Ref].Rejected != "not_in_pool" {
		t.Errorf("auto-pool with own-only key: %q", ranked[entries["pool"].Ref].Rejected)
	}

	poolKey := testKey("balanced")
	poolKey.PoolAccess = "pool"
	ranked = rankedByRef(t, f, poolKey, "auto-free-pool", true)
	if ranked[entries["free"].Ref].Rejected != "" {
		t.Errorf("own free rejected for a private request: %q", ranked[entries["free"].Ref].Rejected)
	}
	if ranked[entries["pool"].Ref].Rejected != "kept_private" {
		t.Errorf("pooled for a private request: %q", ranked[entries["pool"].Ref].Rejected)
	}
	ranked = rankedByRef(t, f, poolKey, "auto-pool", true)
	if ranked[entries["pool"].Ref].Rejected != "kept_private" {
		t.Errorf("auto-pool for a private request: %q", ranked[entries["pool"].Ref].Rejected)
	}

	partnerKey := testKey("balanced")
	partnerKey.PoolAccess = "pool"
	partnerKey.PeerLinkID = "link"
	ranked = rankedByRef(t, f, partnerKey, "auto-free-pool", false)
	if ranked[entries["free"].Ref].Rejected != "" {
		t.Errorf("own free rejected for a partner key: %q", ranked[entries["free"].Ref].Rejected)
	}
	if ranked[entries["pool"].Ref].Rejected != "peer_no_forward" {
		t.Errorf("pooled for a partner key: %q", ranked[entries["pool"].Ref].Rejected)
	}
}

func TestAutoScopesDoNotFallBackToOtherSourcesOnLastResort(t *testing.T) {
	f, entries := poolScopeFixture(t)
	key := testKey("balanced")
	key.PoolAccess = "pool"
	now := testNow()
	for _, requested := range []string{"auto-free-pool", "auto-pool"} {
		plan := mustPlan(t, f.svc, PlanOptions{
			UserID: "u", Key: key, Request: planRequest("hi"), RequestedModel: requested,
			InputTokens: 10, Random: fixedRandom, Now: now,
		})
		ranked := plan.Rank(RankOptions{IncludeRejected: true, Sample: false, Now: now})
		byRef := map[int64]*Candidate{}
		for _, item := range ranked {
			byRef[item.Entry.Ref] = item
		}
		if byRef[entries["plan"].Ref].Rejected != "other_kind" || byRef[entries["paid"].Ref].Rejected != "other_kind" {
			t.Fatalf("%s: plan/paid were not left out of the scope", requested)
		}
		if requested == "auto-pool" && byRef[entries["free"].Ref].Rejected != "other_kind" {
			t.Fatalf("auto-pool admitted an own free model")
		}
		if plan.EnableLastResort(now, nil) {
			t.Errorf("%s: last resort widened the scope", requested)
		}
	}
}
