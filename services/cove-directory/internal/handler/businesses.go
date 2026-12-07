package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/danicajiao/cove/packages/entity"
)

// OtherBusinessID is the fixed ID of the fallback business "Other", the maker
// of items whose maker is unknown (migration 000005_businesses). It has no
// page: GET /businesses/{id} returns 404 for it and place pages never show it
// as an operator.
const OtherBusinessID = entity.OtherBusinessID

// businessDetail is the GET /businesses/{id} response body.
type businessDetail struct {
	ID          string                `json:"id"`
	Name        string                `json:"name"`
	Slug        *string               `json:"slug,omitempty"`
	Description *string               `json:"description,omitempty"`
	Type        string                `json:"type"` // organization or individual: who can start the page
	Tier        string                `json:"tier"`
	TrustScore  float64               `json:"trust_score"`
	City        *string               `json:"city,omitempty"`
	State       *string               `json:"state,omitempty"`
	WebsiteURL  *string               `json:"website_url,omitempty"`
	Signals     []Signal              `json:"signals"`
	Places      []entity.PlaceSummary `json:"places"`
	SellsAt     []vendorPlace         `json:"sells_at"`
}

// vendorPlace is a place where a business is a vendor ("Also available at";
// the spec's VendorPlace): the shared PlaceSummary plus the "sells at" row's
// schedule and note.
type vendorPlace struct {
	entity.PlaceSummary
	Schedule *string `json:"schedule,omitempty"`
	Note     *string `json:"note,omitempty"`
}

// BusinessHandler handles GET /businesses/{id} (and the deprecated
// GET /producers/{id} alias). Returns the business with its signals, the
// places it operates and the places where it is a vendor.
func (d *Deps) BusinessHandler(w http.ResponseWriter, r *http.Request) {
	// A malformed ID can't match a business. The fallback business has no page.
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok || id == OtherBusinessID {
		writeError(w, http.StatusNotFound, "business not found")
		return
	}
	ctx := r.Context()

	b, err := d.Store.Business(ctx, id)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "business not found")
		return
	}
	if err != nil {
		log.Printf("ERROR business query id=%s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "business query failed")
		return
	}
	signals, err := d.Store.BusinessSignals(ctx, id)
	if err != nil {
		log.Printf("ERROR business signals id=%s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "signals query failed")
		return
	}

	places, err := d.Store.BusinessPlaces(ctx, id)
	if err != nil {
		log.Printf("ERROR business places id=%s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "places query failed")
		return
	}

	sellsAtRows, err := d.Store.BusinessSellsAt(ctx, id)
	if err != nil {
		log.Printf("ERROR business sells at id=%s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "sells at query failed")
		return
	}

	// One summary call for both lists, so the operators' signals load once.
	rows := append([]entity.PlaceRow{}, places...)
	for _, p := range sellsAtRows {
		rows = append(rows, p.PlaceRow)
	}
	summaries, err := d.placeSummaries(ctx, rows)
	if err != nil {
		log.Printf("ERROR business place signals id=%s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "signals query failed")
		return
	}
	sellsAt := make([]vendorPlace, len(sellsAtRows))
	for i, p := range sellsAtRows {
		sellsAt[i] = vendorPlace{PlaceSummary: summaries[len(places)+i], Schedule: p.Schedule, Note: p.Note}
	}

	writeJSON(w, http.StatusOK, businessDetail{
		ID:          b.ID,
		Name:        b.Name,
		Slug:        b.Slug,
		Description: b.Description,
		Type:        b.Type,
		Tier:        b.Tier,
		TrustScore:  b.TrustScore,
		City:        b.City,
		State:       b.State,
		WebsiteURL:  b.WebsiteURL,
		Signals:     nonNil(signals),
		Places:      nonNil(summaries[:len(places)]),
		SellsAt:     nonNil(sellsAt),
	})
}
