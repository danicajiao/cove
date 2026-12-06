package handler

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound is returned by a Store when the requested row doesn't exist or
// is inactive.
var ErrNotFound = errors.New("not found")

// Store reads the directory (and the catalog rows its pages show). Handlers
// depend on this interface so tests can swap in a fake.
type Store interface {
	// Business returns an active business by ID.
	Business(ctx context.Context, id string) (BusinessRow, error)
	// BusinessSignals returns the active signals attached to a business.
	BusinessSignals(ctx context.Context, businessID string) ([]Signal, error)
	// BusinessPlaces returns the active places a business operates, by name.
	BusinessPlaces(ctx context.Context, businessID string) ([]BusinessPlace, error)
	// Place returns an active place by ID, with its operator's ID and name.
	// The operator fields are empty when the operator is inactive or is the
	// fallback business Other, since neither has a page.
	Place(ctx context.Context, id string) (PlaceRow, error)
	// PlaceItems returns the active items available at a place, by name.
	PlaceItems(ctx context.Context, placeID string) ([]PlaceItemRow, error)
	// PlaceVendors returns the candidate vendors at a place: every business
	// with a directory.place_vendors row there, and every business that makes
	// an active item available there without one. It drops nothing else:
	// PlaceHandler removes the operator, Other and inactive businesses and
	// orders the rest.
	PlaceVendors(ctx context.Context, placeID string) ([]VendorRow, error)
	// SignalsByBusiness returns the active signals of each given business,
	// keyed by business ID, each list ordered like BusinessSignals.
	SignalsByBusiness(ctx context.Context, businessIDs []string) (map[string][]Signal, error)
	// BusinessSellsAt returns the active places where a business is a vendor
	// (has a directory.place_vendors row), by name.
	BusinessSellsAt(ctx context.Context, businessID string) ([]SellsAtPlace, error)
	// NearestCity returns the closest active city whose radius covers the
	// point, with its distance in meters. ErrNotFound when none covers it.
	NearestCity(ctx context.Context, lat, lon float64) (CityRow, error)
	// NearbyPlaces returns up to limit active places with a location (never
	// online stores), nearest first, each with its operator when the
	// operator has a page.
	NearbyPlaces(ctx context.Context, lat, lon float64, limit int) ([]PlaceListRow, error)
	// FeaturedBusinesses returns up to limit active businesses that have at
	// least one active signal, never Other. With a location (lat and lon both
	// set) they're ordered by the distance to their nearest place, operated
	// or sold at, and businesses without a place come last; otherwise by
	// name.
	FeaturedBusinesses(ctx context.Context, lat, lon *float64, limit int) ([]BusinessListRow, error)
}

// PlaceListRow is a place in the nearby list.
type PlaceListRow struct {
	ID          string
	Name        string
	Type        string
	Kind        *string
	City        *string
	State       *string
	Description *string
	DistanceM   float64
	// OperatorID is "" when the operator is hidden (inactive, or Other).
	OperatorID   string
	OperatorName string
	// ImageKey is the place's primary photo; nil without one.
	ImageKey    *string
	ImageWidth  int
	ImageHeight int
}

// BusinessListRow is a business in the featured list.
type BusinessListRow struct {
	ID          string
	Name        string
	Kind        *string
	City        *string
	State       *string
	Description *string
	// DistanceM is the distance to the business's nearest place; nil without
	// a location or a place.
	DistanceM *float64
	LogoKey   *string
	LogoW     int
	LogoH     int
	CoverKey  *string
	CoverW    int
	CoverH    int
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

// BusinessRow is a row of directory.businesses.
type BusinessRow struct {
	ID          string
	Name        string
	Slug        *string
	Description *string
	Type        string
	Tier        string
	TrustScore  float64
	City        *string
	State       *string
	WebsiteURL  *string
}

// PlaceRow is a row of directory.places joined to its operator.
type PlaceRow struct {
	ID          string
	Name        string
	Description *string
	Type        string
	City        *string
	State       *string
	Address     *string
	WebsiteURL  *string
	// OperatorID is "" when the operator is hidden (inactive, or Other).
	OperatorID   string
	OperatorName string
	// OperatorTrustScore is the operator's materialized trust score, which is
	// the place's trust score. 0 when the operator is hidden.
	OperatorTrustScore float64
}

// PlaceItemRow is an item available at a place, with its primary image key.
type PlaceItemRow struct {
	ID          string
	Name        string
	PriceCents  *int
	ListingURL  *string
	MediaKey    *string
	ImageWidth  int
	ImageHeight int
}

// VendorRow is a business that sells at a place, from a place_vendors row
// (HasRow) or from its items' availability there.
type VendorRow struct {
	ID       string
	Name     string
	Slug     *string
	Tier     string
	City     *string
	State    *string
	IsActive bool
	// IsOperator is true when the business operates the place.
	IsOperator bool
	// HasRow is true when the business has a place_vendors row at the place.
	HasRow bool
	// Schedule and Note come from the place_vendors row; nil without one.
	Schedule *string
	Note     *string
	// LogoKey is the media_key of the business's logo; nil without one.
	LogoKey    *string
	LogoWidth  int
	LogoHeight int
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
func (s *PGStore) Business(ctx context.Context, id string) (BusinessRow, error) {
	const q = `
SELECT id, name, slug, description, type, tier, trust_score, city, state, website_url
FROM   directory.businesses
WHERE  id = $1 AND is_active`

	var b BusinessRow
	var bID pgtype.UUID
	err := s.DB.QueryRow(ctx, q, id).Scan(
		&bID, &b.Name, &b.Slug, &b.Description, &b.Type, &b.Tier, &b.TrustScore,
		&b.City, &b.State, &b.WebsiteURL,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return BusinessRow{}, ErrNotFound
	}
	if err != nil {
		return BusinessRow{}, err
	}
	b.ID = formatUUID(bID)
	return b, nil
}

// BusinessSignals implements Store.
func (s *PGStore) BusinessSignals(ctx context.Context, businessID string) ([]Signal, error) {
	const q = `
SELECT s.code, s.name, s.short_name, s.description, s.weight, es.status, es.verified_at, es.cert_number
FROM   catalog.entity_signals es
JOIN   catalog.signals s ON s.id = es.signal_id
WHERE  es.business_id = $1 AND s.is_active
ORDER  BY s.weight DESC, s.name`

	rows, err := s.DB.Query(ctx, q, businessID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var signals []Signal
	for rows.Next() {
		var sig Signal
		if err := rows.Scan(&sig.Code, &sig.Name, &sig.ShortName, &sig.Description, &sig.Weight,
			&sig.Status, &sig.VerifiedAt, &sig.CertNumber); err != nil {
			return nil, err
		}
		signals = append(signals, sig)
	}
	return signals, rows.Err()
}

// BusinessPlaces implements Store.
func (s *PGStore) BusinessPlaces(ctx context.Context, businessID string) ([]BusinessPlace, error) {
	const q = `
SELECT id, name, type, coalesce(slug, '')
FROM   directory.places
WHERE  operated_by = $1 AND is_active
ORDER  BY name`

	rows, err := s.DB.Query(ctx, q, businessID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var places []BusinessPlace
	for rows.Next() {
		var plID pgtype.UUID
		var p BusinessPlace
		if err := rows.Scan(&plID, &p.Name, &p.Type, &p.Slug); err != nil {
			return nil, err
		}
		p.ID = formatUUID(plID)
		places = append(places, p)
	}
	return places, rows.Err()
}

// Place implements Store.
func (s *PGStore) Place(ctx context.Context, id string) (PlaceRow, error) {
	const q = `
SELECT
    pl.id, pl.name, pl.description, pl.type,
    pl.city, pl.state, pl.address, pl.website_url,
    b.id, b.name, b.trust_score
FROM directory.places pl
LEFT JOIN directory.businesses b
       ON b.id = pl.operated_by AND b.is_active AND b.id <> $2
WHERE pl.id = $1 AND pl.is_active`

	var p PlaceRow
	var plID, opID pgtype.UUID
	var opName *string
	var opTrust *float64
	err := s.DB.QueryRow(ctx, q, id, OtherBusinessID).Scan(
		&plID, &p.Name, &p.Description, &p.Type,
		&p.City, &p.State, &p.Address, &p.WebsiteURL,
		&opID, &opName, &opTrust,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return PlaceRow{}, ErrNotFound
	}
	if err != nil {
		return PlaceRow{}, err
	}
	p.ID = formatUUID(plID)
	p.OperatorID = formatUUID(opID)
	if opName != nil {
		p.OperatorName = *opName
	}
	if opTrust != nil {
		p.OperatorTrustScore = *opTrust
	}
	return p, nil
}

// PlaceItems implements Store.
func (s *PGStore) PlaceItems(ctx context.Context, placeID string) ([]PlaceItemRow, error) {
	const q = `
SELECT
    p.id, p.name, p.price_cents,
    a.listing_url,
    img.media_key, img.width, img.height
FROM catalog.availability a
JOIN catalog.items        p   ON p.id = a.item_id
LEFT JOIN LATERAL (
    SELECT media_key, width, height
    FROM   catalog.media
    WHERE  item_id = p.id AND role = 'primary'
    LIMIT  1
) img ON TRUE
WHERE a.place_id = $1 AND a.is_active AND p.is_active
ORDER BY p.name`

	rows, err := s.DB.Query(ctx, q, placeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []PlaceItemRow
	for rows.Next() {
		var itemID pgtype.UUID
		var it PlaceItemRow
		var priceCents, imgWidth, imgHeight *int32
		if err := rows.Scan(&itemID, &it.Name, &priceCents, &it.ListingURL,
			&it.MediaKey, &imgWidth, &imgHeight); err != nil {
			return nil, err
		}
		it.ID = formatUUID(itemID)
		if priceCents != nil {
			v := int(*priceCents)
			it.PriceCents = &v
		}
		if imgWidth != nil {
			it.ImageWidth = int(*imgWidth)
		}
		if imgHeight != nil {
			it.ImageHeight = int(*imgHeight)
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

// PlaceVendors implements Store.
func (s *PGStore) PlaceVendors(ctx context.Context, placeID string) ([]VendorRow, error) {
	const q = `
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
SELECT
    b.id, b.name, b.slug, b.tier, b.city, b.state, b.is_active,
    b.id = pl.operated_by,
    c.has_row, c.schedule, c.note,
    logo.media_key, logo.width, logo.height
FROM candidates c
JOIN directory.businesses b  ON b.id = c.business_id
JOIN directory.places     pl ON pl.id = $1
LEFT JOIN LATERAL (
    SELECT media_key, width, height
    FROM   catalog.media
    WHERE  business_id = b.id AND role = 'logo'
    ORDER  BY sort_order, created_at
    LIMIT  1
) logo ON TRUE
ORDER BY c.has_row DESC, b.name, b.id`

	rows, err := s.DB.Query(ctx, q, placeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vendors []VendorRow
	for rows.Next() {
		var bID pgtype.UUID
		var v VendorRow
		var logoWidth, logoHeight *int32
		if err := rows.Scan(&bID, &v.Name, &v.Slug, &v.Tier, &v.City, &v.State, &v.IsActive,
			&v.IsOperator, &v.HasRow, &v.Schedule, &v.Note,
			&v.LogoKey, &logoWidth, &logoHeight); err != nil {
			return nil, err
		}
		v.ID = formatUUID(bID)
		if logoWidth != nil {
			v.LogoWidth = int(*logoWidth)
		}
		if logoHeight != nil {
			v.LogoHeight = int(*logoHeight)
		}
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
	const q = `
SELECT es.business_id, s.code, s.name, s.short_name, s.description, s.weight, es.status, es.verified_at, es.cert_number
FROM   catalog.entity_signals es
JOIN   catalog.signals s ON s.id = es.signal_id
WHERE  es.business_id = ANY($1::uuid[]) AND s.is_active
ORDER  BY es.business_id, s.weight DESC, s.name`

	rows, err := s.DB.Query(ctx, q, businessIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var bID pgtype.UUID
		var sig Signal
		if err := rows.Scan(&bID, &sig.Code, &sig.Name, &sig.ShortName, &sig.Description, &sig.Weight,
			&sig.Status, &sig.VerifiedAt, &sig.CertNumber); err != nil {
			return nil, err
		}
		id := formatUUID(bID)
		signals[id] = append(signals[id], sig)
	}
	return signals, rows.Err()
}

// BusinessSellsAt implements Store.
func (s *PGStore) BusinessSellsAt(ctx context.Context, businessID string) ([]SellsAtPlace, error) {
	const q = `
SELECT pl.id, pl.name, pl.type, coalesce(pl.slug, ''), pv.schedule, pv.note
FROM   directory.place_vendors pv
JOIN   directory.places        pl ON pl.id = pv.place_id
WHERE  pv.business_id = $1 AND pl.is_active
ORDER  BY pl.name, pl.id`

	rows, err := s.DB.Query(ctx, q, businessID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var places []SellsAtPlace
	for rows.Next() {
		var plID pgtype.UUID
		var p SellsAtPlace
		if err := rows.Scan(&plID, &p.Name, &p.Type, &p.Slug, &p.Schedule, &p.Note); err != nil {
			return nil, err
		}
		p.ID = formatUUID(plID)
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

// firstMedia is a LATERAL subquery for the first catalog.media row of a role
// for an owner column (business_id or place_id) matching an outer column.
func firstMedia(owner, outer, role string) string {
	return `LEFT JOIN LATERAL (
    SELECT media_key, width, height
    FROM   catalog.media
    WHERE  ` + owner + ` = ` + outer + ` AND role = '` + role + `'
    ORDER  BY sort_order, created_at
    LIMIT  1
) `
}

// NearbyPlaces implements Store.
func (s *PGStore) NearbyPlaces(ctx context.Context, lat, lon float64, limit int) ([]PlaceListRow, error) {
	q := `
SELECT pl.id, pl.name, pl.type, pl.kind, pl.city, pl.state, pl.description,
       ST_Distance(pl.location, ST_Point($2, $1)::geography),
       b.id, b.name,
       img.media_key, img.width, img.height
FROM   directory.places pl
LEFT JOIN directory.businesses b
       ON b.id = pl.operated_by AND b.is_active AND b.id <> $4
` + firstMedia("place_id", "pl.id", "primary") + `img ON true
WHERE  pl.is_active AND pl.type <> 'online' AND pl.location IS NOT NULL
ORDER  BY pl.location <-> ST_Point($2, $1)::geography, pl.name
LIMIT  $3`

	rows, err := s.DB.Query(ctx, q, lat, lon, limit, OtherBusinessID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var places []PlaceListRow
	for rows.Next() {
		var p PlaceListRow
		var plID, opID pgtype.UUID
		var opName *string
		var w, h *int32
		if err := rows.Scan(&plID, &p.Name, &p.Type, &p.Kind, &p.City, &p.State,
			&p.Description, &p.DistanceM, &opID, &opName,
			&p.ImageKey, &w, &h); err != nil {
			return nil, err
		}
		p.ID = formatUUID(plID)
		p.OperatorID = formatUUID(opID)
		if opName != nil {
			p.OperatorName = *opName
		}
		p.ImageWidth, p.ImageHeight = intOr0(w), intOr0(h)
		places = append(places, p)
	}
	return places, rows.Err()
}

// FeaturedBusinesses implements Store.
func (s *PGStore) FeaturedBusinesses(ctx context.Context, lat, lon *float64, limit int) ([]BusinessListRow, error) {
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
    WHERE  pl.is_active AND pl.type <> 'online' AND pl.location IS NOT NULL
    GROUP  BY bp.business_id
)
SELECT b.id, b.name, b.kind, b.city, b.state, b.description, n.distance_m,
       logo.media_key, logo.width, logo.height,
       cover.media_key, cover.width, cover.height
FROM   directory.businesses b
LEFT JOIN nearest n ON n.business_id = b.id
` + firstMedia("business_id", "b.id", "logo") + `logo ON true
` + firstMedia("business_id", "b.id", "cover") + `cover ON true
WHERE  b.is_active AND b.id <> $4
  AND  EXISTS (
           SELECT 1
           FROM   catalog.entity_signals es
           JOIN   catalog.signals s ON s.id = es.signal_id
           WHERE  es.business_id = b.id AND s.is_active
       )
ORDER  BY n.distance_m NULLS LAST, b.name
LIMIT  $3`

	rows, err := s.DB.Query(ctx, q, lat, lon, limit, OtherBusinessID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var businesses []BusinessListRow
	for rows.Next() {
		var b BusinessListRow
		var bID pgtype.UUID
		var lw, lh, cw, ch *int32
		if err := rows.Scan(&bID, &b.Name, &b.Kind, &b.City, &b.State, &b.Description,
			&b.DistanceM, &b.LogoKey, &lw, &lh, &b.CoverKey, &cw, &ch); err != nil {
			return nil, err
		}
		b.ID = formatUUID(bID)
		b.LogoW, b.LogoH = intOr0(lw), intOr0(lh)
		b.CoverW, b.CoverH = intOr0(cw), intOr0(ch)
		businesses = append(businesses, b)
	}
	return businesses, rows.Err()
}

func intOr0(v *int32) int {
	if v == nil {
		return 0
	}
	return int(*v)
}
