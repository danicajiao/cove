package handler

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/danicajiao/cove/packages/entity"
)

const (
	defaultItemListLimit = 10
	maxItemListLimit     = 50
)

// ItemsHandler handles GET /items?business_id=&limit=: the items a business
// makes, newest first, as ItemSummaries. It backs "More from {business}" on
// the item view. business_id is required today; the route is a list so other
// filters can join it later.
//
// Only listed items count (entity.ItemListed): active items of an active
// maker. The fallback business Other has no page, so it has no items here.
// A business that doesn't exist or makes nothing returns an empty list.
func (d *Deps) ItemsHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	businessID, ok := parseUUID(q.Get("business_id"))
	if !ok {
		writeError(w, http.StatusBadRequest, "business_id is required and must be a UUID")
		return
	}
	limit, ok := parseItemListLimit(q.Get("limit"))
	if !ok {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("limit must be 1 to %d", maxItemListLimit))
		return
	}

	items := []entity.ItemSummary{}
	if businessID != OtherBusinessID {
		rows, err := d.businessItems(r.Context(), businessID, limit)
		if err != nil {
			log.Printf("ERROR business items business=%s: %v", businessID, err)
			writeError(w, http.StatusInternalServerError, "items query failed")
			return
		}
		for _, it := range rows {
			items = append(items, it.Summary(d.Signer))
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// businessItemsSQL selects the listed items a business ($1) makes, newest
// first, up to $2.
const businessItemsSQL = `
SELECT ` + entity.ItemColumns + `
FROM   catalog.items i
` + entity.ItemJoins + `
WHERE  i.business_id = $1 AND ` + entity.ItemListed + `
ORDER  BY i.created_at DESC, i.id
LIMIT  $2`

// businessItems returns up to limit of the items a business makes, newest
// first.
func (d *Deps) businessItems(ctx context.Context, businessID string, limit int) ([]entity.ItemRow, error) {
	rows, err := d.DB.Query(ctx, businessItemsSQL, businessID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []entity.ItemRow
	for rows.Next() {
		var sc entity.ItemScan
		if err := rows.Scan(sc.Dest()...); err != nil {
			return nil, err
		}
		items = append(items, sc.Row())
	}
	return items, rows.Err()
}

// parseItemListLimit parses a list limit: defaultItemListLimit when empty,
// otherwise an integer from 1 to maxItemListLimit.
func parseItemListLimit(raw string) (int, bool) {
	if raw == "" {
		return defaultItemListLimit, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > maxItemListLimit {
		return 0, false
	}
	return n, true
}

// parseUUID canonicalizes a UUID (lowercase, hyphenated). ok is false when
// raw isn't one.
func parseUUID(raw string) (string, bool) {
	var u pgtype.UUID
	if err := u.Scan(raw); err != nil || !u.Valid {
		return "", false
	}
	// Scan accepts 32 hex digits and doesn't check where the hyphens are;
	// require the hyphenated form.
	id := formatUUID(u)
	if id != strings.ToLower(raw) {
		return "", false
	}
	return id, true
}
