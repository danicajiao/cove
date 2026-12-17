// Package entity holds the shared shapes for items, places and businesses:
// the Ref, Summary and Detail schemas in the gateway spec
// (services/cove-api/api/openapi.yaml). Every service that returns one of
// them builds it here, so the shapes can't drift apart. See "Entity shapes"
// in docs/DATA_MODEL.md.
//
// A service adds context fields (distance_m, listing_url, ...) by embedding a
// shape in its own struct; encoding/json flattens embedded structs, which
// matches the spec's allOf.
package entity

import "time"

// OtherBusinessID is the fixed ID of the fallback business "Other", the maker
// of items whose maker isn't known (cove-directory 000005_businesses). Other
// has no page, so it never appears as a BusinessRef.
const OtherBusinessID = "f1000001-c0ff-0000-0000-000000000000"

// Fit values: how the app shows an image in a slot of another shape
// (catalog.media.fit).
const (
	// FitCover fills the slot, cropping the image's edges. Photos.
	FitCover = "cover"
	// FitContain shows the whole image over fills/image. Product cutouts on
	// a transparent background.
	FitContain = "contain"
)

// ImageVariants holds signed imgproxy URLs for an image at four sizes. Each
// keeps the image's shape, scaled to fit a square box (imgproxy.Catalog);
// the app crops or letterboxes it as Fit says.
type ImageVariants struct {
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Fit    string `json:"fit"`
	Thumb  string `json:"thumb"`
	Sm     string `json:"sm"`
	Md     string `json:"md"`
	Lg     string `json:"lg"`
}

// Signal is a trust signal attached to a business or an item.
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

// Signer signs imgproxy variants by name. *imgproxy.Signer implements it.
type Signer interface {
	SignVariants(objectKey string, names ...string) map[string]string
}

// SignListVariants signs thumb, sm, md and lg for a media key. It returns nil
// when key is nil or empty (no image on record). fit is the media row's fit;
// nil means FitCover.
func SignListVariants(s Signer, key *string, width, height int, fit *string) *ImageVariants {
	if key == nil || *key == "" {
		return nil
	}
	urls := s.SignVariants(*key, "thumb", "sm", "md", "lg")
	return &ImageVariants{
		Width:  width,
		Height: height,
		Fit:    FitOrCover(fit),
		Thumb:  urls["thumb"],
		Sm:     urls["sm"],
		Md:     urls["md"],
		Lg:     urls["lg"],
	}
}

// FitOrCover returns fit, or FitCover when it is nil or empty.
func FitOrCover(fit *string) string {
	if fit == nil || *fit == "" {
		return FitCover
	}
	return *fit
}

// BusinessRef is a business named inside another entity, such as an item's
// maker.
type BusinessRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// businessRef returns the ref for a business, or nil when it has no page:
// it is missing, inactive or the fallback business Other.
func businessRef(id, name string, active bool) *BusinessRef {
	if id == "" || !active || id == OtherBusinessID {
		return nil
	}
	return &BusinessRef{ID: id, Name: name}
}

// PlaceRef is a place named inside another entity, such as a place that sells
// an item.
type PlaceRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}
