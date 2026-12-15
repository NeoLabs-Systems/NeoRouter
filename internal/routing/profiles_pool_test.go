package routing

import (
	"testing"
	"time"
)

// Listing styles must not hold a read connection while looking up who made
// them: with every connection held that way, the pool waits on itself forever.
func TestCustomProfilesDoNotNestReads(t *testing.T) {
	f := newFixture(t)
	if _, err := f.db.W.Exec(`INSERT INTO routing_profiles (id, user_id, name, weights_json, constraints_json, created_at, updated_at, created_by_user_id)
		VALUES ('p1', 'u', 'Fast', '{}', '{}', '2026-01-01', '2026-01-01', 'v')`); err != nil {
		t.Fatalf("insert profile: %v", err)
	}
	f.db.R.SetMaxOpenConns(1)
	f.svc.opts.PublicUser = func(id string) any {
		var name string
		_ = f.db.R.QueryRow(`SELECT username FROM users WHERE id = ?`, id).Scan(&name)
		return map[string]any{"id": id, "username": name}
	}
	done := make(chan []*Profile, 1)
	go func() { done <- f.svc.customProfiles("u") }()
	select {
	case profiles := <-done:
		if len(profiles) != 1 {
			t.Fatalf("profiles = %+v", profiles)
		}
		if by, _ := profiles[0].CreatedBy.(map[string]any); by["username"] != "v" {
			t.Fatalf("profiles = %+v", profiles)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("customProfiles waited on its own read connection")
	}
}
