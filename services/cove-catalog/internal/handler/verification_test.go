package handler

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/danicajiao/cove/packages/entity"
)

// fakeVerificationDB answers the verification query with one row, or err,
// and records what it was asked.
type fakeVerificationDB struct {
	row  entity.VerificationRow
	err  error
	sql  string
	args []any
}

func (f *fakeVerificationDB) QueryRow(_ context.Context, sql string, args ...any) pgx.Row {
	f.sql, f.args = sql, args
	return fakeRow{f}
}

type fakeRow struct{ db *fakeVerificationDB }

func (r fakeRow) Scan(dest ...any) error {
	if r.db.err != nil {
		return r.db.err
	}
	if len(dest) != 4 {
		return errors.New("want 4 scan targets")
	}
	*dest[0].(*bool) = r.db.row.Claimed
	*dest[1].(*int) = r.db.row.Count
	*dest[2].(**time.Time) = r.db.row.LastConfirmedAt
	*dest[3].(*bool) = r.db.row.ConfirmedByMe
	return nil
}

// The handler asks cove-directory's item query for the item, the caller's
// X-Cove-Uid and the start of the 6-month window.
func TestItemVerification_QueriesTheSharedRule(t *testing.T) {
	db := &fakeVerificationDB{}
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	if _, err := itemVerification(context.Background(), db, testItemID, "firebase-uid-1", now); err != nil {
		t.Fatal(err)
	}
	if db.sql != entity.ItemVerificationSQL {
		t.Errorf("query is not entity.ItemVerificationSQL:\n%s", db.sql)
	}
	if len(db.args) != 3 || db.args[0] != testItemID || db.args[1] != "firebase-uid-1" {
		t.Fatalf("args = %v, want the item, the auth UID and the window start", db.args)
	}
	if since, ok := db.args[2].(time.Time); !ok || !since.Equal(time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)) {
		t.Errorf("window start = %v, want 6 months before now", db.args[2])
	}
}

func TestItemVerification_Levels(t *testing.T) {
	last := time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC)
	for _, tc := range []struct {
		name string
		row  entity.VerificationRow
		want entity.Verification
	}{
		{"no confirmations", entity.VerificationRow{},
			entity.Verification{Level: entity.LevelCommunityAdded}},
		{"two, mine among them", entity.VerificationRow{Count: 2, LastConfirmedAt: &last, ConfirmedByMe: true},
			entity.Verification{Level: entity.LevelCommunityAdded, ConfirmationCount: 2, LastConfirmedAt: &last, ConfirmedByMe: true}},
		{"three", entity.VerificationRow{Count: 3, LastConfirmedAt: &last},
			entity.Verification{Level: entity.LevelCommunityVerified, ConfirmationCount: 3, LastConfirmedAt: &last}},
		{"maker claimed", entity.VerificationRow{Claimed: true, Count: 1, LastConfirmedAt: &last},
			entity.Verification{Level: entity.LevelBusinessVerified, ConfirmationCount: 1, LastConfirmedAt: &last}},
	} {
		got, err := itemVerification(context.Background(), &fakeVerificationDB{row: tc.row}, testItemID, "", time.Now())
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got.Level != tc.want.Level || got.ConfirmationCount != tc.want.ConfirmationCount ||
			got.LastConfirmedAt != tc.want.LastConfirmedAt || got.ConfirmedByMe != tc.want.ConfirmedByMe {
			t.Errorf("%s: %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

// An item the query doesn't find is the handler's 404.
func TestItemVerification_NotFound(t *testing.T) {
	_, err := itemVerification(context.Background(), &fakeVerificationDB{err: pgx.ErrNoRows}, testItemID, "", time.Now())
	if !isNotFound(err) {
		t.Errorf("err = %v, want pgx.ErrNoRows", err)
	}
}

// Item detail always sends verification, in cove-directory's shape.
func TestItemDetail_VerificationJSON(t *testing.T) {
	b, err := json.Marshal(itemDetail{Verification: entity.VerificationRow{}.Verification()})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if want := `{"level":"community_added","confirmation_count":0,"confirmed_by_me":false}`; string(got["verification"]) != want {
		t.Errorf("verification = %s, want %s", got["verification"], want)
	}

	last := time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC)
	b, _ = json.Marshal(itemDetail{Verification: entity.VerificationRow{Count: 3, LastConfirmedAt: &last, ConfirmedByMe: true}.Verification()})
	if !strings.Contains(string(b), `"verification":{"level":"community_verified","confirmation_count":3,`+
		`"last_confirmed_at":"2026-12-01T09:30:00Z","confirmed_by_me":true}`) {
		t.Errorf("detail = %s", b)
	}
}
