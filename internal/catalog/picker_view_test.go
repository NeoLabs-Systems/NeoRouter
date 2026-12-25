package catalog

import (
	"fmt"
	"slices"
	"testing"
)

func TestPickerDeduplicatesWithoutExposingHiddenRows(t *testing.T) {
	rows := []PickerCandidate{{ID: "z-peer/m", Canonical: "m", Available: true, Peer: true, Free: true}, {ID: "b-own/m", Canonical: "m", Available: true}, {ID: "p/only", Canonical: "only", Peer: true, Available: true}}
	for i := range 10 {
		rows = append(rows, PickerCandidate{ID: fmt.Sprintf("a/%d", i), Available: true, Free: true})
	}
	get := func(p PickerPrefs) []string {
		out := []string{}
		for _, c := range PickModels(rows, p, func(c PickerCandidate) PickerCandidate { return c }) {
			out = append(out, c.ID)
		}
		return out
	}
	if ids := get(PickerPrefs{}); len(ids) != 6 || slices.Contains(ids, "p/only") {
		t.Fatalf("default: %v", ids)
	}
	want := get(PickerPrefs{Pinned: []string{"m", "only"}})
	if len(want) != 8 || !slices.Contains(want, "b-own/m") || !slices.Contains(want, "p/only") || slices.Contains(want, "z-peer/m") {
		t.Fatalf("pinned: %v", want)
	}
	slices.Reverse(rows)
	if got := get(PickerPrefs{Pinned: []string{"m", "only"}}); !slices.Equal(got, want) {
		t.Fatalf("unstable: %v != %v", got, want)
	}
	if got := get(PickerPrefs{ShowAll: true}); len(got) != 12 {
		t.Fatalf("all: %v", got)
	}
}
