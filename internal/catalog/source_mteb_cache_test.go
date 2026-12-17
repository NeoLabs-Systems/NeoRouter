package catalog

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestMTEBCacheUsesMillisecondsAndRetainsLastScoreOnFailure(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	const id = "example/model"
	score := 0.6
	for _, tc := range []struct {
		name              string
		age               time.Duration
		status, wantCalls int
		keep              bool
	}{
		{"fresh", mtebMaxAge - time.Millisecond, 200, 0, true},
		{"expires", mtebMaxAge, 200, 1, false},
		{"failed refresh", mtebMaxAge + time.Hour, 503, 4, true},
		{"clock skew", -time.Hour, 200, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				calls++
				w.WriteHeader(tc.status)
				fmt.Fprint(w, `{"rows":[]}`)
			}))
			defer server.Close()
			prev := MTEBScore{Score: &score, At: now.Add(-tc.age).UnixMilli()}
			src := mtebSource{baseURL: server.URL, client: server.Client(), sleep: func(time.Duration) {}}
			got := src.fetchScores(context.Background(), []string{id}, map[string]MTEBScore{id: prev}, now)[id]
			if calls != tc.wantCalls {
				t.Fatalf("calls=%d, want %d", calls, tc.wantCalls)
			}
			if tc.keep {
				if got.Score == nil || *got.Score != score || got.At != prev.At {
					t.Fatalf("lost previous score: %+v", got)
				}
			} else if got.Score != nil || got.At != now.UnixMilli() {
				t.Fatalf("expected fresh negative lookup: %+v", got)
			}
		})
	}
}
