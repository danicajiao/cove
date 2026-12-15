package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

// Verification levels ("Verification levels" in docs/DATA_MODEL.md). A level
// is computed on read from a page's claim, confirmations and upheld reports,
// never stored.
const (
	LevelCommunityAdded    = "community_added"
	LevelCommunityVerified = "community_verified"
	LevelBusinessVerified  = "business_verified"
)

const (
	// confirmationsToVerify is how many independent confirmations make a page
	// Community verified.
	confirmationsToVerify = 3
	// confirmationWindowMonths is how far back a confirmation counts.
	confirmationWindowMonths = 6
)

// confirmationsSince returns the oldest confirmed_at that still counts at now.
func confirmationsSince(now time.Time) time.Time {
	return now.AddDate(0, -confirmationWindowMonths, 0)
}

// Verification is a page's verification (the spec's Verification).
type Verification struct {
	Level string `json:"level"`
	// ConfirmationCount is the number of confirmations that count toward the
	// level: independent, in the last 6 months and after the latest upheld
	// report. For a business, the distinct people across it and its places.
	ConfirmationCount int `json:"confirmation_count"`
	// LastConfirmedAt is the most recent of those; nil when there are none.
	LastConfirmedAt *time.Time `json:"last_confirmed_at,omitempty"`
	// ConfirmedByMe is true when the caller has confirmed this page, whether
	// or not their confirmation counts.
	ConfirmedByMe bool `json:"confirmed_by_me"`
}

// VerificationRow is what the store reads for a place or an item. Count and
// LastConfirmedAt cover only the confirmations that count: independent
// (directory.independent_confirmations), confirmed since the window's start
// and after the page's latest upheld report.
type VerificationRow struct {
	// Claimed: a place or its operator is claimed; an item's maker is.
	Claimed         bool
	Count           int
	LastConfirmedAt *time.Time
	ConfirmedByMe   bool
}

// BusinessVerificationRow is what the store reads for a business. Count is
// the distinct people across the business and its active places, and
// ConfirmedByMe covers the business's own page.
type BusinessVerificationRow struct {
	VerificationRow
	// HasPlaces is true when the business operates an active place.
	HasPlaces bool
	// OwnCount counts confirmations of the business's own page.
	OwnCount int
	// BestPlaceCount is the highest count among its active places. A report
	// upheld against the business also resets what its places count here.
	BestPlaceCount int
}

// placeLevel is the level of a place, or of an item: Business verified when
// claimed, Community verified at 3 counted confirmations.
func placeLevel(v VerificationRow) string {
	switch {
	case v.Claimed:
		return LevelBusinessVerified
	case v.Count >= confirmationsToVerify:
		return LevelCommunityVerified
	default:
		return LevelCommunityAdded
	}
}

// businessLevel is the level of a business: Business verified when claimed.
// Otherwise a business with places is Community verified once any of its
// places is, and one with no places needs 3 confirmations of its own.
func businessLevel(v BusinessVerificationRow) string {
	switch {
	case v.Claimed:
		return LevelBusinessVerified
	case v.HasPlaces && v.BestPlaceCount >= confirmationsToVerify:
		return LevelCommunityVerified
	case !v.HasPlaces && v.OwnCount >= confirmationsToVerify:
		return LevelCommunityVerified
	default:
		return LevelCommunityAdded
	}
}

func (v VerificationRow) verification(level string) Verification {
	return Verification{
		Level:             level,
		ConfirmationCount: v.Count,
		LastConfirmedAt:   v.LastConfirmedAt,
		ConfirmedByMe:     v.ConfirmedByMe,
	}
}

// businessVerification reads and computes a business's verification for the
// caller (authUID).
func (d *Deps) businessVerification(ctx context.Context, id, authUID string) (Verification, error) {
	row, err := d.Store.BusinessVerification(ctx, id, authUID, confirmationsSince(time.Now()))
	if err != nil {
		return Verification{}, err
	}
	return row.verification(businessLevel(row)), nil
}

// placeVerification reads and computes a place's verification for the caller.
func (d *Deps) placeVerification(ctx context.Context, id, authUID string) (Verification, error) {
	row, err := d.Store.PlaceVerification(ctx, id, authUID, confirmationsSince(time.Now()))
	if err != nil {
		return Verification{}, err
	}
	return row.verification(placeLevel(row)), nil
}

// itemVerification reads and computes an item's verification for the caller.
// Items follow the place rules; cove-catalog returns the same on item detail.
func (d *Deps) itemVerification(ctx context.Context, id, authUID string) (Verification, error) {
	row, err := d.Store.ItemVerification(ctx, id, authUID, confirmationsSince(time.Now()))
	if err != nil {
		return Verification{}, err
	}
	return row.verification(placeLevel(row)), nil
}

// AccountRequiredMiddleware rejects guests with 403 account_required, as
// cove-user does for favorites and follows. Wrap the confirm routes: guests
// sign in to confirm. cove-api always sets X-Cove-Guest to "true" or "false"
// from the verified token; a missing header counts as not a guest.
func AccountRequiredMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Cove-Guest") == "true" {
			writeError(w, http.StatusForbidden, "account_required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ConfirmBusinessHandler handles POST /businesses/{id}/confirmations.
func (d *Deps) ConfirmBusinessHandler(w http.ResponseWriter, r *http.Request) {
	d.confirm(w, r, PageBusiness, "business not found", d.businessVerification)
}

// ConfirmPlaceHandler handles POST /places/{id}/confirmations.
func (d *Deps) ConfirmPlaceHandler(w http.ResponseWriter, r *http.Request) {
	d.confirm(w, r, PagePlace, "place not found", d.placeVerification)
}

// ConfirmItemHandler handles POST /items/{id}/confirmations.
func (d *Deps) ConfirmItemHandler(w http.ResponseWriter, r *http.Request) {
	d.confirm(w, r, PageItem, "item not found", d.itemVerification)
}

// confirm records the caller's confirmation of a page and returns the page's
// new verification. Confirming again moves confirmed_at; it never adds a
// row. Pages without a page of their own (inactive, the fallback business
// Other, an unknown item) are 404.
func (d *Deps) confirm(
	w http.ResponseWriter, r *http.Request, kind PageKind, notFound string,
	verify func(ctx context.Context, id, authUID string) (Verification, error),
) {
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok || (kind == PageBusiness && id == OtherBusinessID) {
		writeError(w, http.StatusNotFound, notFound)
		return
	}
	ctx := r.Context()
	authUID := r.Header.Get("X-Cove-Uid")

	caller, err := d.Store.Caller(ctx, authUID)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "user profile not found")
		return
	}
	if err != nil {
		log.Printf("ERROR confirm caller auth_uid=%s: %v", authUID, err)
		writeError(w, http.StatusInternalServerError, "user lookup failed")
		return
	}

	err = d.Store.Confirm(ctx, kind, id, caller)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, notFound)
		return
	}
	if err != nil {
		log.Printf("ERROR confirm %s id=%s user=%s: %v", kind, id, caller.ID, err)
		writeError(w, http.StatusInternalServerError, "confirmation failed")
		return
	}

	v, err := verify(ctx, id, authUID)
	if err != nil {
		log.Printf("ERROR verification %s id=%s: %v", kind, id, err)
		writeError(w, http.StatusInternalServerError, "verification query failed")
		return
	}
	writeJSON(w, http.StatusOK, v)
}
