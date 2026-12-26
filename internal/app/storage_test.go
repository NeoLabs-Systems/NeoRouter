package app

import (
	"context"
	"testing"
	"time"
)

func TestStoragePlanPrunesOldLogRowsOnly(t *testing.T) {
	a := openApp(t)
	db := a.DB.W
	if _, err := db.Exec(`INSERT INTO users (id, username, email, password_hash, role) VALUES ('u', 'u', 'u@test.local', 'x', 'user')`); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	old, recent := now.Add(-120*day).UnixMilli(), now.Add(-time.Hour).UnixMilli()
	for id, at := range map[string]int64{"old": old, "recent": recent} {
		if _, err := db.Exec(`INSERT INTO requests (id, user_id, created_at, api_format, requested_model, status)
			VALUES (?, 'u', ?, 'openai', 'auto', 'success')`, id, at); err != nil {
			t.Fatal(err)
		}
	}
	// Only finished media jobs go; one still running stays however old.
	for id, status := range map[string]string{"done": "completed", "running": "in_progress"} {
		if _, err := db.Exec(`INSERT INTO media_jobs (id, user_id, capability, upstream_id, status, created_at, updated_at)
			VALUES (?, 'u', 'video', ?, ?, ?, ?)`, id, id, status, now.Add(-400*day).UnixMilli(), old); err != nil {
			t.Fatal(err)
		}
	}

	none := func(string) string { return "" }
	report := storagePlan(a.DB, a.Config().Paths.Backups, none, a.Log).Run(context.Background())
	if report.Deleted["requests"] != 1 || report.Deleted["media_jobs"] != 1 {
		t.Fatalf("deleted = %v", report.Deleted)
	}
	for _, check := range []struct{ query, want string }{
		{`SELECT group_concat(id) FROM requests`, "recent"},
		{`SELECT group_concat(id) FROM media_jobs`, "running"},
	} {
		var got string
		if err := db.QueryRow(check.query).Scan(&got); err != nil || got != check.want {
			t.Fatalf("%s = %q, %v; want %q", check.query, got, err, check.want)
		}
	}
}
