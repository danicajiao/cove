// Package handler implements the HTTP handlers for cove-directory endpoints.
// All handlers share a Deps struct that holds the directory store, imgproxy
// signer, and build metadata.
package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/danicajiao/cove/packages/imgproxy"
)

// Deps holds the shared dependencies injected into every handler.
type Deps struct {
	Store     Store
	Signer    *imgproxy.Signer
	CommitSHA string
}

// Signal is a trust signal attached to a business or item.
type Signal struct {
	Code string `json:"code"`
	Name string `json:"name"`
	// ShortName is the label on signal chips; clients fall back to Name.
	ShortName   *string    `json:"short_name,omitempty"`
	Description *string    `json:"description,omitempty"`
	Weight      float64    `json:"weight"`
	Status      string     `json:"status"`
	VerifiedAt  *time.Time `json:"verified_at,omitempty"`
	CertNumber  *string    `json:"cert_number,omitempty"`
}

// ImageVariants holds signed imgproxy URLs for list-view sizes (thumb, sm, md).
type ImageVariants struct {
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Thumb  string `json:"thumb"`
	Sm     string `json:"sm"`
	Md     string `json:"md"`
	// Lg is set only on full-width images, such as a city's header photo.
	Lg string `json:"lg,omitempty"`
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

// headerLgSize bounds a header photo's lg variant, like the catalog lg.
const headerLgSize = 1600

// signHeaderVariants signs thumb through lg for a full-width image. Returns
// nil when key is empty. lg keeps the photo's shape (fit within 1600x1600)
// rather than the catalog's square crop, since the app crops it to a wide
// header itself.
func (d *Deps) signHeaderVariants(key string, width, height int) *ImageVariants {
	v := d.signListVariants(key, width, height)
	if v == nil {
		return nil
	}
	v.Lg = d.Signer.Sign(key, headerLgSize, headerLgSize, imgproxy.FitContain).URL
	return v
}

// signListVariants signs thumb, sm, and md for a media_key.
// Returns nil if mediaKey is empty (no primary image on record).
func (d *Deps) signListVariants(mediaKey string, width, height int) *ImageVariants {
	if mediaKey == "" {
		return nil
	}
	urls := d.Signer.SignVariants(mediaKey, "thumb", "sm", "md")
	return &ImageVariants{
		Width:  width,
		Height: height,
		Thumb:  urls["thumb"],
		Sm:     urls["sm"],
		Md:     urls["md"],
	}
}
