package sandbox

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"

	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

// Record is one persisted row in the sandboxes table.
type Record struct {
	ID                 string
	UserID             string
	RouterKeyID        *string
	AccountID          *string
	DefinitionID       string
	UpstreamID         string
	Status             string
	Image              string
	VCPUs              float64
	MemoryMiB          int
	IdleTimeoutSec     int
	MaxLifetimeSec     int
	CreatedAt          int64
	LastActivityAt     int64
	StoppedAt          *int64
	LastAccruedAt      int64
	AccruedVCPUSec     float64
	AccruedMemGiBSec   float64
	AccruedCostUSD     float64
	IsFree             bool
	CommandCount       int
	LastExecDurationMS int64
	AutoStopMode       string
	AutoStopReason     string
	StopReason         *string
	ErrorMessage       *string
	MetaJSON           string
}

// ResourceUsage is one account's tracked resource consumption for a period.
type ResourceUsage struct {
	VCPUSeconds      float64
	MemoryGiBSeconds float64
	EstimatedUSD     float64
	UpdatedAt        int64
}

func newSandboxID() (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("sandbox: generate id: %w", err)
	}
	return "sbx_" + hex.EncodeToString(buf), nil
}

const sandboxColumns = `id, user_id, router_key_id, account_id, definition_id, upstream_id, status, image,
	vcpus, memory_mib, idle_timeout_sec, max_lifetime_sec, created_at, last_activity_at, stopped_at,
	last_accrued_at, accrued_vcpu_sec, accrued_mem_gib_sec, accrued_cost_usd, is_free,
	command_count, last_exec_duration_ms, autostop_mode, autostop_reason, stop_reason,
	error_message, meta_json`

func scanRecord(scan func(...any) error) (*Record, error) {
	var r Record
	var routerKeyID, accountID, stopReason, errorMessage sql.NullString
	var stoppedAt sql.NullInt64
	var isFree int
	if err := scan(
		&r.ID, &r.UserID, &routerKeyID, &accountID, &r.DefinitionID, &r.UpstreamID, &r.Status, &r.Image,
		&r.VCPUs, &r.MemoryMiB, &r.IdleTimeoutSec, &r.MaxLifetimeSec, &r.CreatedAt, &r.LastActivityAt, &stoppedAt,
		&r.LastAccruedAt, &r.AccruedVCPUSec, &r.AccruedMemGiBSec, &r.AccruedCostUSD, &isFree,
		&r.CommandCount, &r.LastExecDurationMS, &r.AutoStopMode, &r.AutoStopReason, &stopReason,
		&errorMessage, &r.MetaJSON,
	); err != nil {
		return nil, err
	}
	r.RouterKeyID = nullStrPtr(routerKeyID)
	r.AccountID = nullStrPtr(accountID)
	r.StopReason = nullStrPtr(stopReason)
	r.ErrorMessage = nullStrPtr(errorMessage)
	if stoppedAt.Valid {
		v := stoppedAt.Int64
		r.StoppedAt = &v
	}
	r.IsFree = isFree != 0
	return &r, nil
}

func nullStrPtr(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	s := v.String
	return &s
}

func (s *Service) insertRecord(ctx context.Context, r *Record) error {
	isFree := 0
	if r.IsFree {
		isFree = 1
	}
	if r.MetaJSON == "" {
		r.MetaJSON = "{}"
	}
	if r.AutoStopMode == "" {
		r.AutoStopMode = AutoStopSmart
	}
	_, err := s.db.W.ExecContext(ctx, `INSERT INTO sandboxes (`+sandboxColumns+`)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.ID, r.UserID, r.RouterKeyID, r.AccountID, r.DefinitionID, r.UpstreamID, r.Status, r.Image,
		r.VCPUs, r.MemoryMiB, r.IdleTimeoutSec, r.MaxLifetimeSec, r.CreatedAt, r.LastActivityAt, r.StoppedAt,
		r.LastAccruedAt, r.AccruedVCPUSec, r.AccruedMemGiBSec, r.AccruedCostUSD, isFree,
		r.CommandCount, r.LastExecDurationMS, r.AutoStopMode, r.AutoStopReason, r.StopReason,
		r.ErrorMessage, r.MetaJSON)
	if err != nil {
		return fmt.Errorf("sandbox: insert record: %w", err)
	}
	return nil
}

func (s *Service) findForKey(ctx context.Context, userID, keyID, id string) (*Record, error) {
	rec, err := scanRecord(s.db.R.QueryRowContext(ctx,
		`SELECT `+sandboxColumns+` FROM sandboxes WHERE id = ? AND user_id = ? AND router_key_id = ?`,
		id, userID, keyID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, httpserver.New(http.StatusNotFound, "SANDBOX_NOT_FOUND", fmt.Sprintf("No sandbox %s.", id))
	}
	if err != nil {
		return nil, fmt.Errorf("sandbox: read record: %w", err)
	}
	return rec, nil
}

func (s *Service) findForUser(ctx context.Context, userID, id string) (*Record, error) {
	rec, err := scanRecord(s.db.R.QueryRowContext(ctx,
		`SELECT `+sandboxColumns+` FROM sandboxes WHERE id = ? AND user_id = ?`,
		id, userID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, httpserver.New(http.StatusNotFound, "SANDBOX_NOT_FOUND", fmt.Sprintf("No sandbox %s.", id))
	}
	if err != nil {
		return nil, fmt.Errorf("sandbox: read record: %w", err)
	}
	return rec, nil
}

func (s *Service) listForKey(ctx context.Context, userID, keyID string, includeStopped bool) ([]Record, error) {
	query := `SELECT ` + sandboxColumns + ` FROM sandboxes WHERE user_id = ? AND router_key_id = ?`
	if !includeStopped {
		query += ` AND status IN ('starting', 'running')`
	}
	query += ` ORDER BY created_at DESC LIMIT 100`
	return s.queryRecords(ctx, query, userID, keyID)
}

func (s *Service) listActiveForUser(ctx context.Context, userID string) ([]Record, error) {
	return s.queryRecords(ctx,
		`SELECT `+sandboxColumns+` FROM sandboxes WHERE user_id = ? AND status IN ('starting', 'running') ORDER BY created_at DESC`,
		userID)
}

func (s *Service) listAllActive(ctx context.Context) ([]Record, error) {
	return s.queryRecords(ctx,
		`SELECT `+sandboxColumns+` FROM sandboxes WHERE status IN ('starting', 'running') ORDER BY last_activity_at ASC`)
}

func (s *Service) queryRecords(ctx context.Context, query string, args ...any) ([]Record, error) {
	rows, err := s.db.R.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("sandbox: list records: %w", err)
	}
	defer rows.Close()
	out := []Record{}
	for rows.Next() {
		rec, err := scanRecord(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("sandbox: scan record: %w", err)
		}
		out = append(out, *rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("sandbox: list records: %w", err)
	}
	return out, nil
}

func (s *Service) activeCountForUser(ctx context.Context, userID string) (int, error) {
	var n int
	if err := s.db.R.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sandboxes WHERE user_id = ? AND status IN ('starting', 'running')`, userID).Scan(&n); err != nil {
		return 0, fmt.Errorf("sandbox: count active: %w", err)
	}
	return n, nil
}

func (s *Service) activeCountByAccount(ctx context.Context, userID string) (map[string]int, error) {
	rows, err := s.db.R.QueryContext(ctx,
		`SELECT account_id, COUNT(*) FROM sandboxes WHERE user_id = ? AND status IN ('starting', 'running') AND account_id IS NOT NULL GROUP BY account_id`, userID)
	if err != nil {
		return nil, fmt.Errorf("sandbox: count active by account: %w", err)
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var accountID string
		var count int
		if err := rows.Scan(&accountID, &count); err != nil {
			return nil, fmt.Errorf("sandbox: scan active by account: %w", err)
		}
		out[accountID] = count
	}
	return out, rows.Err()
}

func (s *Service) touchActivity(ctx context.Context, id string, atMS int64) error {
	_, err := s.db.W.ExecContext(ctx,
		`UPDATE sandboxes SET last_activity_at = CASE WHEN last_activity_at < ? THEN ? ELSE last_activity_at END WHERE id = ?`,
		atMS, atMS, id)
	return err
}

func (s *Service) touchActivityAdaptive(ctx context.Context, rec *Record, atMS, execDurationMS int64, idleSec int, mode, reason string) error {
	nextCount := rec.CommandCount + 1
	_, err := s.db.W.ExecContext(ctx,
		`UPDATE sandboxes SET
			last_activity_at = CASE WHEN last_activity_at < ? THEN ? ELSE last_activity_at END,
			command_count = ?,
			last_exec_duration_ms = ?,
			idle_timeout_sec = ?,
			autostop_mode = ?,
			autostop_reason = ?
		WHERE id = ?`,
		atMS, atMS, nextCount, execDurationMS, idleSec, mode, reason, rec.ID)
	if err == nil {
		if atMS > rec.LastActivityAt {
			rec.LastActivityAt = atMS
		}
		rec.CommandCount = nextCount
		rec.LastExecDurationMS = execDurationMS
		rec.IdleTimeoutSec = idleSec
		rec.AutoStopMode = mode
		rec.AutoStopReason = reason
	}
	return err
}

func (s *Service) markStopped(ctx context.Context, id, status, reason string, errMsg *string, nowMS int64) error {
	_, err := s.db.W.ExecContext(ctx,
		`UPDATE sandboxes SET status = ?, stopped_at = ?, stop_reason = ?, error_message = ? WHERE id = ?`,
		status, nowMS, reason, errMsg, id)
	if err != nil {
		return fmt.Errorf("sandbox: mark stopped: %w", err)
	}
	return nil
}

func (s *Service) accountUsage(ctx context.Context, accountID, periodKey string) (ResourceUsage, error) {
	var u ResourceUsage
	err := s.db.R.QueryRowContext(ctx,
		`SELECT vcpu_seconds, memory_gib_seconds, estimated_usd, updated_at FROM account_resource_usage WHERE account_id = ? AND period_key = ?`,
		accountID, periodKey).Scan(&u.VCPUSeconds, &u.MemoryGiBSeconds, &u.EstimatedUSD, &u.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return ResourceUsage{}, nil
	}
	if err != nil {
		return ResourceUsage{}, fmt.Errorf("sandbox: read resource usage: %w", err)
	}
	return u, nil
}

// recordAccrual atomically advances a sandbox's accrued totals and adds the
// delta to account_resource_usage.
func (s *Service) recordAccrual(ctx context.Context, rec *Record, periodKey string, deltaVCPUSec, deltaMemGiBSec, deltaCostUSD float64, nowMS int64) error {
	tx, err := s.db.W.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("sandbox: begin accrual: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE sandboxes SET last_accrued_at = ?, accrued_vcpu_sec = accrued_vcpu_sec + ?,
			accrued_mem_gib_sec = accrued_mem_gib_sec + ?, accrued_cost_usd = accrued_cost_usd + ?
		WHERE id = ?`,
		nowMS, deltaVCPUSec, deltaMemGiBSec, deltaCostUSD, rec.ID); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("sandbox: update sandbox accrual: %w", err)
	}
	if rec.AccountID != nil && *rec.AccountID != "" && periodKey != "" {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO account_resource_usage (account_id, period_key, vcpu_seconds, memory_gib_seconds, estimated_usd, updated_at)
			VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT(account_id, period_key) DO UPDATE SET
				vcpu_seconds = account_resource_usage.vcpu_seconds + excluded.vcpu_seconds,
				memory_gib_seconds = account_resource_usage.memory_gib_seconds + excluded.memory_gib_seconds,
				estimated_usd = account_resource_usage.estimated_usd + excluded.estimated_usd,
				updated_at = excluded.updated_at`,
			*rec.AccountID, periodKey, deltaVCPUSec, deltaMemGiBSec, deltaCostUSD, nowMS); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("sandbox: update account resource usage: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("sandbox: commit accrual: %w", err)
	}
	rec.LastAccruedAt = nowMS
	rec.AccruedVCPUSec += deltaVCPUSec
	rec.AccruedMemGiBSec += deltaMemGiBSec
	rec.AccruedCostUSD += deltaCostUSD
	return nil
}
