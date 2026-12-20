package catalog

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestArtificialAnalysisPageLimitNeverPublishesPartialData(t *testing.T) {
	for _, truncated := range []bool{false, true} {
		t.Run(fmt.Sprintf("truncated=%v", truncated), func(t *testing.T) {
			pages := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				pages++
				fmt.Fprintf(w, `{"data":[{"slug":"page-%d"}],"pagination":{"has_more":%t}}`, pages, truncated || pages < aaMaxPages)
			}))
			defer server.Close()
			source := &artificialAnalysisSource{baseURL: server.URL, client: server.Client()}
			models, err := source.fetchList(context.Background(), "language/models", "test", time.Now())
			if pages != aaMaxPages {
				t.Fatalf("fetched %d pages; limit is %d", pages, aaMaxPages)
			}
			if truncated {
				if err == nil || models != nil {
					t.Fatalf("reported partial snapshot: %d models, err=%v", len(models), err)
				}
			} else if err != nil || len(models) != aaMaxPages {
				t.Fatalf("complete boundary snapshot: %d models, err=%v", len(models), err)
			}
		})
	}
}
