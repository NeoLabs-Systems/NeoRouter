package catalog

import (
	"context"
	"errors"
	"testing"
)

func TestCanceledCanonicalReadIsNotReportedAsASuccess(t *testing.T) {
	env := newTestEnv(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := env.svc.Metadata.RecomputeCanonical(ctx, "fixture"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled refresh, got %v", err)
	}
	var rows int
	if err := env.db.R.QueryRow("SELECT count(*) FROM model_metadata WHERE canonical_id='fixture'").Scan(&rows); err != nil || rows != 0 {
		t.Fatalf("failed read persisted %d rows: %v", rows, err)
	}
}
