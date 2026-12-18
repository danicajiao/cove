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

// businessDetail is the GET /businesses/{id} response body (the spec's
// BusinessDetail): the shared BusinessSummary plus what the business's page
// shows.
type businessDetail struct {
	entity.BusinessSummary
	WebsiteURL *string `json:"website_url,omitempty"`
	// FollowerCount is how many accounts follow the business. Always sent.
	FollowerCount int            `json:"follower_count"`
	Places        []locatedPlace `json:"places"`
	SellsAt       []vendorPlace  `json:"sells_at"`
	// Verification is always sent.
	Verification Verification `json:"verification"`
}

// vendorPlace is a place where a business is a vendor ("Also available at";
// the spec's VendorPlace): the shared PlaceSummary plus the "sells at" row's
// schedule and note, and its distance when the request has a location.
type vendorPlace struct {
	entity.PlaceSummary
	Schedule  *string  `json:"schedule,omitempty"`
	Note      *string  `json:"note,omitempty"`
	DistanceM *float64 `json:"distance_m,omitempty"`
}

// BusinessHandler handles GET /businesses/{id}?lat=&lon= (and the deprecated
// GET /producers/{id} alias). Returns the business's summary (with its
// signals), the places it operates, the places where it is a vendor and its
// verification for the caller.
// lat and lon are optional and go together, as on PlaceHandler: with them,
// each place in both lists has distance_m and the nearest comes first;
// without them, both lists are by name.
func (d *Deps) BusinessHandler(w http.ResponseWriter, r *http.Request) {
	// A malformed ID can't match a business. The fallback business has no page.
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok || id == OtherBusinessID {
		writeError(w, http.StatusNotFound, "business not found")
		return
	}
	lat, lon, ok := parseLocation(r.URL.Query())
	if !ok {
		writeError(w, http.StatusBadRequest, errLocation)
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
	business, err := d.businessSummaries(ctx, []entity.BusinessRow{b.BusinessRow})
	if err != nil {
		log.Printf("ERROR business signals id=%s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "signals query failed")
		return
	}

	places, err := d.Store.BusinessPlaces(ctx, id, lat, lon)
	if err != nil {
		log.Printf("ERROR business places id=%s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "places query failed")
		return
	}

	sellsAtRows, err := d.Store.BusinessSellsAt(ctx, id, lat, lon)
	if err != nil {
		log.Printf("ERROR business sells at id=%s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "sells at query failed")
		return
	}

	// One summary call for both lists, so the operators' signals load once.
	rows := make([]entity.PlaceRow, 0, len(places)+len(sellsAtRows))
	for _, p := range places {
		rows = append(rows, p.PlaceRow)
	}
	for _, p := range sellsAtRows {
		rows = append(rows, p.PlaceRow)
	}
	summaries, err := d.placeSummaries(ctx, rows)
	if err != nil {
		log.Printf("ERROR business place signals id=%s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "signals query failed")
		return
	}
	operated := make([]locatedPlace, len(places))
	for i, p := range places {
		operated[i] = locatedPlace{PlaceSummary: summaries[i], DistanceM: p.DistanceM}
	}
	sellsAt := make([]vendorPlace, len(sellsAtRows))
	for i, p := range sellsAtRows {
		sellsAt[i] = vendorPlace{PlaceSummary: summaries[len(places)+i], Schedule: p.Schedule, Note: p.Note, DistanceM: p.DistanceM}
	}

	verification, err := d.businessVerification(ctx, id, r.Header.Get("X-Cove-Uid"))
	if err != nil {
		log.Printf("ERROR business verification id=%s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "verification query failed")
		return
	}

	writeJSON(w, http.StatusOK, businessDetail{
		BusinessSummary: business[0],
		WebsiteURL:      b.WebsiteURL,
		FollowerCount:   b.FollowerCount,
		Places:          nonNil(operated),
		SellsAt:         nonNil(sellsAt),
		Verification:    verification,
	})
}
