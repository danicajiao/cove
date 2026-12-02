package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// OtherBusinessSlug is the slug of the fallback business for items whose maker
// is unknown. It has no page, so GET /businesses/{id} returns 404 for it.
const OtherBusinessSlug = "other"

// businessDetail is the GET /businesses/{id} response body.
type businessDetail struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Slug        *string         `json:"slug,omitempty"`
	Description *string         `json:"description,omitempty"`
	Tier        string          `json:"tier"`
	TrustScore  float64         `json:"trust_score"`
	City        *string         `json:"city,omitempty"`
	State       *string         `json:"state,omitempty"`
	WebsiteURL  *string         `json:"website_url,omitempty"`
	Signals     []Signal        `json:"signals"`
	Places      []BusinessPlace `json:"places"`
}

// BusinessPlace is a place a business operates ("Their locations").
type BusinessPlace struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
	Slug string `json:"slug,omitempty"`
}

// BusinessHandler handles GET /businesses/{id} (and the deprecated
// GET /producers/{id} alias). Returns the business with its signals and the
// places it operates.
func (d *Deps) BusinessHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing business id")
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
	// The fallback business for unknown makers has no page.
	if b.Slug != nil && *b.Slug == OtherBusinessSlug {
		writeError(w, http.StatusNotFound, "business not found")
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

	writeJSON(w, http.StatusOK, businessDetail{
		ID:          b.ID,
		Name:        b.Name,
		Slug:        b.Slug,
		Description: b.Description,
		Tier:        b.Tier,
		TrustScore:  b.TrustScore,
		City:        b.City,
		State:       b.State,
		WebsiteURL:  b.WebsiteURL,
		Signals:     signals,
		Places:      places,
	})
}
