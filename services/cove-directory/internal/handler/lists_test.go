package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/danicajiao/cove/packages/entity"
)

func TestNearbyPlacesHandler_ResultsAndOperatorSignals(t *testing.T) {
	store := &fakeStore{
		nearby: []NearbyPlaceRow{
			{PlaceRow: entity.PlaceRow{ID: "p1", Name: "South Pearl Street Market", Type: "market",
				OperatorID: "b1", OperatorName: "Jarman and Co",
				ImageKey: strPtr("images/places/spsm.jpg"), ImageWidth: 1200, ImageHeight: 800}, DistanceM: 1200},
			// Operator hidden by the store (inactive): no operated_by, no signals.
			{PlaceRow: entity.PlaceRow{ID: "p2", Name: "Corner Shop", Type: "shop", Kind: strPtr("Vintage & Bar")}, DistanceM: 5000},
			// Other as operator is hidden even if the store returns it.
			{PlaceRow: entity.PlaceRow{ID: "p3", Name: "Unknown Stall", Type: "shop", OperatorID: otherID, OperatorName: "Other"}, DistanceM: 7000},
		},
		signals: map[string][]Signal{
			"b1":    {{Code: "b_corp", Name: "B Corp Certified", ShortName: strPtr("B Corp"), Weight: 3, Status: "verified"}},
			otherID: {{Code: "should_not_show", Name: "Hidden", Weight: 1, Status: "verified"}},
		},
	}
	rec := serve(t, store, "/places?lat=39.68&lon=-104.98&limit=5")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	if store.listLimit != 5 || *store.listLat != 39.68 || *store.listLon != -104.98 {
		t.Errorf("store called with lat=%v lon=%v limit=%d", *store.listLat, *store.listLon, store.listLimit)
	}
	if len(store.signalIDs) != 1 || store.signalIDs[0] != "b1" {
		t.Errorf("signals fetched for %v, want only the visible operator b1", store.signalIDs)
	}

	var body struct {
		Places []map[string]any `json:"places"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Places) != 3 {
		t.Fatalf("got %d places, want 3", len(body.Places))
	}
	first, second := body.Places[0], body.Places[1]
	if first["distance_m"] != float64(1200) || first["type"] != "market" {
		t.Errorf("first = %v, want the market at 1200 m", first)
	}
	if third := body.Places[2]; third["operated_by"] != nil || len(third["signals"].([]any)) != 0 {
		t.Errorf("Other operator: operated_by = %v, signals = %v", third["operated_by"], third["signals"])
	}
	if op, _ := first["operated_by"].(map[string]any); op["name"] != "Jarman and Co" {
		t.Errorf("operated_by = %v", first["operated_by"])
	}
	sigs := first["signals"].([]any)
	if len(sigs) != 1 || sigs[0].(map[string]any)["short_name"] != "B Corp" {
		t.Errorf("signals = %v, want b_corp with short_name B Corp", sigs)
	}
	img, _ := first["image"].(map[string]any)
	if img["thumb"] == nil || img["md"] == nil || img["lg"] == nil || img["fit"] != "cover" {
		t.Errorf("image = %v, want signed thumb through lg, fit cover", img)
	}
	if second["operated_by"] != nil || len(second["signals"].([]any)) != 0 {
		t.Errorf("hidden operator: operated_by = %v, signals = %v", second["operated_by"], second["signals"])
	}
	if second["kind"] != "Vintage & Bar" {
		t.Errorf("kind = %v", second["kind"])
	}
	if _, ok := second["image"]; ok {
		t.Errorf("image present without a photo: %v", second["image"])
	}
}

func TestNearbyPlacesHandler_Empty(t *testing.T) {
	rec := serve(t, &fakeStore{}, "/places?lat=39&lon=-104")
	if rec.Code != http.StatusOK || rec.Body.String() != "{\"places\":[]}\n" {
		t.Errorf("status = %d, body %q, want 200 with an empty list", rec.Code, rec.Body)
	}
}

func TestNearbyPlacesHandler_DefaultLimit(t *testing.T) {
	store := &fakeStore{}
	serve(t, store, "/places?lat=39&lon=-104")
	if store.listLimit != defaultListLimit {
		t.Errorf("limit = %d, want %d", store.listLimit, defaultListLimit)
	}
}

func TestNearbyPlacesHandler_BadParamsAre400(t *testing.T) {
	for _, q := range []string{
		"", "lat=39", "lon=-104", "lat=x&lon=-104", "lat=91&lon=0", "lat=0&lon=181",
		"lat=39&lon=-104&limit=0", "lat=39&lon=-104&limit=51", "lat=39&lon=-104&limit=ten",
	} {
		if rec := serve(t, &fakeStore{}, "/places?"+q); rec.Code != http.StatusBadRequest {
			t.Errorf("?%s: status = %d, want 400", q, rec.Code)
		}
	}
}

func TestNearbyPlacesHandler_StoreErrorIs500(t *testing.T) {
	if rec := serve(t, &fakeStore{err: errors.New("boom")}, "/places?lat=39&lon=-104"); rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestFeaturedBusinessesHandler_Results(t *testing.T) {
	d := 1200.0
	store := &fakeStore{
		featured: []FeaturedBusinessRow{
			{BusinessRow: entity.BusinessRow{
				ID: "b1", Name: "Jarman and Co", Type: "organization", Kind: strPtr("Events"), Tier: "verified_business", Active: true,
				LogoKey: strPtr("images/businesses/jarman-logo.png"), LogoWidth: 400, LogoHeight: 400,
			}, DistanceM: &d},
			{BusinessRow: entity.BusinessRow{ID: "b2", Name: "Onyx Coffee Lab", Type: "organization", Tier: "individual_lister", Active: true}},
		},
		signals: map[string][]Signal{
			"b1": {{Code: "b_corp", Name: "B Corp Certified", ShortName: strPtr("B Corp"), Weight: 3, Status: "verified"}},
			"b2": {{Code: "fair_trade", Name: "Fair Trade Certified", ShortName: strPtr("Fair Trade Goods"), Weight: 2, Status: "verified"}},
		},
	}
	rec := serve(t, store, "/businesses?lat=39.68&lon=-104.98")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	if store.listLat == nil || store.listLon == nil || store.listLimit != defaultListLimit {
		t.Errorf("store called with lat=%v lon=%v limit=%d", store.listLat, store.listLon, store.listLimit)
	}
	var body struct {
		Businesses []map[string]any `json:"businesses"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Businesses) != 2 {
		t.Fatalf("got %d businesses, want 2", len(body.Businesses))
	}
	jarman, onyx := body.Businesses[0], body.Businesses[1]
	// Each is a BusinessSummary plus distance_m.
	if jarman["kind"] != "Events" || jarman["type"] != "organization" || jarman["tier"] != "verified_business" ||
		jarman["distance_m"] != 1200.0 || jarman["logo"] == nil {
		t.Errorf("jarman = %v", jarman)
	}
	if _, ok := jarman["cover"]; ok {
		t.Errorf("cover present without one: %v", jarman["cover"])
	}
	if _, ok := onyx["distance_m"]; ok {
		t.Errorf("distance_m present without a place: %v", onyx["distance_m"])
	}
	if sigs := onyx["signals"].([]any); len(sigs) != 1 || sigs[0].(map[string]any)["short_name"] != "Fair Trade Goods" {
		t.Errorf("onyx signals = %v", sigs)
	}
}

func TestFeaturedBusinessesHandler_NoLocation(t *testing.T) {
	store := &fakeStore{}
	rec := serve(t, store, "/businesses")
	if rec.Code != http.StatusOK || rec.Body.String() != "{\"businesses\":[]}\n" {
		t.Errorf("status = %d, body %q", rec.Code, rec.Body)
	}
	if store.listLat != nil || store.listLon != nil {
		t.Errorf("store got a location without one: %v %v", store.listLat, store.listLon)
	}
}

func TestFeaturedBusinessesHandler_BadParamsAre400(t *testing.T) {
	for _, q := range []string{"lat=39", "lon=-104", "lat=x&lon=1", "limit=0", "limit=51"} {
		if rec := serve(t, &fakeStore{}, "/businesses?"+q); rec.Code != http.StatusBadRequest {
			t.Errorf("?%s: status = %d, want 400", q, rec.Code)
		}
	}
}
