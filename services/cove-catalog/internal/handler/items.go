package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/danicajiao/cove/packages/entity"
	"github.com/go-chi/chi/v5"
)

// itemDetail is the GET /items/{id} response body: the shared ItemSummary
// plus what the item's page shows (the spec's ItemDetail).
type itemDetail struct {
	entity.ItemSummary
	Description *string         `json:"description,omitempty"`
	Attributes  json.RawMessage `json:"attributes,omitempty"`
	Details     json.RawMessage `json:"details,omitempty"`
	Signals     []Signal        `json:"signals"`
	Places      []itemPlace     `json:"places"`
	Media       []ItemMedia     `json:"media"`
	// Verification is the item's verification level for the caller. Always
	// sent.
	Verification entity.Verification `json:"verification"`
}

// itemPlace is a place that has an item, on the item's page (the spec's
// ItemPlace): the shared PlaceSummary plus the listing there and, with a
// location, the distance.
type itemPlace struct {
	entity.PlaceSummary
	ListingURL *string `json:"listing_url,omitempty"`
	// DistanceM is set only when the request has a location and the place
	// has one (online stores don't).
	DistanceM *float64 `json:"distance_m,omitempty"`
}

// ItemHandler handles GET /items/{id}?lat=&lon=.
// Returns full item detail: signals (item + maker + operators of the places
// that have it), every place that has it as a PlaceSummary, signed imgproxy
// URLs for all five media variants, and the item's verification for the
// caller (X-Cove-Uid). lat and lon are optional and go
// together: with them, each place has distance_m and the nearest comes first;
// without them, places are ordered by name.
func (d *Deps) ItemHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing item id")
		return
	}
	lat, lon, ok := parseLocation(r.URL.Query())
	if !ok {
		writeError(w, http.StatusBadRequest, errLocation)
		return
	}

	// ── Core item + maker ──────────────────────────────────────────────────
	itemSQL := `
SELECT ` + entity.ItemColumns + `,
    i.description, i.attributes, i.details
FROM catalog.items i
` + entity.ItemJoins + `
WHERE i.id = $1 AND i.is_active`

	var (
		sc                  entity.ItemScan
		description         *string
		attributes, details []byte
	)
	err := d.DB.QueryRow(r.Context(), itemSQL, id).Scan(
		append(sc.Dest(), &description, &attributes, &details)...,
	)
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "item not found")
			return
		}
		log.Printf("ERROR item query id=%s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "item query failed")
		return
	}

	// ── Signals: the item's, its maker's, and its places' operators' ───────
	// A business that both makes the item and runs a place that has it is
	// listed once (UNION dedups the business IDs). Operators count only for
	// active listings at active places, and only while active. The fallback
	// business Other contributes no signals.
	const signalsSQL = `
WITH businesses AS (
    SELECT i.business_id AS id
    FROM   catalog.items i
    WHERE  i.id = $1 AND i.business_id IS NOT NULL

    UNION

    SELECT pl.operated_by
    FROM   catalog.availability a
    JOIN   directory.places     pl ON pl.id = a.place_id
    JOIN   directory.businesses op ON op.id = pl.operated_by
    WHERE  a.item_id = $1 AND a.is_active AND pl.is_active AND op.is_active
)
SELECT code, name, short_name, description, weight, status, verified_at, cert_number
FROM (
    SELECT s.code, s.name, s.short_name, s.description, s.weight,
           es.status, es.verified_at, es.cert_number
    FROM   catalog.entity_signals es
    JOIN   catalog.signals s ON s.id = es.signal_id
    WHERE  es.item_id = $1 AND s.is_active

    UNION ALL

    SELECT s.code, s.name, s.short_name, s.description, s.weight,
           es.status, es.verified_at, es.cert_number
    FROM   businesses b
    JOIN   catalog.entity_signals es ON es.business_id = b.id
    JOIN   catalog.signals        s  ON s.id = es.signal_id
    WHERE  b.id <> $2 AND s.is_active
) combined
ORDER BY weight DESC, name`

	sigRows, err := d.DB.Query(r.Context(), signalsSQL, id, OtherBusinessID)
	if err != nil {
		log.Printf("ERROR signals query item=%s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "signals query failed")
		return
	}
	defer sigRows.Close()

	var signals []Signal
	for sigRows.Next() {
		var code, name string
		var description, certNumber, shortName *string
		var verifiedAt *time.Time
		var weight float64
		var status string
		if err := sigRows.Scan(&code, &name, &shortName, &description, &weight,
			&status, &verifiedAt, &certNumber); err != nil {
			log.Printf("ERROR signals scan item=%s: %v", id, err)
			writeError(w, http.StatusInternalServerError, "signals scan failed")
			return
		}
		signals = append(signals, Signal{
			Code:        code,
			Name:        name,
			ShortName:   shortName,
			Description: description,
			Weight:      weight,
			Status:      status,
			VerifiedAt:  verifiedAt,
			CertNumber:  certNumber,
		})
	}
	if err := sigRows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "signals iteration failed")
		return
	}

	// ── Places ─────────────────────────────────────────────────────────────
	places, err := d.itemPlaces(r.Context(), id, lat, lon)
	if err != nil {
		log.Printf("ERROR places query item=%s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "places query failed")
		return
	}

	// ── Media ──────────────────────────────────────────────────────────────
	const mediaSQL = `
SELECT media_key, role, coalesce(alt_text, ''), width, height, fit
FROM   catalog.media
WHERE  item_id = $1
ORDER  BY sort_order`

	medRows, err := d.DB.Query(r.Context(), mediaSQL, id)
	if err != nil {
		log.Printf("ERROR media query item=%s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "media query failed")
		return
	}
	defer medRows.Close()

	var media []ItemMedia
	for medRows.Next() {
		var mediaKey, role, altText, fit string
		var width, height int32
		if err := medRows.Scan(&mediaKey, &role, &altText, &width, &height, &fit); err != nil {
			log.Printf("ERROR media scan item=%s: %v", id, err)
			writeError(w, http.StatusInternalServerError, "media scan failed")
			return
		}
		media = append(media, d.signAllVariants(mediaKey, role, altText, int(width), int(height), fit))
	}
	if err := medRows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "media iteration failed")
		return
	}

	// ── Verification ───────────────────────────────────────────────────────
	// The item's details (name, price, maker) only: whether it's at a place
	// stays with each place's availability line above.
	verification, err := itemVerification(r.Context(), d.DB, id, r.Header.Get("X-Cove-Uid"), time.Now())
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "item not found")
			return
		}
		log.Printf("ERROR verification query item=%s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "verification query failed")
		return
	}

	// ── Assemble response ──────────────────────────────────────────────────
	// The summary leaves out a maker without a page (Other, or inactive);
	// the app shows "Other".
	detail := itemDetail{
		ItemSummary:  sc.Row().Summary(d.Signer),
		Description:  description,
		Attributes:   attributes,
		Details:      details,
		Signals:      nonNil(signals),
		Places:       nonNil(places),
		Media:        nonNil(media),
		Verification: verification,
	}

	writeJSON(w, http.StatusOK, detail)
}

// itemPlacesSQL selects the active places with an active listing of the item
// ($1), as PlaceSummary columns plus the listing URL and the distance from
// the point ($2 lat, $3 lon). A NULL point makes every distance NULL, so
// without a location the order falls through to the name. Online stores have
// no location, so they come last with one.
//
// It reads catalog.availability: the catalog.item_places view in
// docs/ITEM_AVAILABILITY.md, which adds house-made items at every place their
// maker runs, waits on item kinds (items.kind and at_every_location), which
// aren't in the schema yet. Switch this to the view when they are.
const itemPlacesSQL = `
SELECT ` + entity.PlaceColumns + `,
       a.listing_url,
       ST_Distance(pl.location, ST_Point($3, $2)::geography) AS distance_m
FROM   catalog.availability a
JOIN   directory.places     pl ON pl.id = a.place_id
` + entity.PlaceJoins + `
WHERE  a.item_id = $1 AND a.is_active AND ` + entity.PlaceListed + `
ORDER  BY distance_m NULLS LAST, pl.name, pl.id`

// itemPlaces returns the places that have an item, nearest first with a
// location and by name without, each with its operator's signals.
func (d *Deps) itemPlaces(ctx context.Context, itemID string, lat, lon *float64) ([]itemPlace, error) {
	rows, err := d.DB.Query(ctx, itemPlacesSQL, itemID, lat, lon)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type placeRow struct {
		row        entity.PlaceRow
		listingURL *string
		distanceM  *float64
	}
	var found []placeRow
	for rows.Next() {
		var sc entity.PlaceScan
		var p placeRow
		if err := rows.Scan(append(sc.Dest(), &p.listingURL, &p.distanceM)...); err != nil {
			return nil, err
		}
		p.row = sc.Row()
		found = append(found, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(found) == 0 {
		return nil, nil
	}

	placeRows := make([]entity.PlaceRow, len(found))
	for i, p := range found {
		placeRows[i] = p.row
	}
	summaries, err := d.placeSummaries(ctx, placeRows)
	if err != nil {
		return nil, err
	}
	places := make([]itemPlace, len(found))
	for i, p := range found {
		places[i] = itemPlace{PlaceSummary: summaries[i], ListingURL: p.listingURL, DistanceM: p.distanceM}
	}
	return places, nil
}

// placeSummaries builds the PlaceSummary of each row, with its operator's
// signals, fetched in one query (as cove-directory does).
func (d *Deps) placeSummaries(ctx context.Context, rows []entity.PlaceRow) ([]entity.PlaceSummary, error) {
	var operators []string
	seen := map[string]bool{}
	for _, r := range rows {
		if op := r.Operator(); op != "" && !seen[op] {
			seen[op] = true
			operators = append(operators, op)
		}
	}
	signals := map[string][]Signal{}
	if len(operators) > 0 {
		sigRows, err := d.DB.Query(ctx, entity.SignalsByBusinessQuery, operators)
		if err != nil {
			return nil, err
		}
		defer sigRows.Close()
		for sigRows.Next() {
			var sc entity.SignalScan
			if err := sigRows.Scan(sc.Dest()...); err != nil {
				return nil, err
			}
			signals[sc.BusinessID] = append(signals[sc.BusinessID], sc.Signal)
		}
		if err := sigRows.Err(); err != nil {
			return nil, err
		}
	}
	out := make([]entity.PlaceSummary, len(rows))
	for i, r := range rows {
		out[i] = r.Summary(d.Signer, signals)
	}
	return out, nil
}
