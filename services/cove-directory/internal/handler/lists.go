package handler

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
)

const (
	defaultListLimit = 10
	maxListLimit     = 50
)

// placeListItem is one result of GET /places.
type placeListItem struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Type        string  `json:"type"`
	Kind        *string `json:"kind,omitempty"`
	City        *string `json:"city,omitempty"`
	State       *string `json:"state,omitempty"`
	Description *string `json:"description,omitempty"`
	DistanceM   float64 `json:"distance_m"`
	// OperatedBy is null when the operator has no page (inactive, or Other).
	OperatedBy *placeOperator `json:"operated_by"`
	// Signals are the operator's, as on the place view.
	Signals []Signal       `json:"signals"`
	Image   *ImageVariants `json:"image,omitempty"`
}

// businessListItem is one result of GET /businesses.
type businessListItem struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Kind        *string `json:"kind,omitempty"`
	City        *string `json:"city,omitempty"`
	State       *string `json:"state,omitempty"`
	Description *string `json:"description,omitempty"`
	// DistanceM is to the business's nearest place; absent without a
	// location or a place.
	DistanceM *float64       `json:"distance_m,omitempty"`
	Signals   []Signal       `json:"signals"`
	Logo      *ImageVariants `json:"logo,omitempty"`
	Cover     *ImageVariants `json:"cover,omitempty"`
}

// NearbyPlacesHandler handles GET /places?lat=&lon=&limit=: active places
// with a location, nearest first, for Home's "Places near you". Online
// stores are never listed. lat and lon are required.
func (d *Deps) NearbyPlacesHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	lat, okLat := parseCoord(q.Get("lat"), 90)
	lon, okLon := parseCoord(q.Get("lon"), 180)
	if !okLat || !okLon {
		writeError(w, http.StatusBadRequest, "lat and lon are required: lat within ±90, lon within ±180")
		return
	}
	limit, ok := parseLimit(q.Get("limit"))
	if !ok {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("limit must be 1 to %d", maxListLimit))
		return
	}
	ctx := r.Context()

	rows, err := d.Store.NearbyPlaces(ctx, lat, lon, limit)
	if err != nil {
		log.Printf("ERROR nearby places lat=%v lon=%v: %v", lat, lon, err)
		writeError(w, http.StatusInternalServerError, "places query failed")
		return
	}
	var operators []string
	for _, p := range rows {
		if p.OperatorID != "" {
			operators = append(operators, p.OperatorID)
		}
	}
	signals, err := d.Store.SignalsByBusiness(ctx, operators)
	if err != nil {
		log.Printf("ERROR nearby places signals: %v", err)
		writeError(w, http.StatusInternalServerError, "signals query failed")
		return
	}

	places := make([]placeListItem, 0, len(rows))
	for _, p := range rows {
		item := placeListItem{
			ID: p.ID, Name: p.Name, Type: p.Type, Kind: p.Kind,
			City: p.City, State: p.State, Description: p.Description,
			DistanceM: p.DistanceM,
			Signals:   []Signal{},
		}
		if p.OperatorID != "" {
			item.OperatedBy = &placeOperator{ID: p.OperatorID, Name: p.OperatorName}
			item.Signals = nonNil(signals[p.OperatorID])
		}
		if p.ImageKey != nil {
			item.Image = d.signListVariants(*p.ImageKey, p.ImageWidth, p.ImageHeight)
		}
		places = append(places, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{"places": places})
}

// FeaturedBusinessesHandler handles GET /businesses?lat=&lon=&limit=: active
// businesses with at least one active signal, for Home's "Businesses with
// purpose". With lat and lon they're ordered by their nearest place,
// otherwise by name. lat and lon go together.
func (d *Deps) FeaturedBusinessesHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var lat, lon *float64
	if q.Get("lat") != "" || q.Get("lon") != "" {
		la, okLat := parseCoord(q.Get("lat"), 90)
		lo, okLon := parseCoord(q.Get("lon"), 180)
		if !okLat || !okLon {
			writeError(w, http.StatusBadRequest, "lat and lon go together: lat within ±90, lon within ±180")
			return
		}
		lat, lon = &la, &lo
	}
	limit, ok := parseLimit(q.Get("limit"))
	if !ok {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("limit must be 1 to %d", maxListLimit))
		return
	}
	ctx := r.Context()

	rows, err := d.Store.FeaturedBusinesses(ctx, lat, lon, limit)
	if err != nil {
		log.Printf("ERROR featured businesses: %v", err)
		writeError(w, http.StatusInternalServerError, "businesses query failed")
		return
	}
	ids := make([]string, 0, len(rows))
	for _, b := range rows {
		ids = append(ids, b.ID)
	}
	signals, err := d.Store.SignalsByBusiness(ctx, ids)
	if err != nil {
		log.Printf("ERROR featured businesses signals: %v", err)
		writeError(w, http.StatusInternalServerError, "signals query failed")
		return
	}

	businesses := make([]businessListItem, 0, len(rows))
	for _, b := range rows {
		item := businessListItem{
			ID: b.ID, Name: b.Name, Kind: b.Kind,
			City: b.City, State: b.State, Description: b.Description,
			DistanceM: b.DistanceM,
			Signals:   nonNil(signals[b.ID]),
		}
		if b.LogoKey != nil {
			item.Logo = d.signListVariants(*b.LogoKey, b.LogoW, b.LogoH)
		}
		if b.CoverKey != nil {
			item.Cover = d.signListVariants(*b.CoverKey, b.CoverW, b.CoverH)
		}
		businesses = append(businesses, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{"businesses": businesses})
}

// parseLimit parses a list limit: defaultListLimit when empty, otherwise an
// integer from 1 to maxListLimit.
func parseLimit(raw string) (int, bool) {
	if raw == "" {
		return defaultListLimit, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > maxListLimit {
		return 0, false
	}
	return n, true
}
