package handler

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/danicajiao/cove/packages/entity"
)

const (
	defaultListLimit = 10
	maxListLimit     = 50
)

// nearbyPlace is one result of GET /places (the spec's NearbyPlace): the
// shared PlaceSummary plus its distance from the requested point.
type nearbyPlace struct {
	entity.PlaceSummary
	DistanceM float64 `json:"distance_m"`
}

// featuredBusiness is one result of GET /businesses (the spec's
// FeaturedBusiness): the shared BusinessSummary plus its distance.
type featuredBusiness struct {
	entity.BusinessSummary
	// DistanceM is to the business's nearest place; absent without a
	// location or a place.
	DistanceM *float64 `json:"distance_m,omitempty"`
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
	summaryRows := make([]entity.PlaceRow, len(rows))
	for i, p := range rows {
		summaryRows[i] = p.PlaceRow
	}
	summaries, err := d.placeSummaries(ctx, summaryRows)
	if err != nil {
		log.Printf("ERROR nearby places signals: %v", err)
		writeError(w, http.StatusInternalServerError, "signals query failed")
		return
	}

	places := make([]nearbyPlace, len(rows))
	for i, p := range rows {
		places[i] = nearbyPlace{PlaceSummary: summaries[i], DistanceM: p.DistanceM}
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
	summaryRows := make([]entity.BusinessRow, len(rows))
	for i, b := range rows {
		summaryRows[i] = b.BusinessRow
	}
	summaries, err := d.businessSummaries(ctx, summaryRows)
	if err != nil {
		log.Printf("ERROR featured businesses signals: %v", err)
		writeError(w, http.StatusInternalServerError, "signals query failed")
		return
	}

	businesses := make([]featuredBusiness, len(rows))
	for i, b := range rows {
		businesses[i] = featuredBusiness{BusinessSummary: summaries[i], DistanceM: b.DistanceM}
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
