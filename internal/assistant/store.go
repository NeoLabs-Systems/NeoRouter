package assistant

import (
	"context"
	"database/sql"
	"errors"

	"github.com/NeoLabs-Systems/neolabs-go/agent/host"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

// store keeps a conversation per person and space in assistant_threads.
type store struct{ db *dbx.DB }

func (s store) Load(ctx context.Context, key host.Key) ([]byte, error) {
	var raw string
	err := s.db.R.QueryRowContext(ctx,
		`SELECT state_json FROM assistant_threads WHERE user_id = ? AND owner_id = ?`, key.User, key.Scope).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return []byte(raw), err
}

func (s store) Save(ctx context.Context, key host.Key, row []byte) error {
	_, err := s.db.W.ExecContext(ctx,
		`INSERT INTO assistant_threads (user_id, owner_id, state_json) VALUES (?, ?, ?)
		 ON CONFLICT (user_id, owner_id) DO UPDATE SET state_json = excluded.state_json,
		 updated_at = strftime('%Y-%m-%dT%H:%M:%fZ','now')`,
		key.User, key.Scope, string(row))
	return err
}

func (s store) Delete(ctx context.Context, key host.Key) error {
	_, err := s.db.W.ExecContext(ctx,
		`DELETE FROM assistant_threads WHERE user_id = ? AND owner_id = ?`, key.User, key.Scope)
	return err
}
