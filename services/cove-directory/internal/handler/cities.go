package handler

import (
	"errors"
	"log"
	"math"
	"net/http"
	"strconv"
)

// nearestCity is the GET /cities/nearest response body.
type nearestCity struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	State     string  `json:"state"`
	DistanceM float64 `json:"distance_m"`
	// Image is null until the city has a header photo; the app shows its
	// bundled fallback photo then.
	Image *ImageVariants `json:"image"`
}

// NearestCityHandler handles GET /cities/nearest?lat=&lon=: the closest
// active city whose radius covers the point, for the Home header photo. 404
// when no city covers it; the app then shows its bundled fallback photo. The
// badge text comes from reverse geocoding on the device, not from here.
func (d *Deps) NearestCityHandler(w http.ResponseWriter, r *http.Request) {
	lat, okLat := parseCoord(r.URL.Query().Get("lat"), 90)
	lon, okLon := parseCoord(r.URL.Query().Get("lon"), 180)
	if !okLat || !okLon {
		writeError(w, http.StatusBadRequest, "lat and lon are required: lat within ±90, lon within ±180")
		return
	}

	c, err := d.Store.NearestCity(r.Context(), lat, lon)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "no city covers this location")
		return
	}
	if err != nil {
		log.Printf("ERROR nearest city lat=%v lon=%v: %v", lat, lon, err)
		writeError(w, http.StatusInternalServerError, "city query failed")
		return
	}

	var img *ImageVariants
	if c.ImageKey != nil {
		img = d.signHeaderVariants(*c.ImageKey, c.ImageWidth, c.ImageHeight)
	}
	writeJSON(w, http.StatusOK, nearestCity{
		ID:        c.ID,
		Name:      c.Name,
		State:     c.State,
		DistanceM: c.DistanceM,
		Image:     img,
	})
}

// parseCoord parses a latitude or longitude and checks it's within ±limit.
func parseCoord(raw string, limit float64) (float64, bool) {
	if raw == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(v) || v < -limit || v > limit {
		return 0, false
	}
	return v, true
}
