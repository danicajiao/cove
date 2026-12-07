package handler

// Database test for PGStore.SignalsByBusiness. It needs a Postgres with the
// cove-directory and cove-catalog migrations applied, and skips unless
// COVE_DIRECTORY_TEST_DATABASE_URL is set. It adds its own rows under fresh IDs
// and removes them afterwards.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func newTestUUID(t *testing.T) string {
	t.Helper()
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	h := hex.EncodeToString(b)
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

func TestPGStore_SignalsByBusinessReadsBusinessID(t *testing.T) {
	dsn := os.Getenv("COVE_DIRECTORY_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("COVE_DIRECTORY_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(db.Close)

	businessID, signalID := newTestUUID(t), newTestUUID(t)
	t.Cleanup(func() {
		_, _ = db.Exec(ctx, `DELETE FROM catalog.entity_signals WHERE signal_id = $1`, signalID)
		_, _ = db.Exec(ctx, `DELETE FROM catalog.signals WHERE id = $1`, signalID)
		_, _ = db.Exec(ctx, `DELETE FROM directory.businesses WHERE id = $1`, businessID)
	})

	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO directory.businesses (id, name) VALUES ($1, 'Signal test')`, []any{businessID}},
		{`INSERT INTO catalog.signals (id, code, name, verification_method) VALUES ($1, $2, 'Test signal', 'manual_review')`, []any{signalID, "test_" + signalID}},
		{`INSERT INTO catalog.entity_signals (signal_id, business_id, status) VALUES ($1, $2, 'verified')`, []any{signalID, businessID}},
	} {
		if _, err := db.Exec(ctx, q.sql, q.args...); err != nil {
			t.Fatalf("exec %q: %v", q.sql, err)
		}
	}

	byBusiness, err := NewPGStore(db).SignalsByBusiness(ctx, []string{businessID})
	if err != nil {
		t.Fatalf("SignalsByBusiness: %v", err)
	}
	signals := byBusiness[businessID]
	if len(byBusiness) != 1 || len(signals) != 1 || signals[0].Name != "Test signal" || signals[0].Status != "verified" {
		t.Errorf("signals = %+v, want the one verified Test signal", signals)
	}
}
