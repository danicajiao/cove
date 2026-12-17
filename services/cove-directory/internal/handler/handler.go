// Package handler implements the HTTP handlers for cove-directory endpoints.
// All handlers share a Deps struct that holds the directory store, imgproxy
// signer, and build metadata.
package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/danicajiao/cove/packages/entity"
	"github.com/danicajiao/cove/packages/imgproxy"
)

// Deps holds the shared dependencies injected into every handler.
type Deps struct {
	Store     Store
	Signer    *imgproxy.Signer
	CommitSHA string
}

// Signal is a trust signal attached to a business or item.
type Signal = entity.Signal

// ImageVariants holds signed imgproxy URLs for list-view sizes (thumb, sm,
// md), plus lg on full-width images such as a city's header photo.
type ImageVariants = entity.ImageVariants

// writeJSON writes a JSON-encoded body with the given HTTP status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError writes a JSON error body with the given HTTP status code.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// parseID canonicalizes a UUID path parameter (lowercase, hyphenated). ok is
// false when it isn't a UUID; handlers answer that with 404, since no row can
// have that ID.
func parseID(raw string) (id string, ok bool) {
	var u pgtype.UUID
	if err := u.Scan(raw); err != nil || !u.Valid {
		return "", false
	}
	// Scan accepts 32 hex digits and doesn't check where the hyphens are;
	// require the hyphenated form.
	id = formatUUID(u)
	if id != strings.ToLower(raw) {
		return "", false
	}
	return id, true
}

// nonNil returns s, or an empty slice when s is nil, so required arrays
// serialize as [] instead of null.
func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// formatUUID converts a pgtype.UUID to its standard hyphenated hex string.
func formatUUID(u pgtype.UUID) string {
	if !u.Valid {
		return ""
	}
	b := u.Bytes
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// signPhotoVariants signs thumb through lg for a photo outside catalog.media,
// such as a city's header photo, which the app fills its slot with. Returns
// nil when key is empty.
func (d *Deps) signPhotoVariants(key string, width, height int) *ImageVariants {
	return entity.SignListVariants(d.Signer, &key, width, height, nil)
}

// placeSummaries builds the PlaceSummary of each row, with its operator's
// signals, fetched in one query. Every endpoint that returns places uses it.
func (d *Deps) placeSummaries(ctx context.Context, rows []entity.PlaceRow) ([]entity.PlaceSummary, error) {
	var operators []string
	seen := map[string]bool{}
	for _, r := range rows {
		if op := r.Operator(); op != "" && !seen[op] {
			seen[op] = true
			operators = append(operators, op)
		}
	}
	var signals map[string][]Signal
	if len(operators) > 0 {
		var err error
		if signals, err = d.Store.SignalsByBusiness(ctx, operators); err != nil {
			return nil, err
		}
	}
	out := make([]entity.PlaceSummary, len(rows))
	for i, r := range rows {
		out[i] = r.Summary(d.Signer, signals)
	}
	return out, nil
}

// businessSummaries builds the BusinessSummary of each row, with its signals,
// fetched in one query. Every endpoint that returns businesses uses it. The
// rows must be listed (entity.BusinessRow.Listed): callers drop the others.
func (d *Deps) businessSummaries(ctx context.Context, rows []entity.BusinessRow) ([]entity.BusinessSummary, error) {
	if len(rows) == 0 {
		return []entity.BusinessSummary{}, nil
	}
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	signals, err := d.Store.SignalsByBusiness(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]entity.BusinessSummary, len(rows))
	for i, r := range rows {
		out[i] = r.Summary(d.Signer, signals)
	}
	return out, nil
}
