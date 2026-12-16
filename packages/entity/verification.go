package entity

import "time"

// Verification levels ("Verification levels" in docs/DATA_MODEL.md). A level
// is computed on read from a page's claim, confirmations and upheld reports,
// never stored. cove-directory (business, place and item confirmations) and
// cove-catalog (item detail) both compute it here, so they always agree.
const (
	LevelCommunityAdded    = "community_added"
	LevelCommunityVerified = "community_verified"
	LevelBusinessVerified  = "business_verified"
)

const (
	// ConfirmationsToVerify is how many counted confirmations make a page
	// Community verified.
	ConfirmationsToVerify = 3
	// ConfirmationWindowMonths is how far back a confirmation counts.
	ConfirmationWindowMonths = 6
)

// ConfirmationsSince returns the oldest confirmed_at that still counts at now.
func ConfirmationsSince(now time.Time) time.Time {
	return now.AddDate(0, -ConfirmationWindowMonths, 0)
}

// Verification is a page's verification (the spec's Verification).
type Verification struct {
	Level string `json:"level"`
	// ConfirmationCount is the number of confirmations that count toward the
	// level: independent, in the last 6 months and after the page's latest
	// upheld report. Every page counts only its own.
	ConfirmationCount int `json:"confirmation_count"`
	// LastConfirmedAt is the most recent of those; nil when there are none.
	LastConfirmedAt *time.Time `json:"last_confirmed_at,omitempty"`
	// ConfirmedByMe is true when the caller has confirmed this page, whether
	// or not their confirmation counts.
	ConfirmedByMe bool `json:"confirmed_by_me"`
}

// VerificationRow is what a page's verification query (PageVerificationSQL)
// reads. Count and LastConfirmedAt cover only the confirmations that count:
// independent (directory.independent_confirmations), confirmed since the
// window's start and after the page's latest upheld report. Every page counts
// only its own confirmations: a business's places don't count toward it, and
// it doesn't count toward them.
type VerificationRow struct {
	// Claimed: a business is claimed; a place or its operator is; an item's
	// maker is.
	Claimed         bool
	Count           int
	LastConfirmedAt *time.Time
	ConfirmedByMe   bool
}

// Dest returns the scan targets for PageVerificationSQL's columns, in order.
func (v *VerificationRow) Dest() []any {
	return []any{&v.Claimed, &v.Count, &v.LastConfirmedAt, &v.ConfirmedByMe}
}

// Level is the level of any page: Business verified when claimed, Community
// verified at 3 counted confirmations. The level always matches the count the
// page shows ("Confirmed by 3 people" means verified).
func (v VerificationRow) Level() string {
	switch {
	case v.Claimed:
		return LevelBusinessVerified
	case v.Count >= ConfirmationsToVerify:
		return LevelCommunityVerified
	default:
		return LevelCommunityAdded
	}
}

// Verification returns the page's verification, with its level.
func (v VerificationRow) Verification() Verification {
	return Verification{
		Level:             v.Level(),
		ConfirmationCount: v.Count,
		LastConfirmedAt:   v.LastConfirmedAt,
		ConfirmedByMe:     v.ConfirmedByMe,
	}
}

// PageVerificationSQL reads a page's verification, in VerificationRow.Dest's
// order: $1 the page, $2 the caller's auth UID (X-Cove-Uid), $3 the window's
// start (ConfirmationsSince). Every page counts only its own confirmations,
// after its own latest upheld report. column is the confirmation column for
// the page (business_id, place_id or item_id); claimed and from give whether
// it's claimed and the rows that decide it. A page that from finds no row for
// returns no rows.
//
// confirmed_by_me maps the auth UID to the caller's profile through
// profile.users, so it's false for an empty UID or a caller with no profile.
func PageVerificationSQL(column, claimed, from string) string {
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

// ItemVerificationSQL reads an item's verification (PageVerificationSQL). An
// item is claimed through its maker. An item's confirmations cover its
// details (name, price, maker); whether it's at a place stays with each place
// card's availability line. It finds any item with a maker, active or not:
// callers check the item is listed first.
var ItemVerificationSQL = PageVerificationSQL("item_id",
	`mk.claimed_at IS NOT NULL`, `
FROM   catalog.items i
JOIN   directory.businesses mk ON mk.id = i.business_id
WHERE  i.id = $1`)
