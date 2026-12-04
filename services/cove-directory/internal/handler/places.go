package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sort"
	"strings"

	"github.com/go-chi/chi/v5"
)

// placeDetailFull is the GET /places/{id} response body.
type placeDetailFull struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	Type        string  `json:"type"`
	// TrustScore is the operator's: a place has no trust of its own.
	TrustScore float64 `json:"trust_score"`
	City       *string `json:"city,omitempty"`
	State      *string `json:"state,omitempty"`
	Address    *string `json:"address,omitempty"`
	WebsiteURL *string `json:"website_url,omitempty"`
	// OperatedBy is null when the operator has no page (inactive, or Other).
	OperatedBy *placeOperator `json:"operated_by"`
	Signals    []Signal       `json:"signals"`
	Items      []placeItem    `json:"items"`
	Vendors    []placeVendor  `json:"vendors"`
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

// placeOperator is the business that runs a place.
type placeOperator struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type placeItem struct {
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	PriceCents *int           `json:"price_cents,omitempty"`
	ListingURL *string        `json:"listing_url,omitempty"`
	Image      *ImageVariants `json:"image,omitempty"`
}

// PlaceHandler handles GET /places/{id}.
// Returns the place with its operator, the operator's signals (a place shows
// its operator's signals, no more and no fewer), the items available there and
// the businesses that sell there (see placeVendors).
// An operator without a page (inactive, or the fallback business Other) is
// hidden: operated_by is null, signals are empty and trust_score is 0.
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

	// The store already hides inactive operators and Other; the ID check
	// keeps Other hidden whatever the store returns.
	var operator *placeOperator
	var signals []Signal
	trustScore := 0.0
	if pl.OperatorID != "" && pl.OperatorID != OtherBusinessID {
		operator = &placeOperator{ID: pl.OperatorID, Name: pl.OperatorName}
		trustScore = pl.OperatorTrustScore
		signals, err = d.Store.BusinessSignals(ctx, pl.OperatorID)
		if err != nil {
			log.Printf("ERROR place signals id=%s operator=%s: %v", id, pl.OperatorID, err)
			writeError(w, http.StatusInternalServerError, "signals query failed")
			return
		}
	}

	rows, err := d.Store.PlaceItems(ctx, id)
	if err != nil {
		log.Printf("ERROR place items id=%s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "items query failed")
		return
	}

	var items []placeItem
	for _, it := range rows {
		var img *ImageVariants
		if it.MediaKey != nil && *it.MediaKey != "" {
			img = d.signListVariants(*it.MediaKey, it.ImageWidth, it.ImageHeight)
		}
		items = append(items, placeItem{
			ID:         it.ID,
			Name:       it.Name,
			PriceCents: it.PriceCents,
			ListingURL: it.ListingURL,
			Image:      img,
		})
	}

	vendors, err := d.placeVendors(ctx, id, pl.OperatorID)
	if err != nil {
		log.Printf("ERROR place vendors id=%s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "vendors query failed")
		return
	}

	writeJSON(w, http.StatusOK, placeDetailFull{
		ID:          pl.ID,
		Name:        pl.Name,
		Description: pl.Description,
		Type:        pl.Type,
		TrustScore:  trustScore,
		City:        pl.City,
		State:       pl.State,
		Address:     pl.Address,
		WebsiteURL:  pl.WebsiteURL,
		OperatedBy:  operator,
		Signals:     nonNil(signals),
		Items:       nonNil(items),
		Vendors:     nonNil(vendors),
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
