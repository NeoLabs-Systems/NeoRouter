package benchmarks

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neorouter/internal/schema"
)

// fakeCatalog is the catalog projection the tests drive, standing in for
// internal/catalog's metadata service.
type fakeCatalog struct {
	snapshot Snapshot
}

func (f *fakeCatalog) DiscoverySnapshot() Snapshot { return f.snapshot }

// BenchmarkIdentity is the catalog's canonicalization (see identity_double_test.go).
func (f *fakeCatalog) BenchmarkIdentity(modelID, capability string) string {
	return canonicalID(modelID)
}

// fixture is one install: a real database and the leaderboard on it.
type fixture struct {
	benchmark *Leaderboard
	mux       *http.ServeMux
}

// withSession stands in for requireSession and requirePermission: the real chain
// arrives with internal/app.
func withSession(permission string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"code":"AUTHENTICATION_REQUIRED","message":"A valid session is required."}}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func newFixture(t *testing.T, catalog *fakeCatalog) *fixture {
	t.Helper()
	dir := t.TempDir()
	db, err := dbx.Open(context.Background(), filepath.Join(dir, "neorouter.sqlite3"), dbx.Options{})
	if err != nil {
		t.Fatalf("dbx.Open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := schema.Ensure(context.Background(), db.W); err != nil {
		t.Fatalf("schema.Ensure: %v", err)
	}
	leaderboard := &Leaderboard{DB: db, Catalog: catalog, Permission: withSession}
	mux := http.NewServeMux()
	leaderboard.Routes(mux)
	return &fixture{benchmark: leaderboard, mux: mux}
}

func (f *fixture) get(t *testing.T, target string, authenticated bool) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	if authenticated {
		req.Header.Set("Authorization", "Bearer nrs_test")
	}
	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, req)
	return rec
}

// TestBenchmarksAreBoundedAndSearchable: the benchmark list is paged and
// searchable.
func TestBenchmarksAreBoundedAndSearchable(t *testing.T) {
	catalog := &fakeCatalog{snapshot: Snapshot{
		ArtificialAnalysis: []AAModel{{
			Slug: "measured-model", Name: "Measured model",
			IntelligenceIndex: ptr(50.0), Benchmarks: map[string]float64{"gpqa": 0.8},
		}},
		FetchedAt: map[string]string{"artificialAnalysis": "2026-01-03T12:00:00.000Z"},
	}}
	f := newFixture(t, catalog)

	if rec := f.get(t, "/api/v1/discovery/benchmarks", false); rec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous status = %d, want 401", rec.Code)
	}

	rec := f.get(t, "/api/v1/discovery/benchmarks?query=measured&limit=1", true)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	body := decode[struct {
		Models []struct {
			Name        string   `json:"name"`
			IsFree      bool     `json:"isFree"`
			Price       *float64 `json:"price"`
			Vendor      *string  `json:"vendor"`
			CanonicalID string   `json:"canonicalId"`
			Score       float64  `json:"score"`
		} `json:"models"`
		Total        int      `json:"total"`
		Offset       int      `json:"offset"`
		Limit        int      `json:"limit"`
		Capabilities []string `json:"capabilities"`
		Sources      []struct {
			ID         string  `json:"id"`
			UpdatedAt  *string `json:"updatedAt"`
			ModelCount int     `json:"modelCount"`
		} `json:"sources"`
	}](t, rec)
	if body.Total != 1 || len(body.Models) != 1 {
		t.Fatalf("body = %+v", body)
	}
	if body.Models[0].Name != "Measured model" || body.Models[0].IsFree {
		t.Fatalf("model = %+v", body.Models[0])
	}
	if body.Models[0].Price != nil || body.Models[0].Vendor != nil {
		t.Fatalf("model = %+v", body.Models[0])
	}
	if body.Limit != 1 {
		t.Fatalf("limit = %d", body.Limit)
	}
	if len(body.Capabilities) != 1 || body.Capabilities[0] != "chat" {
		t.Fatalf("capabilities = %v", body.Capabilities)
	}
	if len(body.Sources) != 4 || body.Sources[0].ModelCount != 1 {
		t.Fatalf("sources = %+v", body.Sources)
	}
	if body.Sources[0].UpdatedAt == nil || *body.Sources[0].UpdatedAt != "2026-01-03T12:00:00.000Z" {
		t.Fatalf("source updatedAt = %v", body.Sources[0].UpdatedAt)
	}
	if body.Sources[1].UpdatedAt != nil {
		t.Fatalf("a source without a fetch time must be null: %v", body.Sources[1].UpdatedAt)
	}

	for _, target := range []string{
		"/api/v1/discovery/benchmarks?limit=100000",
		"/api/v1/discovery/benchmarks?offset=-1",
		"/api/v1/discovery/benchmarks?free=yes",
		"/api/v1/discovery/benchmarks?capability=" + strings.Repeat("x", 51),
	} {
		rec := f.get(t, target, true)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s status = %d, want 400", target, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), `"code":"INVALID_QUERY"`) {
			t.Fatalf("%s body = %s", target, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "Invalid benchmark filters.") {
			t.Fatalf("%s body = %s", target, rec.Body.String())
		}
	}

	empty := decode[struct {
		Total int `json:"total"`
	}](t, f.get(t, "/api/v1/discovery/benchmarks?query=absent", true))
	if empty.Total != 0 {
		t.Fatalf("absent query total = %d", empty.Total)
	}
	if strings.Contains(rec.Body.String(), "secret_encrypted") {
		t.Fatal("the page leaks an encrypted column")
	}
}

// TestFreeListingsAndPrices covers the annotations the page adds.
func TestFreeListingsAndPrices(t *testing.T) {
	catalog := &fakeCatalog{snapshot: Snapshot{
		OpenRouter: []OpenRouterModel{
			{ID: "a/first", IsFree: true, PriceIn: ptr(0.0), PriceOut: ptr(0.0), ContextWindow: ptr(1000)},
			{ID: "b/second", IsFree: false, PriceIn: ptr(1.0), PriceOut: ptr(2.0)},
		},
	}}
	f := newFixture(t, catalog)
	listings := f.benchmark.FreeListings()
	if !listings.Has("chat:first") {
		t.Fatalf("free listing missing: %+v", listings.All())
	}
	prices := f.benchmark.Prices()
	// (3 * 1 + 2) / 4
	if price, ok := prices["chat:second"]; !ok || price != 1.25 {
		t.Fatalf("prices = %+v", prices)
	}
	if _, ok := prices["chat:first"]; ok {
		t.Fatal("a zero price is not a price point")
	}
}

// TestQueryCoercion covers the coercion of the page window.
func TestQueryCoercion(t *testing.T) {
	cases := []struct {
		target string
		ok     bool
	}{
		{"?offset=&limit=24", true},        // Number('') is 0 for the offset
		{"?offset=0&limit=1", true},        // the smallest page
		{"?offset=1000000&limit=50", true}, // the bounds themselves
		{"?limit=", false},                 // a coerced empty limit is 0, out of range
		{"?offset=1000001", false},
		{"?limit=0", false},
		{"?limit=1.5", false},
		{"?offset=abc", false},
		{"?free=0&free=1", false},
	}
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/discovery/benchmarks"+c.target, nil)
		_, err := parseQuery(req)
		if c.ok && err != nil {
			t.Fatalf("%s rejected: %v", c.target, err)
		}
		if !c.ok && err == nil {
			t.Fatalf("%s accepted", c.target)
		}
	}
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(rec.Body.Bytes(), &value); err != nil {
		t.Fatalf("body %s: %v", rec.Body.String(), err)
	}
	return value
}

func ptr[T any](v T) *T { return &v }
