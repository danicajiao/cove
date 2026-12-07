package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sort"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/danicajiao/cove/packages/entity"
)

// placeDetail is the GET /places/{id} response body (the spec's
// PlaceDetail): the shared PlaceSummary plus what the place's page shows.
type placeDetail struct {
	entity.PlaceSummary
	Address    *string       `json:"address,omitempty"`
	WebsiteURL *string       `json:"website_url,omitempty"`
	Items      []placeItem   `json:"items"`
	Vendors    []placeVendor `json:"vendors"`
}

// placeVendor is a business that sells at a place without operating it.
type placeVendor struct {
	ID    string         `json:"id"`
	Name  string         `json:"name"`
	Slug  *string        `json:"slug,omitempty"`
	Tier  string         `json:"tier"`
	City  *string        `json:"city,omitempty"`
	State *string        `json:"state,omitempty"`
	Logo  *ImageVariants `json:"logo,omitempty"`
	// Schedule and Note come from the vendor's "sells at" row, if any.
	Schedule *string  `json:"schedule,omitempty"`
	Note     *string  `json:"note,omitempty"`
	Signals  []Signal `json:"signals"`
}

// placeItem is an item available at a place (the spec's PlaceItem): the
// shared ItemSummary plus its listing there.
type placeItem struct {
	entity.ItemSummary
	ListingURL *string `json:"listing_url,omitempty"`
}

// PlaceHandler handles GET /places/{id}.
// Returns the place with its operator, the operator's signals (a place shows
// its operator's signals, no more and no fewer), the items available there and
// the businesses that sell there (see placeVendors).
// An operator without a page (inactive, or the fallback business Other) is
// hidden: operated_by is null and signals are empty.
// That matches BusinessHandler, which returns 404 for both.
func (d *Deps) PlaceHandler(w http.ResponseWriter, r *http.Request) {
	// A malformed ID can't match a place.
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		writeError(w, http.StatusNotFound, "place not found")
		return
	}
	ctx := r.Context()

	pl, err := d.Store.Place(ctx, id)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "place not found")
		return
	}
	if err != nil {
		log.Printf("ERROR place query id=%s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "place query failed")
		return
	}

	// The store hides an inactive operator and Other; the summary hides
	// Other whatever the store returns.
	summaries, err := d.placeSummaries(ctx, []entity.PlaceRow{pl.PlaceRow})
	if err != nil {
		log.Printf("ERROR place signals id=%s operator=%s: %v", id, pl.OperatorID, err)
		writeError(w, http.StatusInternalServerError, "signals query failed")
		return
	}

	rows, err := d.Store.PlaceItems(ctx, id)
	if err != nil {
		log.Printf("ERROR place items id=%s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "items query failed")
		return
	}

	var items []placeItem
	for _, it := range rows {
		items = append(items, placeItem{ItemSummary: it.Summary(d.Signer), ListingURL: it.ListingURL})
	}

	vendors, err := d.placeVendors(ctx, id, pl.Operator())
	if err != nil {
		log.Printf("ERROR place vendors id=%s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "vendors query failed")
		return
	}

	writeJSON(w, http.StatusOK, placeDetail{
		PlaceSummary: summaries[0],
		Address:      pl.Address,
		WebsiteURL:   pl.WebsiteURL,
		Items:        nonNil(items),
		Vendors:      nonNil(vendors),
	})
}

// placeVendors returns the vendors shown on a place's page. Businesses with a
// "sells at" row come first, then businesses whose items are available there
// without one; each group is ordered by name. The operator, the fallback
// business Other and inactive businesses are never vendors. operatorID is the
// place's visible operator ("" when hidden); the store's IsOperator flag
// covers a hidden one.
func (d *Deps) placeVendors(ctx context.Context, placeID, operatorID string) ([]placeVendor, error) {
	rows, err := d.Store.PlaceVendors(ctx, placeID)
	if err != nil {
		return nil, err
	}

	var kept []VendorRow
	for _, v := range rows {
		if !v.IsActive || v.IsOperator || v.ID == OtherBusinessID || (operatorID != "" && v.ID == operatorID) {
			continue
		}
		kept = append(kept, v)
	}
	if len(kept) == 0 {
		return nil, nil
	}
	sort.SliceStable(kept, func(i, j int) bool {
		if kept[i].HasRow != kept[j].HasRow {
			return kept[i].HasRow
		}
		if a, b := strings.ToLower(kept[i].Name), strings.ToLower(kept[j].Name); a != b {
			return a < b
		}
		if kept[i].Name != kept[j].Name {
			return kept[i].Name < kept[j].Name
		}
		return kept[i].ID < kept[j].ID
	})

	ids := make([]string, len(kept))
	for i, v := range kept {
		ids[i] = v.ID
	}
	signals, err := d.Store.SignalsByBusiness(ctx, ids)
	if err != nil {
		return nil, err
	}

	vendors := make([]placeVendor, len(kept))
	for i, v := range kept {
		var logo *ImageVariants
		if v.LogoKey != nil && *v.LogoKey != "" {
			logo = d.signListVariants(*v.LogoKey, v.LogoWidth, v.LogoHeight)
		}
		vendors[i] = placeVendor{
			ID:       v.ID,
			Name:     v.Name,
			Slug:     v.Slug,
			Tier:     v.Tier,
			City:     v.City,
			State:    v.State,
			Logo:     logo,
			Schedule: v.Schedule,
			Note:     v.Note,
			Signals:  nonNil(signals[v.ID]),
		}
	}
	return vendors, nil
}
