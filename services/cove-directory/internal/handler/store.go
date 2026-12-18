package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/danicajiao/cove/packages/entity"
)

// ErrNotFound is returned by a Store when the requested row doesn't exist or
// is inactive.
var ErrNotFound = errors.New("not found")

// Store reads the directory (and the catalog rows its pages show). Handlers
// depend on this interface so tests can swap in a fake.
type Store interface {
	// Business returns a listed business (entity.BusinessListed) by ID,
	// with its follower count.
	Business(ctx context.Context, id string) (BusinessDetailRow, error)
	// BusinessPlaces returns the active places a business operates. With a
	// location (lat and lon both set) each has its distance and the nearest
	// comes first; otherwise they're ordered by name.
	BusinessPlaces(ctx context.Context, businessID string, lat, lon *float64) ([]LocationRow, error)
	// Place returns an active place by ID. Its operator fields are empty when
	// the operator is inactive or is the fallback business Other, since
	// neither has a page.
	//
	// With a location (lat and lon both set) it has its distance. It has
	// its follower count.
	Place(ctx context.Context, id string, lat, lon *float64) (PlaceDetailRow, error)
	// OtherLocations returns the other active places the operator
	// (operatorID) runs, leaving out the place itself (placeID). With a
	// location (lat and lon both set) each has its distance and the nearest
	// comes first; otherwise they're ordered by name.
	OtherLocations(ctx context.Context, placeID, operatorID string, lat, lon *float64) ([]LocationRow, error)
	// PlaceItems returns the items available at a place, by name: active
	// listings of active items whose maker is active (entity.ItemListed).
	PlaceItems(ctx context.Context, placeID string) ([]PlaceItemRow, error)
	// PlaceVendors returns the candidate vendors at a place: every business
	// with a directory.place_vendors row there, and every business that makes
	// an active item available there without one. It drops nothing else:
	// PlaceHandler removes the operator, Other and inactive businesses and
	// orders the rest.
	PlaceVendors(ctx context.Context, placeID string) ([]VendorRow, error)
	// SignalsByBusiness returns the active signals of each given business,
	// keyed by business ID, each list by weight, highest first, then name.
	SignalsByBusiness(ctx context.Context, businessIDs []string) (map[string][]Signal, error)
	// BusinessSellsAt returns the active places where a business is a vendor
	// (has a directory.place_vendors row). With a location (lat and lon both
	// set) each has its distance and the nearest comes first; otherwise
	// they're ordered by name.
	BusinessSellsAt(ctx context.Context, businessID string, lat, lon *float64) ([]SellsAtRow, error)
	// NearestCity returns the closest active city whose radius covers the
	// point, with its distance in meters. ErrNotFound when none covers it.
	NearestCity(ctx context.Context, lat, lon float64) (CityRow, error)
	// NearbyPlaces returns up to limit listed places, nearest first, each
	// with its operator when the operator has a page.
	NearbyPlaces(ctx context.Context, lat, lon float64, limit int) ([]NearbyPlaceRow, error)
	// FeaturedBusinesses returns up to limit listed businesses
	// (entity.BusinessListed) that have at least one active signal. With a location (lat and lon both
	// set) they're ordered by the distance to their nearest place, operated
	// or sold at, and businesses without a place come last; otherwise by
	// name.
	FeaturedBusinesses(ctx context.Context, lat, lon *float64, limit int) ([]FeaturedBusinessRow, error)
	// Caller returns the profile of the person signed in as authUID.
	// ErrNotFound when they have no profile.
	Caller(ctx context.Context, authUID string) (CallerRow, error)
	// Confirm records the caller's confirmation of a page, or moves its
	// confirmed_at when they've confirmed it before. ErrNotFound when the
	// page has no page of its own: a business that isn't listed
	// (entity.BusinessListed), an inactive place, or an item that isn't
	// listed (entity.ItemListed) or doesn't exist.
	Confirm(ctx context.Context, kind PageKind, pageID string, caller CallerRow) error
	// BusinessVerification reads what a business's level is computed from,
	// counting confirmations of its own page made at or after since.
	BusinessVerification(ctx context.Context, businessID, authUID string, since time.Time) (VerificationRow, error)
	// PlaceVerification reads what a place's level is computed from.
	PlaceVerification(ctx context.Context, placeID, authUID string, since time.Time) (VerificationRow, error)
	// ItemVerification reads what an item's level is computed from.
	ItemVerification(ctx context.Context, itemID, authUID string, since time.Time) (VerificationRow, error)
}

// NearbyPlaceRow is a place in the nearby list, with its distance from the
// requested point.
type NearbyPlaceRow struct {
	entity.PlaceRow
	DistanceM float64
}

// LocationRow is one of an operator's places, with its distance from the
// requested point; DistanceM is nil without a location.
type LocationRow struct {
	entity.PlaceRow
	DistanceM *float64
}

// SellsAtRow is a place where a business is a vendor, with its "sells at"
// row's schedule and note, and its distance from the requested point
// (nil without a location).
type SellsAtRow struct {
	entity.PlaceRow
	Schedule  *string
	Note      *string
	DistanceM *float64
}

// FeaturedBusinessRow is a business in the featured list.
type FeaturedBusinessRow struct {
	entity.BusinessRow
	// DistanceM is the distance to the business's nearest place; nil without
	// a location or a place.
	DistanceM *float64
}

// CityRow is a row of directory.cities with its distance from a point.
type CityRow struct {
	ID        string
	Name      string
	State     string
	DistanceM float64
	// ImageKey is nil when the city has no header photo yet.
	ImageKey    *string
	ImageWidth  int
	ImageHeight int
}

// BusinessDetailRow is a business with what its page adds to the summary.
type BusinessDetailRow struct {
	entity.BusinessRow
	WebsiteURL *string
	// FollowerCount is how many accounts follow the business
	// (profile.follows). Its places' followers aren't included.
	FollowerCount int
}

// PlaceDetailRow is a place with what its page adds to the summary.
type PlaceDetailRow struct {
	entity.PlaceRow
	Address    *string
	WebsiteURL *string
	// DistanceM is the distance from the requested point; nil without one.
	DistanceM *float64
	// Hours are the place's openings, by day and then time; empty when it
	// has no hours yet.
	Hours []HoursRow
	// SeasonFromMonth and SeasonToMonth are the months a seasonal place is
	// open (1 to 12, inclusive); both nil for a place open all year.
	SeasonFromMonth, SeasonToMonth *int
	// FollowerCount is how many accounts follow the place (profile.follows).
	FollowerCount int
}

// HoursRow is one opening at a place (directory.place_hours): an ISO day
// (1 = Monday, 7 = Sunday) and its opening and closing times as "15:04".
// Closes before opens means past midnight.
type HoursRow struct {
	Day    int    `json:"day"`
	Opens  string `json:"opens"`
	Closes string `json:"closes"`
}

// PlaceItemRow is an item available at a place: its summary columns and its
// listing there.
type PlaceItemRow struct {
	entity.ItemRow
	ListingURL *string
}

// VendorRow is a business that sells at a place, from a place_vendors row
// (HasRow) or from its items' availability there.
type VendorRow struct {
	// BusinessRow may be unlisted (inactive, or Other): PlaceHandler drops it.
	entity.BusinessRow
	// IsOperator is true when the business operates the place.
	IsOperator bool
	// HasRow is true when the business has a place_vendors row at the place.
	HasRow bool
	// Schedule and Note come from the place_vendors row; nil without one.
	Schedule *string
	Note     *string
}

// PGStore is the Postgres implementation of Store.
type PGStore struct {
	DB *pgxpool.Pool
}

// NewPGStore returns a Store backed by the given pool.
func NewPGStore(db *pgxpool.Pool) *PGStore {
	return &PGStore{DB: db}
}

// Business implements Store.
func (s *PGStore) Business(ctx context.Context, id string) (BusinessDetailRow, error) {
	q := `
SELECT ` + entity.BusinessColumns + `,
    b.website_url,
    (SELECT count(*) FROM profile.follows f WHERE f.business_id = b.id)
FROM   directory.businesses b
` + entity.BusinessJoins + `
WHERE  b.id = $1 AND ` + entity.BusinessListed

	var sc entity.BusinessScan
	var b BusinessDetailRow
	err := s.DB.QueryRow(ctx, q, id).Scan(append(sc.Dest(), &b.WebsiteURL, &b.FollowerCount)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return BusinessDetailRow{}, ErrNotFound
	}
	if err != nil {
		return BusinessDetailRow{}, err
	}
	b.BusinessRow = sc.Row()
	return b, nil
}

// BusinessPlaces implements Store.
func (s *PGStore) BusinessPlaces(ctx context.Context, businessID string, lat, lon *float64) ([]LocationRow, error) {
	// A NULL point makes every distance NULL, so without a location the
	// order falls through to the name.
	q := `
SELECT ` + entity.PlaceColumns + `,
       ST_Distance(pl.location, ST_Point($3, $2)::geography) AS distance_m
FROM   directory.places pl
` + entity.PlaceJoins + `
WHERE  pl.operated_by = $1 AND ` + entity.PlaceListed + `
ORDER  BY distance_m, pl.name, pl.id`
	return queryLocations(ctx, s.DB, q, businessID, lat, lon)
}

// queryPlaces runs a query that selects entity.PlaceColumns and nothing else.
func queryPlaces(ctx context.Context, db *pgxpool.Pool, q string, args ...any) ([]entity.PlaceRow, error) {
	rows, err := db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var places []entity.PlaceRow
	for rows.Next() {
		var sc entity.PlaceScan
		if err := rows.Scan(sc.Dest()...); err != nil {
			return nil, err
		}
		places = append(places, sc.Row())
	}
	return places, rows.Err()
}

// Place implements Store.
func (s *PGStore) Place(ctx context.Context, id string, lat, lon *float64) (PlaceDetailRow, error) {
	// A NULL point makes the distance NULL.
	q := `
SELECT ` + entity.PlaceColumns + `,
    pl.address, pl.website_url,
    ST_Distance(pl.location, ST_Point($3, $2)::geography),
    pl.season_from_month, pl.season_to_month,
    COALESCE((
        SELECT jsonb_agg(jsonb_build_object(
                   'day', h.day, 'opens', to_char(h.opens, 'HH24:MI'), 'closes', to_char(h.closes, 'HH24:MI'))
               ORDER BY h.day, h.opens)
        FROM   directory.place_hours h
        WHERE  h.place_id = pl.id
    ), '[]'),
    (SELECT count(*) FROM profile.follows f WHERE f.place_id = pl.id)
FROM directory.places pl
` + entity.PlaceJoins + `
WHERE pl.id = $1 AND ` + entity.PlaceListed

	var sc entity.PlaceScan
	var p PlaceDetailRow
	var hours []byte
	err := s.DB.QueryRow(ctx, q, id, lat, lon).Scan(append(sc.Dest(),
		&p.Address, &p.WebsiteURL, &p.DistanceM, &p.SeasonFromMonth, &p.SeasonToMonth, &hours, &p.FollowerCount)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return PlaceDetailRow{}, ErrNotFound
	}
	if err != nil {
		return PlaceDetailRow{}, err
	}
	if err := json.Unmarshal(hours, &p.Hours); err != nil {
		return PlaceDetailRow{}, fmt.Errorf("place hours: %w", err)
	}
	p.PlaceRow = sc.Row()
	return p, nil
}

// OtherLocations implements Store.
func (s *PGStore) OtherLocations(ctx context.Context, placeID, operatorID string, lat, lon *float64) ([]LocationRow, error) {
	// A NULL point makes every distance NULL, so without a location the
	// order falls through to the name.
	q := `
SELECT ` + entity.PlaceColumns + `,
       ST_Distance(pl.location, ST_Point($4, $3)::geography) AS distance_m
FROM   directory.places pl
` + entity.PlaceJoins + `
WHERE  pl.operated_by = $2 AND pl.id <> $1 AND ` + entity.PlaceListed + `
ORDER  BY distance_m, pl.name, pl.id`

	return queryLocations(ctx, s.DB, q, placeID, operatorID, lat, lon)
}

// queryLocations runs a query that selects entity.PlaceColumns and a
// distance.
func queryLocations(ctx context.Context, db *pgxpool.Pool, q string, args ...any) ([]LocationRow, error) {
	rows, err := db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var places []LocationRow
	for rows.Next() {
		var sc entity.PlaceScan
		var p LocationRow
		if err := rows.Scan(append(sc.Dest(), &p.DistanceM)...); err != nil {
			return nil, err
		}
		p.PlaceRow = sc.Row()
		places = append(places, p)
	}
	return places, rows.Err()
}

// PlaceItems implements Store.
func (s *PGStore) PlaceItems(ctx context.Context, placeID string) ([]PlaceItemRow, error) {
	q := `
SELECT ` + entity.ItemColumns + `,
    a.listing_url
FROM catalog.availability a
JOIN catalog.items        i ON i.id = a.item_id
` + entity.ItemJoins + `
WHERE a.place_id = $1 AND a.is_active AND ` + entity.ItemListed + `
ORDER BY i.name, i.id`

	rows, err := s.DB.Query(ctx, q, placeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []PlaceItemRow
	for rows.Next() {
		var sc entity.ItemScan
		var it PlaceItemRow
		if err := rows.Scan(append(sc.Dest(), &it.ListingURL)...); err != nil {
			return nil, err
		}
		it.ItemRow = sc.Row()
		items = append(items, it)
	}
	return items, rows.Err()
}

// PlaceVendors implements Store.
func (s *PGStore) PlaceVendors(ctx context.Context, placeID string) ([]VendorRow, error) {
	q := `
WITH candidates AS (
    SELECT business_id, true AS has_row, schedule, note
    FROM   directory.place_vendors
    WHERE  place_id = $1
    UNION
    SELECT i.business_id, false, NULL, NULL
    FROM   catalog.availability a
    JOIN   catalog.items        i ON i.id = a.item_id
    WHERE  a.place_id = $1 AND a.is_active AND i.is_active
      AND  i.business_id IS NOT NULL
      AND  NOT EXISTS (
               SELECT 1 FROM directory.place_vendors pv
               WHERE  pv.place_id = $1 AND pv.business_id = i.business_id
           )
)
SELECT ` + entity.BusinessColumns + `,
    b.id = pl.operated_by,
    c.has_row, c.schedule, c.note
FROM candidates c
JOIN directory.businesses b  ON b.id = c.business_id
JOIN directory.places     pl ON pl.id = $1
` + entity.BusinessJoins + `
ORDER BY c.has_row DESC, b.name, b.id`

	rows, err := s.DB.Query(ctx, q, placeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vendors []VendorRow
	for rows.Next() {
		var sc entity.BusinessScan
		var v VendorRow
		if err := rows.Scan(append(sc.Dest(), &v.IsOperator, &v.HasRow, &v.Schedule, &v.Note)...); err != nil {
			return nil, err
		}
		v.BusinessRow = sc.Row()
		vendors = append(vendors, v)
	}
	return vendors, rows.Err()
}

// SignalsByBusiness implements Store.
func (s *PGStore) SignalsByBusiness(ctx context.Context, businessIDs []string) (map[string][]Signal, error) {
	signals := map[string][]Signal{}
	if len(businessIDs) == 0 {
		return signals, nil
	}
	rows, err := s.DB.Query(ctx, entity.SignalsByBusinessQuery, businessIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var sc entity.SignalScan
		if err := rows.Scan(sc.Dest()...); err != nil {
			return nil, err
		}
		signals[sc.BusinessID] = append(signals[sc.BusinessID], sc.Signal)
	}
	return signals, rows.Err()
}

// BusinessSellsAt implements Store.
func (s *PGStore) BusinessSellsAt(ctx context.Context, businessID string, lat, lon *float64) ([]SellsAtRow, error) {
	// A NULL point makes every distance NULL, so without a location the
	// order falls through to the name.
	q := `
SELECT ` + entity.PlaceColumns + `,
    pv.schedule, pv.note,
    ST_Distance(pl.location, ST_Point($3, $2)::geography) AS distance_m
FROM   directory.place_vendors pv
JOIN   directory.places        pl ON pl.id = pv.place_id
` + entity.PlaceJoins + `
WHERE  pv.business_id = $1 AND ` + entity.PlaceListed + `
ORDER  BY distance_m, pl.name, pl.id`

	rows, err := s.DB.Query(ctx, q, businessID, lat, lon)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var places []SellsAtRow
	for rows.Next() {
		var sc entity.PlaceScan
		var p SellsAtRow
		if err := rows.Scan(append(sc.Dest(), &p.Schedule, &p.Note, &p.DistanceM)...); err != nil {
			return nil, err
		}
		p.PlaceRow = sc.Row()
		places = append(places, p)
	}
	return places, rows.Err()
}

// NearestCity implements Store.
func (s *PGStore) NearestCity(ctx context.Context, lat, lon float64) (CityRow, error) {
	const q = `
SELECT id, name, state,
       ST_Distance(location, ST_Point($2, $1)::geography),
       image_key, coalesce(image_width, 0), coalesce(image_height, 0)
FROM   directory.cities
WHERE  is_active
  AND  ST_DWithin(location, ST_Point($2, $1)::geography, radius_m)
ORDER  BY location <-> ST_Point($2, $1)::geography
LIMIT  1`

	var c CityRow
	var id pgtype.UUID
	var w, h int32
	err := s.DB.QueryRow(ctx, q, lat, lon).Scan(
		&id, &c.Name, &c.State, &c.DistanceM, &c.ImageKey, &w, &h,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return CityRow{}, ErrNotFound
	}
	if err != nil {
		return CityRow{}, err
	}
	c.ID = formatUUID(id)
	c.ImageWidth, c.ImageHeight = int(w), int(h)
	return c, nil
}

// NearbyPlaces implements Store.
func (s *PGStore) NearbyPlaces(ctx context.Context, lat, lon float64, limit int) ([]NearbyPlaceRow, error) {
	q := `
SELECT ` + entity.PlaceColumns + `,
       ST_Distance(pl.location, ST_Point($2, $1)::geography)
FROM   directory.places pl
` + entity.PlaceJoins + `
WHERE  ` + entity.PlaceListed + `
ORDER  BY pl.location <-> ST_Point($2, $1)::geography, pl.name
LIMIT  $3`

	rows, err := s.DB.Query(ctx, q, lat, lon, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var places []NearbyPlaceRow
	for rows.Next() {
		var sc entity.PlaceScan
		var p NearbyPlaceRow
		if err := rows.Scan(append(sc.Dest(), &p.DistanceM)...); err != nil {
			return nil, err
		}
		p.PlaceRow = sc.Row()
		places = append(places, p)
	}
	return places, rows.Err()
}

// FeaturedBusinesses implements Store.
func (s *PGStore) FeaturedBusinesses(ctx context.Context, lat, lon *float64, limit int) ([]FeaturedBusinessRow, error) {
	// A NULL point makes every distance NULL, so without a location the
	// order falls through to the name.
	q := `
WITH business_places AS (
    SELECT operated_by AS business_id, id AS place_id FROM directory.places
    UNION
    SELECT business_id, place_id FROM directory.place_vendors
),
nearest AS (
    SELECT bp.business_id,
           min(ST_Distance(pl.location, ST_Point($2, $1)::geography)) AS distance_m
    FROM   business_places bp
    JOIN   directory.places pl ON pl.id = bp.place_id
    WHERE  pl.is_active
    GROUP  BY bp.business_id
)
SELECT ` + entity.BusinessColumns + `,
       n.distance_m
FROM   directory.businesses b
LEFT JOIN nearest n ON n.business_id = b.id
` + entity.BusinessJoins + `
WHERE  ` + entity.BusinessListed + `
  AND  EXISTS (
           SELECT 1
           FROM   catalog.entity_signals es
           JOIN   catalog.signals s ON s.id = es.signal_id
           WHERE  es.business_id = b.id AND s.is_active
       )
ORDER  BY n.distance_m NULLS LAST, b.name
LIMIT  $3`

	rows, err := s.DB.Query(ctx, q, lat, lon, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var businesses []FeaturedBusinessRow
	for rows.Next() {
		var sc entity.BusinessScan
		var b FeaturedBusinessRow
		if err := rows.Scan(append(sc.Dest(), &b.DistanceM)...); err != nil {
			return nil, err
		}
		b.BusinessRow = sc.Row()
		businesses = append(businesses, b)
	}
	return businesses, rows.Err()
}
