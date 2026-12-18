package catalog

import (
	"testing"
	"time"
)

func TestPopulatedArtificialAnalysisSnapshotExpires(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	state := newMetadataState()
	state.ArtificialAnalysis = []*Fact{{ID: "already-fetched"}}
	for _, tc := range []struct {
		name, timestamp string
		due             bool
	}{
		{"fresh", now.Add(-aaRefresh + time.Nanosecond).Format(time.RFC3339Nano), false},
		{"at interval", now.Add(-aaRefresh).Format(time.RFC3339Nano), true},
		{"stale", now.Add(-24 * time.Hour).Format(time.RFC3339Nano), true},
		{"no timestamp", "", true}, {"corrupt timestamp", "invalid", true},
		{"clock moved backwards", now.Add(time.Hour).Format(time.RFC3339Nano), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state.FetchedAt["artificialAnalysis"] = tc.timestamp
			if got := artificialAnalysisDue(state, now); got != tc.due {
				t.Fatalf("due = %v, want %v", got, tc.due)
			}
		})
	}
}
