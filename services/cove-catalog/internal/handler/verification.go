package handler

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/danicajiao/cove/packages/entity"
)

// rowQuerier is the part of *pgxpool.Pool that itemVerification uses, so
// tests can stand in for the database.
type rowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// itemVerification reads an item's verification for the caller, at now.
//
// The query and the level rule are cove-directory's (entity.ItemVerificationSQL
// and entity.VerificationRow), so item detail here and cove-directory's item
// confirm response always agree. An item counts only its own confirmations:
// independent ones (directory.independent_confirmations), from the last 6
// months and after its latest upheld report. It is Business verified when its
// maker is claimed.
//
// authUID is the caller's X-Cove-Uid. confirmed_by_me matches it to the
// caller's profile through profile.users, so it is false for a guest (guests
// can't confirm) and for a caller with no profile. pgx.ErrNoRows means the
// item isn't there.
func itemVerification(ctx context.Context, db rowQuerier, itemID, authUID string, now time.Time) (entity.Verification, error) {
	var row entity.VerificationRow
	err := db.QueryRow(ctx, entity.ItemVerificationSQL, itemID, authUID, entity.ConfirmationsSince(now)).Scan(row.Dest()...)
	if err != nil {
		return entity.Verification{}, err
	}
	return row.Verification(), nil
}
