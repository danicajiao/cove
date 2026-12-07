package handler

import (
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
}

// ItemHandler handles GET /items/{id}.
// Returns full item detail: signals (item + maker + operators of the places
// that have it), all
// places, and signed imgproxy URLs for all five media variants.
func (d *Deps) ItemHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing item id")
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
	const placesSQL = `
SELECT pl.id::text, pl.name, pl.type, a.listing_url
FROM catalog.availability a
JOIN directory.places     pl ON pl.id = a.place_id
WHERE a.item_id = $1 AND a.is_active AND pl.is_active
ORDER BY pl.name`

	plRows, err := d.DB.Query(r.Context(), placesSQL, id)
	if err != nil {
		log.Printf("ERROR places query item=%s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "places query failed")
		return
	}
	defer plRows.Close()

	var places []itemPlace
	for plRows.Next() {
		var pl itemPlace
		if err := plRows.Scan(&pl.ID, &pl.Name, &pl.Type, &pl.ListingURL); err != nil {
			log.Printf("ERROR places scan item=%s: %v", id, err)
			writeError(w, http.StatusInternalServerError, "places scan failed")
			return
		}
		places = append(places, pl)
	}
	if err := plRows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "places iteration failed")
		return
	}

	// ── Media ──────────────────────────────────────────────────────────────
	const mediaSQL = `
SELECT media_key, role, coalesce(alt_text, ''), width, height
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
		var mediaKey, role, altText string
		var width, height int32
		if err := medRows.Scan(&mediaKey, &role, &altText, &width, &height); err != nil {
			log.Printf("ERROR media scan item=%s: %v", id, err)
			writeError(w, http.StatusInternalServerError, "media scan failed")
			return
		}
		media = append(media, d.signAllVariants(mediaKey, role, altText, int(width), int(height)))
	}
	if err := medRows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "media iteration failed")
		return
	}

	// ── Assemble response ──────────────────────────────────────────────────
	// The summary leaves out a maker without a page (Other, or inactive);
	// the app shows "Other".
	detail := itemDetail{
		ItemSummary: sc.Row().Summary(d.Signer),
		Description: description,
		Attributes:  attributes,
		Details:     details,
		Signals:     nonNil(signals),
		Places:      nonNil(places),
		Media:       nonNil(media),
	}

	writeJSON(w, http.StatusOK, detail)
}
