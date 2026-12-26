package schema

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

func openDB(t *testing.T, path string) *dbx.DB {
	t.Helper()
	db, err := dbx.Open(context.Background(), path, dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestEnsureFreshAndIdempotent(t *testing.T) {
	ctx := context.Background()
	db := openDB(t, filepath.Join(t.TempDir(), "neorouter.sqlite3"))

	if err := Ensure(ctx, db.W); err != nil {
		t.Fatalf("first Ensure: %v", err)
	}
	if err := Ensure(ctx, db.W); err != nil {
		t.Fatalf("second Ensure: %v", err)
	}

	var uv int
	if err := db.R.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&uv); err != nil {
		t.Fatal(err)
	}
	if want := len(Steps()); uv != want {
		t.Fatalf("user_version = %d, want %d", uv, want)
	}
	if uv != 57 || BaselineVersion() != 41 {
		t.Fatalf("baseline version = %d (steps %d), want 41 and 57", BaselineVersion(), uv)
	}
	for _, table := range []string{"users", "user_sessions", "schema_migrations", "settings", "sandboxes", "account_resource_usage"} {
		var name string
		err := db.R.QueryRowContext(ctx, `SELECT name FROM sqlite_schema WHERE type='table' AND name=?`, table).Scan(&name)
		if err != nil {
			t.Fatalf("missing table %s: %v", table, err)
		}
	}
}

// TestEnsureLegacyNodeDatabase builds the database a Node.js install leaves
// behind: the baseline tables plus schema_migrations rows, with no PRAGMA
// user_version.
func TestEnsureLegacyNodeDatabase(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "neorouter.sqlite3")
	db := openDB(t, path)
	if err := applyBaseline(ctx, db.W); err != nil {
		t.Fatalf("baseline: %v", err)
	}
	if _, err := db.W.ExecContext(ctx, `INSERT INTO schema_migrations (version, name) VALUES (?, ?)`, 41, "041_final.js"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.W.ExecContext(ctx, `PRAGMA user_version = 0`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	legacy := openDB(t, path)
	var uv int
	if err := legacy.R.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&uv); err != nil {
		t.Fatal(err)
	}
	if uv != 0 {
		t.Fatalf("setup: user_version = %d, want 0", uv)
	}
	if err := Ensure(ctx, legacy.W); err != nil {
		t.Fatalf("Ensure on legacy database: %v", err)
	}
	if err := legacy.R.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&uv); err != nil {
		t.Fatal(err)
	}
	if uv != 57 {
		t.Fatalf("user_version = %d after sync, want 57", uv)
	}
	if err := Verify(ctx, legacy.R); err != nil {
		t.Fatalf("Verify after sync: %v", err)
	}
}

func TestVerifyReportsMissingColumn(t *testing.T) {
	ctx := context.Background()
	raw, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "raw.sqlite3"))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	raw.SetMaxOpenConns(1)
	if _, err := raw.ExecContext(ctx, baseline); err != nil {
		t.Fatalf("apply baseline: %v", err)
	}
	if _, err := raw.ExecContext(ctx, `PRAGMA user_version = 41`); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.ExecContext(ctx, `ALTER TABLE users DROP COLUMN last_login_at`); err != nil {
		t.Fatalf("drop column: %v", err)
	}
	err = Verify(ctx, raw)
	if err == nil {
		t.Fatal("Verify accepted a database with a missing column")
	}
	if !strings.Contains(err.Error(), "missing column users.last_login_at") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestVerifyRefusesPreBaselineDatabase(t *testing.T) {
	ctx := context.Background()
	db := openDB(t, filepath.Join(t.TempDir(), "neorouter.sqlite3"))
	if _, err := db.W.ExecContext(ctx, `CREATE TABLE users (id TEXT PRIMARY KEY); PRAGMA user_version = 3`); err != nil {
		t.Fatal(err)
	}
	if err := Ensure(ctx, db.W); err == nil {
		t.Fatal("Ensure accepted a database below the baseline version")
	}
}

func TestEnsureRefusesNewerDatabase(t *testing.T) {
	ctx := context.Background()
	db := openDB(t, filepath.Join(t.TempDir(), "neorouter.sqlite3"))
	if err := Ensure(ctx, db.W); err != nil {
		t.Fatalf("Ensure: %v", err)
	}
	if _, err := db.W.ExecContext(ctx, `PRAGMA user_version = 99`); err != nil {
		t.Fatal(err)
	}
	err := Ensure(ctx, db.W)
	if err == nil {
		t.Fatal("Ensure accepted a database newer than this build")
	}
	if !strings.Contains(err.Error(), "newer than this build supports") {
		t.Fatalf("unexpected error: %v", err)
	}
}

// Sessions issued by earlier releases keep working: the new store's sid is the
// token digest the old table held. Revoked and expired ones stay dead, and the
// old table is emptied but kept for a rollback.
func TestEnsureMovesLiveSessions(t *testing.T) {
	ctx := context.Background()
	db := openDB(t, filepath.Join(t.TempDir(), "neorouter.sqlite3"))
	if _, err := db.W.ExecContext(ctx, baseline); err != nil {
		t.Fatal(err)
	}
	if _, err := db.W.ExecContext(ctx, `
		INSERT INTO schema_migrations (version, name) VALUES (41, 'final');
		INSERT INTO users (id, username, email, password_hash, role) VALUES ('u1', 'ada', 'ada@example.test', 'x', 'admin');
		INSERT INTO user_sessions (id, user_id, token_hash, expires_at, ip_address, user_agent, revoked_at) VALUES
			('live', 'u1', 'digest-live', '2999-01-01T00:00:00.000Z', '127.0.0.1', 'node', NULL),
			('revoked', 'u1', 'digest-revoked', '2999-01-01T00:00:00.000Z', NULL, NULL, '2026-01-01T00:00:00.000Z'),
			('expired', 'u1', 'digest-expired', '2000-01-01T00:00:00.000Z', NULL, NULL, NULL);
	`); err != nil {
		t.Fatal(err)
	}
	if err := Ensure(ctx, db.W); err != nil {
		t.Fatalf("Ensure: %v", err)
	}

	var count, old int
	var sid, id, user, ip, agent, expire string
	if err := db.R.QueryRowContext(ctx, `SELECT COUNT(*) FROM sessions`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if err := db.R.QueryRowContext(ctx, `SELECT sid, json_extract(sess,'$.id'), json_extract(sess,'$.userId'),
		json_extract(sess,'$.ipAddress'), json_extract(sess,'$.userAgent'), expire FROM sessions`).
		Scan(&sid, &id, &user, &ip, &agent, &expire); err != nil {
		t.Fatal(err)
	}
	if err := db.R.QueryRowContext(ctx, `SELECT COUNT(*) FROM user_sessions`).Scan(&old); err != nil {
		t.Fatalf("the old table must stay: %v", err)
	}
	if count != 1 || sid != "digest-live" || id != "live" || user != "u1" || ip != "127.0.0.1" ||
		agent != "node" || expire != "2999-01-01T00:00:00.000Z" || old != 0 {
		t.Fatalf("moved %d: %q %q %q %q %q %q, old rows %d", count, sid, id, user, ip, agent, expire, old)
	}
}

// TestPrivateAllowedMigration: existing connections keep private access only in
// an admin's space and when no non-admin is recorded as their creator.
func TestPrivateAllowedMigration(t *testing.T) {
	ctx := context.Background()
	db := openDB(t, filepath.Join(t.TempDir(), "neorouter.sqlite3"))
	if err := applyBaseline(ctx, db.W); err != nil {
		t.Fatalf("baseline: %v", err)
	}
	if _, err := db.W.ExecContext(ctx, `
INSERT INTO users (id, username, email, password_hash, role) VALUES
	('admin', 'admin', 'admin@example.test', 'x', 'admin'),
	('admin2', 'admin2', 'admin2@example.test', 'x', 'admin'),
	('member', 'member', 'member@example.test', 'x', 'user');
INSERT INTO provider_accounts (id, user_id, definition_id, slug, label, billing_mode, created_by_user_id) VALUES
	('legacy', 'admin', 'custom_openai', 'a', 'A', 'paid', NULL),
	('own', 'admin', 'custom_openai', 'b', 'B', 'paid', 'admin'),
	('co-admin', 'admin', 'custom_openai', 'c', 'C', 'paid', 'admin2'),
	('by-member', 'admin', 'custom_openai', 'd', 'D', 'paid', 'member'),
	('member-space', 'member', 'custom_openai', 'e', 'E', 'paid', NULL);
`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := Ensure(ctx, db.W); err != nil {
		t.Fatalf("Ensure: %v", err)
	}
	want := map[string]int{"legacy": 1, "own": 1, "co-admin": 1, "by-member": 0, "member-space": 0}
	for id, expected := range want {
		var got int
		if err := db.R.QueryRowContext(ctx, `SELECT private_allowed FROM provider_accounts WHERE id = ?`, id).Scan(&got); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if got != expected {
			t.Fatalf("%s: private_allowed = %d, want %d", id, got, expected)
		}
	}
}

func TestRemoveLocalModelsMigration(t *testing.T) {
	ctx := context.Background()
	db := openDB(t, filepath.Join(t.TempDir(), "neorouter.sqlite3"))
	if err := applyBaseline(ctx, db.W); err != nil {
		t.Fatalf("baseline: %v", err)
	}
	if _, err := db.W.ExecContext(ctx, `
INSERT INTO users (id, username, email, password_hash, role) VALUES
	('admin', 'admin', 'admin@example.test', 'x', 'admin');
INSERT INTO local_models (id, status, enabled) VALUES ('qwen-2.5', 'installed', 1);
INSERT INTO provider_accounts (id, user_id, definition_id, slug, label, billing_mode) VALUES
	('acc-local', 'admin', 'neorouter_local', 'neorouter-local', 'NeoRouter Local', 'free_tier'),
	('acc-ollama', 'admin', 'ollama', 'ollama', 'Ollama', 'free_tier');
INSERT INTO models (account_id, model_id, canonical_id) VALUES
	('acc-local', 'qwen-2.5', 'qwen-2.5'),
	('acc-ollama', 'llama3', 'llama3');
INSERT INTO settings (key, value) VALUES
	('local_models_access', '"everyone"'),
	('registration_open', 'false');
`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := Ensure(ctx, db.W); err != nil {
		t.Fatalf("Ensure: %v", err)
	}
	if err := Ensure(ctx, db.W); err != nil {
		t.Fatalf("second Ensure: %v", err)
	}

	var count int
	if err := db.R.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_schema WHERE type='table' AND name='local_models'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("local_models table still exists")
	}
	if err := db.R.QueryRowContext(ctx, `SELECT COUNT(*) FROM provider_accounts WHERE definition_id = 'neorouter_local'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("neorouter_local accounts remaining = %d, want 0", count)
	}
	if err := db.R.QueryRowContext(ctx, `SELECT COUNT(*) FROM provider_accounts WHERE definition_id = 'ollama'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("ollama accounts = %d, want 1", count)
	}
	if err := db.R.QueryRowContext(ctx, `SELECT COUNT(*) FROM models WHERE account_id = 'acc-local'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("orphaned local models rows = %d, want 0", count)
	}
	if err := db.R.QueryRowContext(ctx, `SELECT COUNT(*) FROM settings WHERE key = 'local_models_access'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("local_models_access setting still present")
	}
	if err := db.R.QueryRowContext(ctx, `SELECT COUNT(*) FROM settings WHERE key = 'registration_open'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("unrelated setting was deleted")
	}
}

func TestStreamSpeedEvidenceUpgradePreservesLegacyStats(t *testing.T) {
	ctx := context.Background()
	db := openDB(t, filepath.Join(t.TempDir(), "upgrade.sqlite3"))
	if err := applyBaseline(ctx, db.W); err != nil {
		t.Fatal(err)
	}
	steps := Steps()
	// Up to, not including, streamSpeedEvidence (step 49).
	if err := dbx.Migrate(ctx, db.W, steps[:48]); err != nil {
		t.Fatal(err)
	}
	if _, err := db.W.ExecContext(ctx, `INSERT INTO users (id, username, email, password_hash, role) VALUES ('u', 'u', 'u@example.test', 'x', 'admin');
INSERT INTO provider_accounts (id, user_id, definition_id, slug, label, billing_mode, enabled, status) VALUES ('a', 'u', 'openai', 'a', 'A', 'paid', 1, 'healthy');
INSERT INTO models (id, account_id, model_id, canonical_id) VALUES (1, 'a', 'm', 'm');
INSERT INTO model_stats (model_ref, ttft_ms, tps, samples) VALUES (1, 200, 80, 100);`); err != nil {
		t.Fatal(err)
	}
	if err := Ensure(ctx, db.W); err != nil {
		t.Fatal(err)
	}
	var ttft, tps, support float64
	var pairedTTFT, pairedTPS *float64
	var samples, pairedAt int64
	if err := db.R.QueryRowContext(ctx, `SELECT ttft_ms, tps, samples, stream_ttft_ms, stream_tps, stream_speed_samples, stream_speed_at FROM model_stats WHERE model_ref = 1`).
		Scan(&ttft, &tps, &samples, &pairedTTFT, &pairedTPS, &support, &pairedAt); err != nil {
		t.Fatal(err)
	}
	if ttft != 200 || tps != 80 || samples != 100 || pairedTTFT != nil || pairedTPS != nil || support != 0 || pairedAt != 0 {
		t.Fatal("migration fabricated paired evidence or changed legacy stats")
	}
}

func TestKeysUsePoolsMigration(t *testing.T) {
	ctx := context.Background()
	db := openDB(t, filepath.Join(t.TempDir(), "upgrade.sqlite3"))
	if err := applyBaseline(ctx, db.W); err != nil {
		t.Fatal(err)
	}
	steps := Steps()
	// Up to, not including, keysUsePools (step 52).
	if err := dbx.Migrate(ctx, db.W, steps[:51]); err != nil {
		t.Fatal(err)
	}
	if _, err := db.W.ExecContext(ctx, `INSERT INTO users (id, username, email, password_hash, role) VALUES ('u', 'u', 'u@example.test', 'x', 'admin');
INSERT INTO router_keys (id, user_id, name, prefix, key_hash, mode, pool_access) VALUES ('own', 'u', 'own', 'p1', 'h1', 'both', 'own');
INSERT INTO router_keys (id, user_id, name, prefix, key_hash, mode, pool_access) VALUES ('pool', 'u', 'pool', 'p2', 'h2', 'both', 'pool');
INSERT INTO router_keys (id, user_id, name, prefix, key_hash, mode, pool_access, peer_link_id) VALUES ('partner', 'u', 'partner', 'p3', 'h3', 'free_only', 'own', 'link');`); err != nil {
		t.Fatal(err)
	}
	if err := Ensure(ctx, db.W); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"own": "pool", "pool": "pool", "partner": "own"}
	for id, access := range want {
		var got string
		if err := db.R.QueryRowContext(ctx, `SELECT pool_access FROM router_keys WHERE id = ?`, id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != access {
			t.Fatalf("key %s pool_access = %q, want %q", id, got, access)
		}
	}
}

func TestExtensionsMigrationKeepsEmailWorking(t *testing.T) {
	ctx := context.Background()
	db := openDB(t, filepath.Join(t.TempDir(), "upgrade.sqlite3"))
	if err := applyBaseline(ctx, db.W); err != nil {
		t.Fatal(err)
	}
	steps := Steps()
	// Up to, not including, extensions (step 53).
	if err := dbx.Migrate(ctx, db.W, steps[:52]); err != nil {
		t.Fatal(err)
	}
	if _, err := db.W.ExecContext(ctx, `INSERT INTO users (id, username, email, password_hash, role) VALUES
	('boxes', 'boxes', 'b@example.test', 'x', 'admin'),
	('keyed', 'keyed', 'k@example.test', 'x', 'user'),
	('none', 'none', 'n@example.test', 'x', 'user');
INSERT INTO mailboxes (id, user_id, name, email_address, username, secret_encrypted, imap_host, imap_port, smtp_host, smtp_port)
	VALUES ('mb', 'boxes', 'Mail', 'b@example.test', 'b', 's', 'imap', 993, 'smtp', 465);
INSERT INTO router_keys (id, user_id, name, prefix, key_hash, mode, mail_access_json) VALUES
	('k1', 'keyed', 'k1', 'p1', 'h1', 'both', '{"mode":"all","permissions":["read"]}'),
	('k2', 'none', 'k2', 'p2', 'h2', 'both', NULL);`); err != nil {
		t.Fatal(err)
	}
	if err := Ensure(ctx, db.W); err != nil {
		t.Fatal(err)
	}
	var access *string
	if err := db.R.QueryRowContext(ctx, `SELECT extension_access_json FROM router_keys WHERE id = 'k1'`).Scan(&access); err != nil {
		t.Fatal(err)
	}
	if access == nil || *access != `{"mail":{"mode":"all","permissions":["read"]}}` {
		t.Fatalf("k1 access = %v", access)
	}
	if err := db.R.QueryRowContext(ctx, `SELECT extension_access_json FROM router_keys WHERE id = 'k2'`).Scan(&access); err != nil || access != nil {
		t.Fatalf("k2 access = %v (%v)", access, err)
	}
	for user, want := range map[string]bool{"boxes": true, "keyed": true, "none": false} {
		var n int
		if err := db.R.QueryRowContext(ctx, `SELECT COUNT(*) FROM user_settings WHERE user_id = ? AND key = 'extension.mail.enabled' AND value = 'true'`, user).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if (n == 1) != want {
			t.Fatalf("%s mail enabled = %d, want %v", user, n, want)
		}
	}
}

// An admin who had turned the privacy filter on keeps it; everyone else starts
// with the extension off.
func TestPrivacyFilterBecomesAnExtension(t *testing.T) {
	for stored, want := range map[string]string{"true": `"everyone"`, "false": ""} {
		ctx := context.Background()
		db := openDB(t, filepath.Join(t.TempDir(), "upgrade.sqlite3"))
		if err := applyBaseline(ctx, db.W); err != nil {
			t.Fatal(err)
		}
		// Up to, not including, privacyFilterExtension (step 56).
		if err := dbx.Migrate(ctx, db.W, Steps()[:55]); err != nil {
			t.Fatal(err)
		}
		if _, err := db.W.ExecContext(ctx, `INSERT INTO settings (key, value) VALUES ('privacy_model_enabled', ?)`, stored); err != nil {
			t.Fatal(err)
		}
		if err := Ensure(ctx, db.W); err != nil {
			t.Fatal(err)
		}
		var availability, old string
		_ = db.R.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = 'extension.privacy_filter.availability'`).Scan(&availability)
		_ = db.R.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = 'privacy_model_enabled'`).Scan(&old)
		if availability != want || old != "" {
			t.Fatalf("from %s: availability %q (want %q), old switch %q", stored, availability, want, old)
		}
	}
}
