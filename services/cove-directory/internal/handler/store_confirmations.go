package handler

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/danicajiao/cove/packages/entity"
)

// PageKind is the kind of page a confirmation is for.
type PageKind string

// The pages people can confirm.
const (
	PageBusiness PageKind = "business"
	PagePlace    PageKind = "place"
	PageItem     PageKind = "item"
)

// CallerRow is the profile of the person making a request.
type CallerRow struct {
	// ID is profile.users.id.
	ID string
	// CreatedAt is when the profile was created. Each confirmation keeps a
	// copy, so accounts under 7 days old don't count.
	CreatedAt time.Time
}

// Caller implements Store.
func (s *PGStore) Caller(ctx context.Context, authUID string) (CallerRow, error) {
	var id pgtype.UUID
	var c CallerRow
	err := s.DB.QueryRow(ctx,
		`SELECT id, created_at FROM profile.users WHERE auth_uid = $1`, authUID,
	).Scan(&id, &c.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return CallerRow{}, ErrNotFound
	}
	if err != nil {
		return CallerRow{}, err
	}
	c.ID = formatUUID(id)
	return c, nil
}

// confirmSQL inserts a confirmation of a listed page, selecting the page so
// that an unlisted or unknown one inserts nothing. Confirming again moves
// confirmed_at and refreshes the copied account age.
var confirmSQL = map[PageKind]string{
	PageBusiness: `
INSERT INTO directory.confirmations (user_id, account_created_at, business_id)
SELECT $2::uuid, $3::timestamptz, b.id
FROM   directory.businesses b
WHERE  b.id = $1 AND ` + entity.BusinessListed + `
ON CONFLICT (user_id, business_id) DO UPDATE
SET    confirmed_at = now(), method = EXCLUDED.method, account_created_at = EXCLUDED.account_created_at`,
	PagePlace: `
INSERT INTO directory.confirmations (user_id, account_created_at, place_id)
SELECT $2::uuid, $3::timestamptz, pl.id
FROM   directory.places pl
WHERE  pl.id = $1 AND ` + entity.PlaceListed + `
ON CONFLICT (user_id, place_id) DO UPDATE
SET    confirmed_at = now(), method = EXCLUDED.method, account_created_at = EXCLUDED.account_created_at`,
	// item_id has no foreign key (catalog migrates after directory), so the
	// item is checked here.
	PageItem: `
INSERT INTO directory.confirmations (user_id, account_created_at, item_id)
SELECT $2::uuid, $3::timestamptz, i.id
FROM   catalog.items i
JOIN   directory.businesses mk ON mk.id = i.business_id
WHERE  i.id = $1 AND ` + entity.ItemListed + `
ON CONFLICT (user_id, item_id) DO UPDATE
SET    confirmed_at = now(), method = EXCLUDED.method, account_created_at = EXCLUDED.account_created_at`,
}

// Confirm implements Store.
func (s *PGStore) Confirm(ctx context.Context, kind PageKind, pageID string, caller CallerRow) error {
	q, ok := confirmSQL[kind]
	if !ok {
		return fmt.Errorf("unknown page kind %q", kind)
	}
	tag, err := s.DB.Exec(ctx, q, pageID, caller.ID, caller.CreatedAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// pageVerificationSQL reads a place's or an item's verification: $1 the
// page, $2 the caller's auth UID, $3 the window's start. column is the
// confirmation column for the page; claimed and from give whether it's
// claimed and the rows that decide it.
func pageVerificationSQL(column, claimed, from string) string {
	return `
WITH report AS (
    SELECT max(upheld_at) AS at
    FROM   directory.upheld_reports
    WHERE  ` + column + ` = $1
),
counted AS (
    SELECT c.confirmed_at
    FROM   directory.independent_confirmations c, report r
    WHERE  c.` + column + ` = $1 AND c.confirmed_at >= $3
      AND  (r.at IS NULL OR c.confirmed_at > r.at)
)
SELECT ` + claimed + `,
       (SELECT count(*) FROM counted),
       (SELECT max(confirmed_at) FROM counted),
       EXISTS (
           SELECT 1
           FROM   directory.confirmations c
           JOIN   profile.users u ON u.id = c.user_id
           WHERE  c.` + column + ` = $1 AND u.auth_uid = $2
       )
` + from
}

// A place is claimed when it or its operator is.
var placeVerificationSQL = pageVerificationSQL("place_id",
	`pl.claimed_at IS NOT NULL OR op.claimed_at IS NOT NULL`, `
FROM   directory.places pl
JOIN   directory.businesses op ON op.id = pl.operated_by
WHERE  pl.id = $1`)

// An item is claimed through its maker.
var itemVerificationSQL = pageVerificationSQL("item_id",
	`mk.claimed_at IS NOT NULL`, `
FROM   catalog.items i
JOIN   directory.businesses mk ON mk.id = i.business_id
WHERE  i.id = $1`)

// PlaceVerification implements Store.
func (s *PGStore) PlaceVerification(ctx context.Context, placeID, authUID string, since time.Time) (VerificationRow, error) {
	return s.pageVerification(ctx, placeVerificationSQL, placeID, authUID, since)
}

// ItemVerification implements Store.
func (s *PGStore) ItemVerification(ctx context.Context, itemID, authUID string, since time.Time) (VerificationRow, error) {
	return s.pageVerification(ctx, itemVerificationSQL, itemID, authUID, since)
}

func (s *PGStore) pageVerification(ctx context.Context, q, id, authUID string, since time.Time) (VerificationRow, error) {
	var v VerificationRow
	err := s.DB.QueryRow(ctx, q, id, authUID, since).Scan(&v.Claimed, &v.Count, &v.LastConfirmedAt, &v.ConfirmedByMe)
	if errors.Is(err, pgx.ErrNoRows) {
		return VerificationRow{}, ErrNotFound
	}
	if err != nil {
		return VerificationRow{}, err
	}
	return v, nil
}

// businessVerificationSQL reads a business's verification: $1 the business,
// $2 the caller's auth UID, $3 the window's start. Its places are the active
// places it operates. A confirmation of a place counts toward the business
// only after the latest report upheld against either.
const businessVerificationSQL = `
WITH business_report AS (
    SELECT max(upheld_at) AS at
    FROM   directory.upheld_reports
    WHERE  business_id = $1
),
places AS (
    SELECT pl.id,
           greatest(br.at, (
               SELECT max(r.upheld_at) FROM directory.upheld_reports r WHERE r.place_id = pl.id
           )) AS report_at
    FROM   directory.places pl, business_report br
    WHERE  pl.operated_by = $1 AND pl.is_active
),
counted AS (
    SELECT c.user_id, c.place_id, c.confirmed_at
    FROM   directory.independent_confirmations c
    JOIN   places p ON p.id = c.place_id
    WHERE  c.confirmed_at >= $3
      AND  (p.report_at IS NULL OR c.confirmed_at > p.report_at)
    UNION ALL
    SELECT c.user_id, NULL, c.confirmed_at
    FROM   directory.independent_confirmations c, business_report br
    WHERE  c.business_id = $1 AND c.confirmed_at >= $3
      AND  (br.at IS NULL OR c.confirmed_at > br.at)
)
SELECT b.claimed_at IS NOT NULL,
       (SELECT count(DISTINCT user_id) FROM counted),
       (SELECT max(confirmed_at) FROM counted),
       EXISTS (
           SELECT 1
           FROM   directory.confirmations c
           JOIN   profile.users u ON u.id = c.user_id
           WHERE  c.business_id = $1 AND u.auth_uid = $2
       ),
       EXISTS (SELECT 1 FROM places),
       (SELECT count(*) FROM counted WHERE place_id IS NULL),
       (SELECT coalesce(max(n), 0) FROM (
            SELECT count(*) AS n FROM counted WHERE place_id IS NOT NULL GROUP BY place_id
        ) per_place)
FROM   directory.businesses b
WHERE  b.id = $1`

// BusinessVerification implements Store.
func (s *PGStore) BusinessVerification(ctx context.Context, businessID, authUID string, since time.Time) (BusinessVerificationRow, error) {
	var v BusinessVerificationRow
	err := s.DB.QueryRow(ctx, businessVerificationSQL, businessID, authUID, since).Scan(
		&v.Claimed, &v.Count, &v.LastConfirmedAt, &v.ConfirmedByMe,
		&v.HasPlaces, &v.OwnCount, &v.BestPlaceCount,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return BusinessVerificationRow{}, ErrNotFound
	}
	if err != nil {
		return BusinessVerificationRow{}, err
	}
	return v, nil
}
