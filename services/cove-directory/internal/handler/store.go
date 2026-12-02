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
}

// BusinessRow is a row of directory.businesses.
type BusinessRow struct {
	ID          string
	Name        string
	Slug        *string
	Description *string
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
SELECT id, name, slug, description, tier, trust_score, city, state, website_url
FROM   directory.businesses
WHERE  id = $1 AND is_active`

	var b BusinessRow
	var bID pgtype.UUID
	err := s.DB.QueryRow(ctx, q, id).Scan(
		&bID, &b.Name, &b.Slug, &b.Description, &b.Tier, &b.TrustScore,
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
//
// catalog.entity_signals still names the column producer_id until the
// cove-catalog rename (#462), which ships in the same deploy and renames it here.
func (s *PGStore) BusinessSignals(ctx context.Context, businessID string) ([]Signal, error) {
	const q = `
SELECT s.code, s.name, s.description, s.weight, es.status, es.verified_at, es.cert_number
FROM   catalog.entity_signals es
JOIN   catalog.signals s ON s.id = es.signal_id
WHERE  es.producer_id = $1 AND s.is_active
ORDER  BY s.weight DESC, s.name`

	rows, err := s.DB.Query(ctx, q, businessID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var signals []Signal
	for rows.Next() {
		var sig Signal
		if err := rows.Scan(&sig.Code, &sig.Name, &sig.Description, &sig.Weight,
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
