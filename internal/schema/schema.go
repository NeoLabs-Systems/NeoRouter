// Package schema owns NeoRouter's SQLite layout and versioned migrations.
//
// baseline.sql is the schema of existing Node.js installs after all their
// migrations, including the legacy schema_migrations table. A new database gets
// the baseline in one transaction; an existing Node database keeps its tables,
// has PRAGMA user_version synchronised from schema_migrations, and is verified
// against the baseline. From there on, schema changes are Go steps appended to
// Steps().
package schema

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/account"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

//go:embed baseline.sql
var baseline string

//go:embed USER_VERSION
var userVersionText string

// BaselineVersion is the Node-era migration version encoded in baseline.sql.
func BaselineVersion() int {
	n, err := strconv.Atoi(strings.TrimSpace(userVersionText))
	if err != nil {
		panic("schema: USER_VERSION is not a number: " + err.Error())
	}
	return n
}

// Steps returns the ordered migrations. Entries 0..BaselineVersion()-1 are the
// Node-era migrations, already part of baseline.sql and therefore no-ops here;
// real Go migrations are appended after them.
func Steps() []dbx.Step {
	steps := make([]dbx.Step, BaselineVersion(), BaselineVersion()+16)
	for i := range steps {
		steps[i] = func(context.Context, *sql.Tx) error { return nil }
	}
	return append(steps, sharedSignIn, providerPrivateAllowed, emailVerified, mailboxes, keyMinPrivacyScore, adminProvisioning, removeLocalModels, streamSpeedEvidence, speedByHour, assistant, keysUsePools, extensions, keyCensorship, removeDiscoveryNews, privacyFilterExtension, sandboxes)
}

// sharedSignIn (step 42) adds the tables of the shared NeoLabs sign-in packages
// and moves live sessions into neolabs-go/sessionx. A session's sid is the same
// token digest the old table stored, so nobody is signed out. The old rows are
// removed so that rolling back to the Node.js server cannot bring back sessions
// revoked since; the table stays so that it still starts.
func sharedSignIn(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `
CREATE TABLE IF NOT EXISTS sessions (sid TEXT NOT NULL PRIMARY KEY, sess JSON NOT NULL, expire TEXT NOT NULL);
INSERT OR IGNORE INTO sessions (sid, sess, expire)
	SELECT token_hash,
		json_object('id', id, 'userId', user_id, 'ipAddress', ip_address, 'userAgent', user_agent),
		expires_at
	FROM user_sessions
	WHERE revoked_at IS NULL AND datetime(expires_at) > datetime('now');
DELETE FROM user_sessions;

ALTER TABLE user_two_factor ADD COLUMN last_totp_step INTEGER NOT NULL DEFAULT 0;

CREATE TABLE login_failures (account_key TEXT NOT NULL, kind TEXT NOT NULL, failed_at_ms INTEGER NOT NULL);
CREATE INDEX idx_login_failures_key ON login_failures(account_key, failed_at_ms);

CREATE TABLE user_webauthn_credentials (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	credential_id TEXT NOT NULL UNIQUE,
	public_key TEXT NOT NULL,
	counter INTEGER NOT NULL DEFAULT 0,
	rp_id TEXT NOT NULL,
	transports TEXT NOT NULL DEFAULT '[]',
	device_type TEXT,
	backed_up INTEGER NOT NULL DEFAULT 0,
	user_verified INTEGER NOT NULL DEFAULT 0,
	label TEXT NOT NULL,
	created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
	last_used_at TEXT
);
CREATE INDEX idx_user_webauthn_credentials_user ON user_webauthn_credentials(user_id, rp_id);
CREATE TABLE webauthn_challenges (
	id TEXT PRIMARY KEY,
	purpose TEXT NOT NULL CHECK (purpose IN ('registration', 'authentication')),
	user_id TEXT REFERENCES users(id) ON DELETE CASCADE,
	challenge TEXT NOT NULL,
	rp_id TEXT NOT NULL,
	expires_at TEXT NOT NULL
);

CREATE TABLE user_email_tokens (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	type TEXT NOT NULL,
	email TEXT NOT NULL,
	token_hash TEXT UNIQUE NOT NULL,
	created_at TEXT DEFAULT (datetime('now')),
	expires_at TEXT NOT NULL,
	consumed_at TEXT
);
CREATE TABLE user_qr_login_challenges (
	id TEXT PRIMARY KEY,
	poll_token_hash TEXT UNIQUE NOT NULL,
	approve_secret_hash TEXT NOT NULL,
	status TEXT DEFAULT 'pending',
	request_user_agent TEXT,
	request_ip_address TEXT,
	request_location_label TEXT,
	request_location_json TEXT DEFAULT '{}',
	request_metadata_json TEXT DEFAULT '{}',
	approved_by_user_id TEXT REFERENCES users(id) ON DELETE SET NULL,
	approved_session_hash TEXT,
	approved_metadata_json TEXT DEFAULT '{}',
	scanned_metadata_json TEXT DEFAULT '{}',
	expires_at TEXT NOT NULL,
	scanned_at TEXT,
	approved_at TEXT,
	claimed_at TEXT,
	created_at TEXT DEFAULT (datetime('now'))
);
`)
	if err != nil {
		return fmt.Errorf("schema: shared sign-in: %w", err)
	}
	return nil
}

// providerPrivateAllowed (step 43) records on each connection whether it may
// reach local and private addresses, decided when its destination was set.
// Before, that was worked out on every call from the space owner's role alone,
// so a member of the instance admin's team could point a connection of the
// admin's space at a host that redirects or rebinds inwards.
//
// Existing connections keep working where nothing says a member set them up:
// a connection in an admin's space is allowed when it has no recorded creator
// (it predates created_by_user_id, or came from the CLI or a pool link) or an
// admin created it. A connection a non-admin created stays public-only. Who
// last changed a base URL was never recorded, so that cannot be told apart.
func providerPrivateAllowed(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `
ALTER TABLE provider_accounts ADD COLUMN private_allowed INTEGER NOT NULL DEFAULT 0;
UPDATE provider_accounts SET private_allowed = 1
	WHERE user_id IN (SELECT id FROM users WHERE role = 'admin')
	AND (created_by_user_id IS NULL OR created_by_user_id IN (SELECT id FROM users WHERE role = 'admin'));
`)
	if err != nil {
		return fmt.Errorf("schema: provider private access: %w", err)
	}
	return nil
}

// Ensure prepares db for use: an empty database receives baseline.sql, an
// existing Node database gets PRAGMA user_version synchronised from
// schema_migrations and is verified against the baseline, then pending Go
// migrations run via dbx.Migrate (which also refuses a newer database).
func Ensure(ctx context.Context, db *sql.DB) error {
	empty, err := isEmpty(ctx, db)
	if err != nil {
		return err
	}
	if empty {
		if err := applyBaseline(ctx, db); err != nil {
			return err
		}
	} else {
		if err := syncLegacyUserVersion(ctx, db); err != nil {
			return err
		}
		if err := Verify(ctx, db); err != nil {
			return err
		}
	}
	return dbx.Migrate(ctx, db, Steps())
}

func isEmpty(ctx context.Context, db *sql.DB) (bool, error) {
	var n int
	err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_schema WHERE name NOT LIKE 'sqlite_%'`).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("schema: inspect database: %w", err)
	}
	return n == 0, nil
}

// syncLegacyUserVersion copies the Node bookkeeping into PRAGMA user_version.
// The Node.js server tracked migrations in schema_migrations only and never set
// the pragma, so a database it wrote looks version 0 to dbx.Migrate.
func syncLegacyUserVersion(ctx context.Context, db *sql.DB) error {
	var uv int
	if err := db.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&uv); err != nil {
		return fmt.Errorf("schema: read user_version: %w", err)
	}
	if uv > 0 {
		return nil
	}
	var hasTable int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_schema WHERE type='table' AND name='schema_migrations'`).Scan(&hasTable); err != nil {
		return fmt.Errorf("schema: inspect schema_migrations: %w", err)
	}
	if hasTable == 0 {
		return nil
	}
	var maxVer sql.NullInt64
	if err := db.QueryRowContext(ctx, `SELECT MAX(version) FROM schema_migrations`).Scan(&maxVer); err != nil {
		return fmt.Errorf("schema: read schema_migrations: %w", err)
	}
	if maxVer.Valid && int(maxVer.Int64) >= BaselineVersion() {
		if _, err := db.ExecContext(ctx, fmt.Sprintf(`PRAGMA user_version = %d`, BaselineVersion())); err != nil {
			return fmt.Errorf("schema: record version: %w", err)
		}
	}
	return nil
}

func applyBaseline(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("schema: begin: %w", err)
	}
	if _, err := tx.ExecContext(ctx, baseline); err != nil {
		tx.Rollback()
		return fmt.Errorf("schema: apply baseline: %w", err)
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf(`PRAGMA user_version = %d`, BaselineVersion())); err != nil {
		tx.Rollback()
		return fmt.Errorf("schema: record version: %w", err)
	}
	return tx.Commit()
}

// Verify checks that an existing database was migrated to at least the
// baseline version and has every baseline table and column.
func Verify(ctx context.Context, db *sql.DB) error {
	var version int
	if err := db.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&version); err != nil {
		return fmt.Errorf("schema: read user_version: %w", err)
	}
	if version < BaselineVersion() {
		return fmt.Errorf("schema: database is at version %d, this build needs %d; upgrade with the last NeoRouter 0.2 release first", version, BaselineVersion())
	}

	ref, err := sql.Open("sqlite", "file::memory:")
	if err != nil {
		return fmt.Errorf("schema: build reference: %w", err)
	}
	defer ref.Close()
	ref.SetMaxOpenConns(1)
	if _, err := ref.ExecContext(ctx, baseline); err != nil {
		return fmt.Errorf("schema: build reference: %w", err)
	}
	want, err := columns(ctx, ref)
	if err != nil {
		return err
	}
	have, err := columns(ctx, db)
	if err != nil {
		return err
	}

	// Tables that existed in baseline.sql and were intentionally dropped by a
	// later Go migration are absent on databases at or past that version.
	retiredTables := map[string]int{
		"local_models":   48,
		"discovery_news": 55,
	}

	var problems []string
	for table, cols := range want {
		if droppedAt, ok := retiredTables[table]; ok && version >= droppedAt {
			continue
		}
		got, ok := have[table]
		if !ok {
			problems = append(problems, "missing table "+table)
			continue
		}
		for c := range cols {
			if !got[c] {
				problems = append(problems, "missing column "+table+"."+c)
			}
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("schema: incompatible database: %s", strings.Join(problems, ", "))
	}
	return nil
}

func columns(ctx context.Context, db *sql.DB) (map[string]map[string]bool, error) {
	rows, err := db.QueryContext(ctx, `SELECT name FROM sqlite_schema WHERE type='table' AND name NOT LIKE 'sqlite_%'`)
	if err != nil {
		return nil, fmt.Errorf("schema: list tables: %w", err)
	}
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return nil, fmt.Errorf("schema: list tables: %w", err)
		}
		names = append(names, name)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("schema: list tables: %w", err)
	}
	out := make(map[string]map[string]bool, len(names))
	for _, table := range names {
		colRows, err := db.QueryContext(ctx, fmt.Sprintf(`PRAGMA table_info("%s")`, strings.ReplaceAll(table, `"`, `""`)))
		if err != nil {
			return nil, fmt.Errorf("schema: columns of %s: %w", table, err)
		}
		cols := map[string]bool{}
		for colRows.Next() {
			var cid int
			var name, colType string
			var notNull, pk int
			var dflt sql.NullString
			if err := colRows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
				colRows.Close()
				return nil, fmt.Errorf("schema: columns of %s: %w", table, err)
			}
			cols[name] = true
		}
		colRows.Close()
		if err := colRows.Err(); err != nil {
			return nil, fmt.Errorf("schema: columns of %s: %w", table, err)
		}
		out[table] = cols
	}
	return out, nil
}

// emailVerified (step 44) records when an account's address was proven by a
// confirmation link, for the shared email change. NeoRouter has always mailed
// password reset links to the address given at registration, so the addresses
// already stored count as confirmed.
func emailVerified(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `
ALTER TABLE users ADD COLUMN email_verified_at TEXT;
UPDATE users SET email_verified_at = strftime('%Y-%m-%dT%H:%M:%fZ','now') WHERE email <> '';
`)
	if err != nil {
		return fmt.Errorf("schema: email verified: %w", err)
	}
	return nil
}

// mailboxes (step 45) adds the email service: IMAP/SMTP mailboxes a user
// connects, and on each router key which of them it may use and how. A key
// without mail_access_json has no mail access.
func mailboxes(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `
CREATE TABLE mailboxes (
	id TEXT PRIMARY KEY,
	user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	created_by_user_id TEXT,
	name TEXT NOT NULL,
	email_address TEXT NOT NULL,
	display_name TEXT NOT NULL DEFAULT '',
	preset TEXT NOT NULL DEFAULT 'custom',
	username TEXT NOT NULL,
	secret_encrypted TEXT NOT NULL,
	imap_host TEXT NOT NULL,
	imap_port INTEGER NOT NULL,
	imap_security TEXT NOT NULL DEFAULT 'tls',
	smtp_host TEXT NOT NULL,
	smtp_port INTEGER NOT NULL,
	smtp_security TEXT NOT NULL DEFAULT 'tls',
	smtp_username TEXT,
	sent_folder TEXT,
	trash_folder TEXT,
	drafts_folder TEXT,
	enabled INTEGER NOT NULL DEFAULT 1,
	private_allowed INTEGER NOT NULL DEFAULT 0,
	last_checked_at TEXT,
	last_error TEXT,
	created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
	updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
);
CREATE INDEX idx_mailboxes_user ON mailboxes(user_id);
ALTER TABLE router_keys ADD COLUMN mail_access_json TEXT;
`)
	if err != nil {
		return fmt.Errorf("schema: mailboxes: %w", err)
	}
	return nil
}

// keyMinPrivacyScore (step 46) adds an optional minimum privacy score (0..10)
// to router keys so keys can restrict routing and model listing to sufficiently
// private models.
func keyMinPrivacyScore(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `
ALTER TABLE router_keys ADD COLUMN min_privacy_score INTEGER
	CHECK (min_privacy_score IS NULL OR (min_privacy_score >= 0 AND min_privacy_score <= 10));
`)
	if err != nil {
		return fmt.Errorf("schema: key min privacy score: %w", err)
	}
	return nil
}

// adminProvisioning (step 47) adds must_change_password on users and the
// shared single-use admin login links table.
func adminProvisioning(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx, `ALTER TABLE users ADD COLUMN must_change_password INTEGER NOT NULL DEFAULT 0;`); err != nil {
		return fmt.Errorf("schema: admin provisioning users: %w", err)
	}
	if _, err := tx.ExecContext(ctx, account.LoginTokensSchema); err != nil {
		return fmt.Errorf("schema: admin provisioning tokens: %w", err)
	}
	return nil
}

// removeLocalModels (step 48) drops the retired built-in local model hosting
// table, any neorouter_local provider accounts (cascading their models and
// limits), and the local_models_access setting.
func removeLocalModels(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `
DROP TABLE IF EXISTS local_models;
DELETE FROM provider_accounts WHERE definition_id = 'neorouter_local';
DELETE FROM settings WHERE key = 'local_models_access';
`)
	if err != nil {
		return fmt.Errorf("schema: remove local models: %w", err)
	}
	return nil
}

// streamSpeedEvidence (step 49) adds paired streaming measurements. Existing
// mixed speed statistics remain available, but are not treated as paired data.
func streamSpeedEvidence(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `
ALTER TABLE model_stats ADD COLUMN stream_ttft_ms REAL;
ALTER TABLE model_stats ADD COLUMN stream_tps REAL;
ALTER TABLE model_stats ADD COLUMN stream_speed_samples REAL NOT NULL DEFAULT 0;
ALTER TABLE model_stats ADD COLUMN stream_speed_at INTEGER NOT NULL DEFAULT 0;
`)
	if err != nil {
		return fmt.Errorf("schema: stream speed evidence: %w", err)
	}
	return nil
}

// speedByHour (step 50) keeps each model's speed per UTC hour of the day, so
// routing can expect a provider's busy hours.
func speedByHour(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx, `ALTER TABLE model_stats ADD COLUMN speed_hours_json TEXT NOT NULL DEFAULT '[]';`); err != nil {
		return fmt.Errorf("schema: speed by hour: %w", err)
	}
	return nil
}

// assistant (step 51) marks keys the server keeps for itself (the in-app
// assistant's key: one per owner, never deleted) and stores each person's
// assistant conversation per space.
func assistant(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `
ALTER TABLE router_keys ADD COLUMN system_role TEXT;
CREATE UNIQUE INDEX idx_router_keys_system ON router_keys(user_id, system_role) WHERE system_role IS NOT NULL;
CREATE TABLE assistant_threads (
	user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	owner_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	state_json TEXT NOT NULL,
	updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
	PRIMARY KEY (user_id, owner_id)
);
`)
	if err != nil {
		return fmt.Errorf("schema: assistant: %w", err)
	}
	return nil
}

// keysUsePools (step 52) lets every person's keys use their pools. Keys used to
// start on "own connections only", and a key made before its owner joined a
// pool could never reach a partner, so pools looked broken. Joining a pool is
// now the choice to use it; a key can still be set back to own connections.
// Pool partners' own inbound keys are left alone.
func keysUsePools(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx,
		`UPDATE router_keys SET pool_access = 'pool' WHERE pool_access = 'own' AND peer_link_id IS NULL`); err != nil {
		return fmt.Errorf("schema: keys use pools: %w", err)
	}
	return nil
}

// extensions (step 53) moves email into the extension system. A key's rights
// on extensions live in one JSON object by extension id, so a new extension
// needs no column of its own; the mail access a key had becomes its "mail"
// entry. Everyone who already used email (a mailbox, or a key with mail
// access) keeps it switched on. mail_access_json stays as it was but is no
// longer read.
func extensions(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `
ALTER TABLE router_keys ADD COLUMN extension_access_json TEXT;
UPDATE router_keys SET extension_access_json = json_object('mail', json(mail_access_json))
	WHERE mail_access_json IS NOT NULL AND json_valid(mail_access_json);
INSERT INTO user_settings (user_id, key, value)
	SELECT id, 'extension.mail.enabled', 'true' FROM users
	WHERE id IN (SELECT user_id FROM mailboxes)
	   OR id IN (SELECT user_id FROM router_keys WHERE mail_access_json IS NOT NULL)
	ON CONFLICT(user_id, key) DO NOTHING;
`)
	if err != nil {
		return fmt.Errorf("schema: extensions: %w", err)
	}
	return nil
}

// keyCensorship (step 54) adds an optional censorship range to router keys:
// the lowest and highest censorship level (strict, standard, relaxed,
// uncensored) a key routes to, like min_privacy_score. NULL leaves a side open.
func keyCensorship(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `
ALTER TABLE router_keys ADD COLUMN min_censorship TEXT
	CHECK (min_censorship IS NULL OR min_censorship IN ('strict', 'standard', 'relaxed', 'uncensored'));
ALTER TABLE router_keys ADD COLUMN max_censorship TEXT
	CHECK (max_censorship IS NULL OR max_censorship IN ('strict', 'standard', 'relaxed', 'uncensored'));
`)
	if err != nil {
		return fmt.Errorf("schema: key censorship: %w", err)
	}
	return nil
}

// removeDiscoveryNews (step 55) drops the retired free-model news feed.
func removeDiscoveryNews(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx, `DROP TABLE IF EXISTS discovery_news`); err != nil {
		return fmt.Errorf("remove discovery news: %w", err)
	}
	return nil
}

// privacyFilterExtension (step 56) turns the old admin switch of the local
// privacy filter into that extension's availability, so it stays on where an
// admin had turned it on.
func privacyFilterExtension(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx, `
		INSERT OR IGNORE INTO settings (key, value)
		SELECT 'extension.privacy_filter.availability', '"everyone"' FROM settings
		WHERE key = 'privacy_model_enabled' AND value = 'true';
		DELETE FROM settings WHERE key = 'privacy_model_enabled'`); err != nil {
		return fmt.Errorf("move the privacy filter switch: %w", err)
	}
	return nil
}

// sandboxes (step 57) adds cloud sandbox leases, resource-allowance usage
// tracking (vCPU-hours and USD credit), self-learning auto-stop profiles, and
// opt-in sandbox / per-service access on router keys.
func sandboxes(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `
CREATE TABLE sandboxes (
	id TEXT PRIMARY KEY,
	user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	router_key_id TEXT REFERENCES router_keys(id) ON DELETE SET NULL,
	account_id TEXT REFERENCES provider_accounts(id) ON DELETE SET NULL,
	definition_id TEXT NOT NULL,
	upstream_id TEXT NOT NULL,
	status TEXT NOT NULL,
	image TEXT NOT NULL DEFAULT '',
	vcpus REAL NOT NULL DEFAULT 2,
	memory_mib INTEGER NOT NULL DEFAULT 2048,
	idle_timeout_sec INTEGER NOT NULL DEFAULT 600,
	max_lifetime_sec INTEGER NOT NULL DEFAULT 7200,
	created_at INTEGER NOT NULL,
	last_activity_at INTEGER NOT NULL,
	stopped_at INTEGER,
	last_accrued_at INTEGER NOT NULL,
	accrued_vcpu_sec REAL NOT NULL DEFAULT 0,
	accrued_mem_gib_sec REAL NOT NULL DEFAULT 0,
	accrued_cost_usd REAL NOT NULL DEFAULT 0,
	is_free INTEGER NOT NULL DEFAULT 1,
	command_count INTEGER NOT NULL DEFAULT 0,
	last_exec_duration_ms INTEGER NOT NULL DEFAULT 0,
	autostop_mode TEXT NOT NULL DEFAULT 'smart',
	autostop_reason TEXT NOT NULL DEFAULT '',
	stop_reason TEXT,
	error_message TEXT,
	meta_json TEXT NOT NULL DEFAULT '{}'
);
CREATE INDEX idx_sandboxes_user_status ON sandboxes(user_id, status, created_at);
CREATE INDEX idx_sandboxes_key_status ON sandboxes(router_key_id, status);
CREATE INDEX idx_sandboxes_active_reap ON sandboxes(status, last_activity_at);

CREATE TABLE account_resource_usage (
	account_id TEXT NOT NULL REFERENCES provider_accounts(id) ON DELETE CASCADE,
	period_key TEXT NOT NULL,
	vcpu_seconds REAL NOT NULL DEFAULT 0,
	memory_gib_seconds REAL NOT NULL DEFAULT 0,
	estimated_usd REAL NOT NULL DEFAULT 0,
	updated_at INTEGER NOT NULL,
	PRIMARY KEY (account_id, period_key)
);

CREATE TABLE sandbox_activity_profiles (
	user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	scope_key TEXT NOT NULL,
	sample_count INTEGER NOT NULL DEFAULT 0,
	session_count INTEGER NOT NULL DEFAULT 0,
	orphan_count INTEGER NOT NULL DEFAULT 0,
	gap_ewma_sec REAL NOT NULL DEFAULT 0,
	gap_ewmvar_sec REAL NOT NULL DEFAULT 0,
	gap_p95_sec REAL NOT NULL DEFAULT 0,
	avg_cmds_per_session REAL NOT NULL DEFAULT 0,
	saved_vcpu_sec REAL NOT NULL DEFAULT 0,
	updated_at INTEGER NOT NULL,
	PRIMARY KEY (user_id, scope_key)
);

ALTER TABLE router_keys ADD COLUMN sandbox_access_json TEXT;
ALTER TABLE router_keys ADD COLUMN service_access_json TEXT;
`)
	if err != nil {
		return fmt.Errorf("schema: sandboxes: %w", err)
	}
	return nil
}
