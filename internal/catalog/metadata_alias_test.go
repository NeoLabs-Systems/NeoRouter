package catalog

import "testing"

func savantFact(name string, contextWindow, maxOutput int64, releaseDate string) *Fact {
	fact := devFact(name, 0.1, 0.5, contextWindow, true, releaseDate)
	fact.MaxOutput = ip(maxOutput)
	fact.Tools = bp(true)
	fact.Vision = bp(true)
	return fact
}

func TestALatestAliasInheritsTheNewestVersionedSibling(t *testing.T) {
	metadata := newTestMetadata(t)
	metadata.resetForTests(seedModelsDev(map[string]map[string]*Fact{
		"subq": {
			"subq-savant-1.4": savantFact("SubQ Savant 1.4", 2000000, 32768, "2026-12-02"),
			"subq-savant-1.5": savantFact("SubQ Savant 1.5", 4194304, 65536, "2026-12-21"),
		},
	}, nil))

	alias := metadata.ComputeCanonical(CanonicalID("subq-savant-latest"), []string{"subq-savant-latest"}, "chat")
	if alias.ContextWindow == nil || *alias.ContextWindow != 4194304 {
		t.Fatalf("alias context window = %v, want 4194304 (the 1.5 sibling)", alias.ContextWindow)
	}
	if alias.MaxOutput == nil || *alias.MaxOutput != 65536 {
		t.Fatalf("alias max output = %v, want 65536", alias.MaxOutput)
	}
	if alias.SupportsTools == nil || *alias.SupportsTools != 1 {
		t.Fatalf("alias tools = %v, want 1", alias.SupportsTools)
	}
	if alias.SupportsVision == nil || *alias.SupportsVision != 1 {
		t.Fatalf("alias vision = %v, want 1", alias.SupportsVision)
	}
	if alias.SourcesJSON != `["models.dev"]` {
		t.Fatalf("alias sources = %s, want the sibling's", alias.SourcesJSON)
	}
}

func TestALatestAliasComparesVersionPartsNumerically(t *testing.T) {
	metadata := newTestMetadata(t)
	metadata.resetForTests(seedModelsDev(map[string]map[string]*Fact{
		"a": {
			"hy4-1.9":  savantFact("Hy4 1.9", 900000, 8192, "2026-01-01"),
			"hy4-1.10": savantFact("Hy4 1.10", 1000000, 16384, "2026-02-01"),
		},
	}, nil))

	alias := metadata.ComputeCanonical(CanonicalID("hy4-latest"), []string{"hy4-latest"}, "chat")
	if alias.ContextWindow == nil || *alias.ContextWindow != 1000000 {
		t.Fatalf("alias context window = %v, want 1000000 from the 1.10 sibling", alias.ContextWindow)
	}
}

func TestALatestAliasKeepsItsOwnFactsWhenTheSourcesListIt(t *testing.T) {
	metadata := newTestMetadata(t)
	metadata.resetForTests(seedModelsDev(map[string]map[string]*Fact{
		"a": {
			"hy4-latest": savantFact("Hy4 Latest", 64000, 4096, "2026-03-01"),
			"hy4-2.0":    savantFact("Hy4 2.0", 1000000, 16384, "2026-04-01"),
		},
	}, nil))

	alias := metadata.ComputeCanonical(CanonicalID("hy4-latest"), []string{"hy4-latest"}, "chat")
	if alias.ContextWindow == nil || *alias.ContextWindow != 64000 {
		t.Fatalf("alias context window = %v, want its own 64000", alias.ContextWindow)
	}
}

func TestAnUnversionedNameDoesNotBorrowFromVersionedSiblings(t *testing.T) {
	metadata := newTestMetadata(t)
	metadata.resetForTests(seedModelsDev(map[string]map[string]*Fact{
		"subq": {
			"subq-savant-1.4": savantFact("SubQ Savant 1.4", 2000000, 32768, "2026-12-02"),
		},
		"other": {
			"subq-savant-2.0-pro": savantFact("SubQ Savant 2.0 Pro", 8000000, 65536, "2026-12-30"),
		},
	}, nil))

	// "subq-savant" is the bare family name, not a "latest" alias: it never
	// borrows a versioned sibling's facts.
	bare := metadata.ComputeCanonical(CanonicalID("subq-savant"), []string{"subq-savant"}, "chat")
	if bare.ContextWindow != nil {
		t.Fatalf("bare name borrowed context window %d", *bare.ContextWindow)
	}
	// A sibling whose id carries a non-numeric token after the family is not a
	// version of the alias's family.
	alias := metadata.ComputeCanonical(CanonicalID("subq-savant-pro-latest"), []string{"subq-savant-pro-latest"}, "chat")
	if alias.ContextWindow != nil {
		t.Fatalf("alias borrowed a non-version sibling's context window %d", *alias.ContextWindow)
	}
}

func TestAnAliasWithNoVersionedSiblingStaysUnknown(t *testing.T) {
	metadata := newTestMetadata(t)
	metadata.resetForTests(seedModelsDev(map[string]map[string]*Fact{
		"subq": {"subq-savant-1.5": savantFact("SubQ Savant 1.5", 4194304, 65536, "2026-12-21")},
	}, nil))

	// subq-snap has no facts in any source: nothing to inherit.
	snap := metadata.ComputeCanonical(CanonicalID("subq-snap-latest"), []string{"subq-snap-latest"}, "chat")
	if snap.ContextWindow != nil || snap.MaxOutput != nil {
		t.Fatalf("snap alias got context %v max output %v, want nil", snap.ContextWindow, snap.MaxOutput)
	}
}
