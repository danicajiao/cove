package handler

import (
	"errors"
	"log"
	"net/http"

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
// its operator's signals, no more and no fewer) and the items available there.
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
	})
}
