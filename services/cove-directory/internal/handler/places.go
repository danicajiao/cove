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
	Address    *string `json:"address,omitempty"`
	WebsiteURL *string `json:"website_url,omitempty"`
	// FollowerCount is how many accounts follow the place. Always sent.
	FollowerCount int           `json:"follower_count"`
	Items         []placeItem   `json:"items"`
	Vendors       []placeVendor `json:"vendors"`
	// DistanceM is set only when the request has a location.
	DistanceM *float64 `json:"distance_m,omitempty"`
	// Hours are left out when the place has no hours yet.
	Hours *placeHours `json:"hours,omitempty"`
	// OtherLocations are the other places the operator runs ("Other
	// {business} locations"). Always sent; empty when the operator has no
	// page or runs only this place.
	OtherLocations []locatedPlace `json:"other_locations"`
	// Verification is always sent.
	Verification Verification `json:"verification"`
}

// placeHours is when a place is open (the spec's PlaceHours): its openings
// each week and, for a seasonal place, the months it's open.
type placeHours struct {
	Weekly []opening `json:"weekly"`
	Season *season   `json:"season,omitempty"`
}

// opening is one opening on a day (the spec's Opening).
type opening struct {
	Day    string `json:"day"`
	Opens  string `json:"opens"`
	Closes string `json:"closes"`
}

// season is the months a seasonal place is open, inclusive (the spec's
// Season).
type season struct {
	FromMonth int `json:"from_month"`
	ToMonth   int `json:"to_month"`
}

// isoDays names the ISO days (1 = Monday) as the spec's day enum does.
var isoDays = [8]string{"", "mon", "tue", "wed", "thu", "fri", "sat", "sun"}

// hoursOf returns the place's hours for the response, or nil when it has
// no openings: a season alone says nothing about when to go.
func hoursOf(p PlaceDetailRow) *placeHours {
	if len(p.Hours) == 0 {
		return nil
	}
	h := &placeHours{Weekly: make([]opening, 0, len(p.Hours))}
	for _, r := range p.Hours {
		if r.Day < 1 || r.Day > 7 {
			continue
		}
		h.Weekly = append(h.Weekly, opening{Day: isoDays[r.Day], Opens: r.Opens, Closes: r.Closes})
	}
	if p.SeasonFromMonth != nil && p.SeasonToMonth != nil {
		h.Season = &season{FromMonth: *p.SeasonFromMonth, ToMonth: *p.SeasonToMonth}
	}
	return h
}

// locatedPlace is a place with its distance from the requested point, left
// out when the request has no location: another place on a place's page (the
// spec's OtherLocation), or one of the places a business runs (BusinessPlace).
type locatedPlace struct {
	entity.PlaceSummary
	DistanceM *float64 `json:"distance_m,omitempty"`
}

// placeVendor is a business that sells at a place without operating it (the
// spec's PlaceVendor): the shared BusinessSummary plus its "sells at" row's
// schedule and note, if any.
type placeVendor struct {
	entity.BusinessSummary
	Schedule *string `json:"schedule,omitempty"`
	Note     *string `json:"note,omitempty"`
}

// placeItem is an item available at a place (the spec's PlaceItem): the
// shared ItemSummary plus its listing there.
type placeItem struct {
	entity.ItemSummary
	ListingURL *string `json:"listing_url,omitempty"`
}

// PlaceHandler handles GET /places/{id}?lat=&lon=.
// Returns the place with its operator, the operator's signals (a place shows
// its operator's signals, no more and no fewer), the items available there,
// the businesses that sell there (see placeVendors), the operator's other
// places (other_locations) and the place's verification for the caller.
// An operator without a page (inactive, or the fallback business Other) is
// hidden: operated_by is null, signals are empty and so are other_locations.
// That matches BusinessHandler, which returns 404 for both.
// lat and lon are optional and go together: with them, the place and each
// other location have distance_m and the nearest comes first; without them,
// other locations are by name. hours are the place's openings and season,
// left out when it has none.
func (d *Deps) PlaceHandler(w http.ResponseWriter, r *http.Request) {
	// A malformed ID can't match a place.
	id, ok := parseID(chi.URLParam(r, "id"))
	if !ok {
		writeError(w, http.StatusNotFound, "place not found")
		return
	}
	lat, lon, ok := parseLocation(r.URL.Query())
	if !ok {
		writeError(w, http.StatusBadRequest, errLocation)
		return
	}
	ctx := r.Context()

	pl, err := d.Store.Place(ctx, id, lat, lon)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "place not found")
		return
	}
	if err != nil {
		log.Printf("ERROR place query id=%s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "place query failed")
		return
	}

	// Other locations need an operator with a page: Other runs every place
	// whose operator isn't known, and those aren't one business's locations.
	var locations []LocationRow
	if op := pl.Operator(); op != "" {
		locations, err = d.Store.OtherLocations(ctx, id, op, lat, lon)
		if err != nil {
			log.Printf("ERROR place other locations id=%s operator=%s: %v", id, op, err)
			writeError(w, http.StatusInternalServerError, "other locations query failed")
			return
		}
	}

	// The store hides an inactive operator and Other; the summary hides
	// Other whatever the store returns. One summary call for the place and
	// its other locations, which share the operator, so its signals load once.
	placeRows := []entity.PlaceRow{pl.PlaceRow}
	for _, l := range locations {
		placeRows = append(placeRows, l.PlaceRow)
	}
	summaries, err := d.placeSummaries(ctx, placeRows)
	if err != nil {
		log.Printf("ERROR place signals id=%s operator=%s: %v", id, pl.OperatorID, err)
		writeError(w, http.StatusInternalServerError, "signals query failed")
		return
	}
	others := make([]locatedPlace, len(locations))
	for i, l := range locations {
		others[i] = locatedPlace{PlaceSummary: summaries[i+1], DistanceM: l.DistanceM}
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

	verification, err := d.placeVerification(ctx, id, r.Header.Get("X-Cove-Uid"))
	if err != nil {
		log.Printf("ERROR place verification id=%s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "verification query failed")
		return
	}

	writeJSON(w, http.StatusOK, placeDetail{
		PlaceSummary:   summaries[0],
		Address:        pl.Address,
		WebsiteURL:     pl.WebsiteURL,
		FollowerCount:  pl.FollowerCount,
		DistanceM:      pl.DistanceM,
		Hours:          hoursOf(pl),
		Items:          nonNil(items),
		Vendors:        nonNil(vendors),
		OtherLocations: others,
		Verification:   verification,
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
		if !v.Listed() || v.IsOperator || (operatorID != "" && v.ID == operatorID) {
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

	rowsKept := make([]entity.BusinessRow, len(kept))
	for i, v := range kept {
		rowsKept[i] = v.BusinessRow
	}
	summaries, err := d.businessSummaries(ctx, rowsKept)
	if err != nil {
		return nil, err
	}

	vendors := make([]placeVendor, len(kept))
	for i, v := range kept {
		vendors[i] = placeVendor{BusinessSummary: summaries[i], Schedule: v.Schedule, Note: v.Note}
	}
	return vendors, nil
}
