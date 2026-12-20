package pools

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

func TestSharedAccountsAbortOnIncompleteSourceList(t *testing.T) {
	db, err := dbx.Open(t.Context(), filepath.Join(t.TempDir(), "shares.sqlite3"), dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// The first row is valid; the second simulates a database error while
	// stepping the result set, rather than a failure to prepare the query.
	_, err = db.W.Exec(`CREATE VIEW provider_accounts(id,user_id,definition_id) AS
 SELECT 'first','owner','fixture' UNION ALL
 SELECT json_extract('invalid json', '$'),'owner','fixture'`)
	if err != nil {
		t.Fatal(err)
	}
	err = New(db).setSharedAccounts(t.Context(), "owner", "pool", []string{"first"}, nil)
	if err == nil || !strings.Contains(err.Error(), "malformed JSON") {
		t.Fatalf("want source iteration error before any sharing changes, got %v", err)
	}
}
