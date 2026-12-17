package modelpicker

import (
	"fmt"
	"slices"
	"testing"
)

func TestProjectionDeduplicatesWithoutExposingHiddenRows(t *testing.T) {
	rows := []Candidate{{ID: "z-peer/m", Canonical: "m", Available: true, Peer: true, Free: true}, {ID: "b-own/m", Canonical: "m", Available: true}, {ID: "p/only", Canonical: "only", Peer: true, Available: true}}
	for i := range 10 {
		rows = append(rows, Candidate{ID: fmt.Sprintf("a/%d", i), Available: true, Free: true})
	}
	get := func(p Preferences) []string {
		out := []string{}
		for _, c := range Select(rows, p, func(c Candidate) Candidate { return c }) {
			out = append(out, c.ID)
		}
		return out
	}
	if ids := get(Preferences{}); len(ids) != 6 || slices.Contains(ids, "p/only") {
		t.Fatalf("default: %v", ids)
	}
	want := get(Preferences{Pinned: []string{"m", "only"}})
	if len(want) != 8 || !slices.Contains(want, "b-own/m") || !slices.Contains(want, "p/only") || slices.Contains(want, "z-peer/m") {
		t.Fatalf("pinned: %v", want)
	}
	slices.Reverse(rows)
	if got := get(Preferences{Pinned: []string{"m", "only"}}); !slices.Equal(got, want) {
		t.Fatalf("unstable: %v != %v", got, want)
	}
	if got := get(Preferences{ShowAll: true}); len(got) != 12 {
		t.Fatalf("all: %v", got)
	}
}
