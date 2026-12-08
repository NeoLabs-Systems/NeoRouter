package routerkeys

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

// SystemAssistant is the role of the key the in-app assistant runs on.
const SystemAssistant = "assistant"

// errSystemKeyExpiry refuses an expiry date on a key the server keeps for itself.
var errSystemKeyExpiry = httpserver.New(http.StatusBadRequest, "SYSTEM_KEY",
	"NeoRouter uses this key itself, so it cannot expire.")

// System returns the owner's key for role, creating it with in the first time.
// Such a key shows in the owner's list and can be changed like any other, but
// never revoked, deleted or given an expiry date.
func (k *Keys) System(ownerID, role string, in Input) (*Row, error) {
	if row, err := k.systemRow(ownerID, role); err != nil || row != nil {
		return row, err
	}
	created, _, err := k.Create(ownerID, in, "", nil)
	if err != nil {
		return nil, err
	}
	res, err := k.DB.W.ExecContext(context.Background(),
		`UPDATE router_keys SET system_role = ? WHERE id = ?
		 AND NOT EXISTS (SELECT 1 FROM router_keys WHERE user_id = ? AND system_role = ?)`,
		role, created.ID, ownerID, role)
	if err != nil {
		return nil, fmt.Errorf("routerkeys: mark system key: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		// Another request made it first: keep theirs.
		if _, err := k.DB.W.ExecContext(context.Background(), `DELETE FROM router_keys WHERE id = ?`, created.ID); err != nil {
			return nil, fmt.Errorf("routerkeys: drop duplicate system key: %w", err)
		}
	}
	row, err := k.systemRow(ownerID, role)
	if err == nil && row == nil {
		err = errors.New("routerkeys: system key vanished")
	}
	return row, err
}

func (k *Keys) systemRow(ownerID, role string) (*Row, error) {
	row, err := scanRow(k.DB.R.QueryRowContext(context.Background(),
		`SELECT `+rowColumns+` FROM router_keys k WHERE k.user_id = ? AND k.system_role = ?`, ownerID, role).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("routerkeys: read system key: %w", err)
	}
	return row, nil
}
