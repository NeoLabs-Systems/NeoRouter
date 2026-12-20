package routing

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

func TestSlotInitializationRejectsIncompleteObservationSet(t *testing.T) {
	for _, tc := range []struct {
		name, tail string
		canceled   bool
	}{
		{"canceled", "'first'", true},
		{"bad id", "NULL", false},
		{"interrupted read", "json_extract('invalid json', '$')", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, err := dbx.Open(t.Context(), filepath.Join(t.TempDir(), "slots.sqlite3"), dbx.Options{})
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			// A good first row makes this an incomplete scan, not an empty database.
			if _, err = db.W.Exec("CREATE VIEW provider_accounts(id,prepaid,enabled) AS SELECT 'first',3,1 UNION ALL SELECT " + tc.tail + ",3,1"); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if tc.canceled {
				cancel()
			}
			svc := New(Options{DB: db})
			err = svc.Initialize(ctx)
			if err == nil || tc.canceled && !errors.Is(err, context.Canceled) {
				t.Fatalf("Initialize returned %v", err)
			}
			if len(svc.slots.states) != 0 {
				t.Fatal("published incomplete observation set")
			}
		})
	}
}
