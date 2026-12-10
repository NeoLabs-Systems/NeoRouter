package devin

import "testing"

func lane(id, label, effort string, isDefault bool, in, out float64, known bool) DiscoveredModel {
	return DiscoveredModel{
		ID: id, Name: label,
		Family:          &FamilyInfo{Label: label, Entries: []FamilyEntry{{Key: "effort", Name: effort}}},
		DefaultInFamily: isDefault,
		InputCost:       in, OutputCost: out, CostKnown: known,
	}
}

func byID(models []CollapsedModel) map[string]CollapsedModel {
	out := map[string]CollapsedModel{}
	for _, m := range models {
		out[m.ID] = m
	}
	return out
}

// TestCollapsedIDsRouteToWireUIDs proves every listed id has a wire uid to be
// sent as, and that a reasoning level reaches the uid serving it.
func TestCollapsedIDsRouteToWireUIDs(t *testing.T) {
	models := byID(CollapseModels([]DiscoveredModel{
		lane("uid-low", "Claude Lane", "Low", false, 0, 0, true),
		lane("uid-high", "Claude Lane", "High", true, 0, 0, true),
		{ID: "swe-2-low"}, {ID: "swe-2-high"},
		{ID: "plain"},
	}))
	laneModel, ok := models["claude-lane"]
	if !ok {
		t.Fatalf("no lane model in %v", models)
	}
	if got := laneModel.Wire(""); got != "uid-high" {
		t.Fatalf("lane default = %q, want the server's default member", got)
	}
	if got := laneModel.Wire("low"); got != "uid-low" {
		t.Fatalf("lane low = %q", got)
	}
	swe := models["swe-2"]
	if got := swe.Wire(""); got != "swe-2-low" {
		t.Fatalf("a base seen only with suffixes is sent as %q, want a real uid", got)
	}
	if got := swe.Wire("high"); got != "swe-2-high" {
		t.Fatalf("swe-2 high = %q", got)
	}
	if got := models["plain"].Wire("high"); got != "plain" {
		t.Fatalf("a model with no levels = %q", got)
	}
}

// TestCollapsedPricesAreConservative proves a model is free only when every
// member states a zero price, and unknown when any member states none.
func TestCollapsedPricesAreConservative(t *testing.T) {
	models := byID(CollapseModels([]DiscoveredModel{
		{ID: "free", CostKnown: true},
		{ID: "metered-low", CostKnown: true},
		{ID: "metered-high", InputCost: 3, OutputCost: 15, CostKnown: true},
		{ID: "mystery"},
	}))
	if m := models["free"]; !m.CostKnown || m.InputCost != 0 || m.OutputCost != 0 {
		t.Fatalf("free = %+v", m)
	}
	if m := models["metered"]; !m.CostKnown || m.InputCost != 3 || m.OutputCost != 15 {
		t.Fatalf("a model with a priced level must carry the price: %+v", m)
	}
	if m := models["mystery"]; m.CostKnown {
		t.Fatalf("a model with no stated price must be unknown: %+v", m)
	}
}
