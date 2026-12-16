package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/danicajiao/cove/packages/entity"
)

// Verification levels ("Verification levels" in docs/DATA_MODEL.md). The
// levels, the rule and the query live in packages/entity, which cove-catalog
// uses for item detail too, so both services always report the same level.
const (
	LevelCommunityAdded    = entity.LevelCommunityAdded
	LevelCommunityVerified = entity.LevelCommunityVerified
	LevelBusinessVerified  = entity.LevelBusinessVerified
)

// confirmationsToVerify is how many counted confirmations make a page
// Community verified.
const confirmationsToVerify = entity.ConfirmationsToVerify

// confirmationsSince returns the oldest confirmed_at that still counts at now.
func confirmationsSince(now time.Time) time.Time {
	return entity.ConfirmationsSince(now)
}

// Verification is a page's verification (the spec's Verification).
type Verification = entity.Verification

// VerificationRow is what the store reads for a page (see
// entity.VerificationRow).
type VerificationRow = entity.VerificationRow

// pageLevel is the level of any page: Business verified when claimed,
// Community verified at 3 counted confirmations.
func pageLevel(v VerificationRow) string {
	return v.Level()
}

// businessVerification reads and computes a business's verification for the
// caller (authUID).
func (d *Deps) businessVerification(ctx context.Context, id, authUID string) (Verification, error) {
	row, err := d.Store.BusinessVerification(ctx, id, authUID, confirmationsSince(time.Now()))
	if err != nil {
		return Verification{}, err
	}
	return row.Verification(), nil
}

// placeVerification reads and computes a place's verification for the caller.
func (d *Deps) placeVerification(ctx context.Context, id, authUID string) (Verification, error) {
	row, err := d.Store.PlaceVerification(ctx, id, authUID, confirmationsSince(time.Now()))
	if err != nil {
		return Verification{}, err
	}
	return row.Verification(), nil
}

// itemVerification reads and computes an item's verification for the caller.
// Items follow the place rules; cove-catalog returns the same on item detail.
func (d *Deps) itemVerification(ctx context.Context, id, authUID string) (Verification, error) {
	row, err := d.Store.ItemVerification(ctx, id, authUID, confirmationsSince(time.Now()))
	if err != nil {
		return Verification{}, err
	}
	return row.Verification(), nil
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
