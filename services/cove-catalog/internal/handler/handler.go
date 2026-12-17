// Package handler implements the HTTP handlers for cove-catalog endpoints.
// All handlers share a Deps struct that holds the database pool, imgproxy
// signer, and build metadata.
package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/danicajiao/cove/packages/entity"
	"github.com/danicajiao/cove/packages/imgproxy"
)

// Deps holds the shared dependencies injected into every handler.
type Deps struct {
	DB        *pgxpool.Pool
	Signer    *imgproxy.Signer
	CommitSHA string
}

// OtherBusinessID is the fixed ID of the fallback business "Other", the maker
// of items whose maker isn't known (cove-directory 000005_businesses). Other
// contributes no trust or signals.
const OtherBusinessID = entity.OtherBusinessID

// Signal is a trust signal attached to a business or an item.
type Signal = entity.Signal

// ItemMedia holds signed imgproxy URLs for all five variant sizes.
// Used in detail responses that expose the full gallery.
type ItemMedia struct {
	Role    string `json:"role"`
	AltText string `json:"alt_text,omitempty"`
	Width   int    `json:"width"`
	Height  int    `json:"height"`
	// Fit is catalog.media.fit: cover for photos, contain for cutouts.
	Fit string `json:"fit"`
	Thumb   string `json:"thumb"`
	Sm      string `json:"sm"`
	Md      string `json:"md"`
	Lg      string `json:"lg"`
	Xl      string `json:"xl"`
}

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

// signAllVariants signs all five variants for a media_key and returns an ItemMedia.
func (d *Deps) signAllVariants(mediaKey, role, altText string, width, height int, fit string) ItemMedia {
	urls := d.Signer.SignVariants(mediaKey, "thumb", "sm", "md", "lg", "xl")
	return ItemMedia{
		Role:    role,
		AltText: altText,
		Width:   width,
		Height:  height,
		Fit:     fit,
		Thumb:   urls["thumb"],
		Sm:      urls["sm"],
		Md:      urls["md"],
		Lg:      urls["lg"],
		Xl:      urls["xl"],
	}
}

// isNotFound returns true when err is a pgx "no rows" sentinel.
func isNotFound(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

// errLocation is the 400 message for a bad optional location, as in
// cove-directory's GET /businesses.
const errLocation = "lat and lon go together: lat within ±90, lon within ±180"

// parseLocation reads the optional lat and lon query params. Both absent
// returns nil, nil. ok is false when only one is sent or either isn't a
// number in range (lat within ±90, lon within ±180).
func parseLocation(q url.Values) (lat, lon *float64, ok bool) {
	if q.Get("lat") == "" && q.Get("lon") == "" {
		return nil, nil, true
	}
	la, okLat := parseCoord(q.Get("lat"), 90)
	lo, okLon := parseCoord(q.Get("lon"), 180)
	if !okLat || !okLon {
		return nil, nil, false
	}
	return &la, &lo, true
}

// parseCoord parses a latitude or longitude and checks it's within ±limit.
func parseCoord(raw string, limit float64) (float64, bool) {
	if raw == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(v) || v < -limit || v > limit {
		return 0, false
	}
	return v, true
}
