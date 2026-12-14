package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/danicajiao/cove/packages/entity"
)

const (
	littletonID = "a0000000-0000-0000-0000-000000000010"
	onlineID    = "a0000000-0000-0000-0000-000000000011"
)

func float64Ptr(v float64) *float64 { return &v }

// withMangoLocations gives Mango Tree Coffee three places besides the
// Englewood café, in the order the store returns them (nearest first, the
// online store last), plus the café itself, which the store leaves out.
func withMangoLocations(store *fakeStore) *fakeStore {
	mango := func(id, name, typ string) entity.PlaceRow {
		return entity.PlaceRow{ID: id, Name: name, Type: typ, City: strPtr("Littleton"), State: strPtr("CO"),
			OperatorID: mangoID, OperatorName: "Mango Tree Coffee"}
	}
	store.locations = map[string][]LocationRow{mangoID: {
		{PlaceRow: mango(littletonID, "Mango Tree Littleton", "cafe"), DistanceM: float64Ptr(850.5)},
		{PlaceRow: mango(cafeID, "Mango Tree Englewood", "cafe"), DistanceM: float64Ptr(10)},
		{PlaceRow: mango(marketID, "Mango Tree Roastery", "shop"), DistanceM: float64Ptr(4200)},
		{PlaceRow: mango(onlineID, "Mango Tree Online", "online")},
	}}
	return store
}

func otherLocations(t *testing.T, store *fakeStore, path string) []otherLocation {
	t.Helper()
	rec := serve(t, store, path)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s = %d: %s", path, rec.Code, rec.Body)
	}
	var got placeDetail
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	return got.OtherLocations
}

func TestPlaceHandler_OtherLocationsNearestFirst(t *testing.T) {
	store := withMangoLocations(newTestStore())
	got := otherLocations(t, store, "/places/"+cafeID+"?lat=39.6&lon=-104.99")

	if store.locPlace != cafeID || store.locOperator != mangoID || store.locLat == nil || *store.locLat != 39.6 ||
		store.locLon == nil || *store.locLon != -104.99 {
		t.Errorf("OtherLocations(%s, %s, %v, %v), want the café, its operator and the point",
			store.locPlace, store.locOperator, store.locLat, store.locLon)
	}

	// Never the place itself; the store's order (nearest first) is kept.
	want := []string{littletonID, marketID, onlineID}
	if len(got) != len(want) {
		t.Fatalf("other_locations = %+v, want %v", got, want)
	}
	for i, l := range got {
		if l.ID != want[i] {
			t.Errorf("other_locations[%d] = %s, want %s", i, l.ID, want[i])
		}
	}
	if got[0].DistanceM == nil || *got[0].DistanceM != 850.5 || got[1].DistanceM == nil || *got[1].DistanceM != 4200 {
		t.Errorf("distances = %v, %v; want 850.5, 4200", got[0].DistanceM, got[1].DistanceM)
	}
	if got[2].DistanceM != nil {
		t.Errorf("online store distance_m = %v, want none", *got[2].DistanceM)
	}

	// Each is a PlaceSummary with the operator and its signals, which load
	// once for the place and its other locations.
	l := got[0]
	if l.Name != "Mango Tree Littleton" || l.Type != "cafe" || l.City == nil || *l.City != "Littleton" ||
		l.OperatedBy == nil || l.OperatedBy.ID != mangoID || len(l.Signals) != 1 || l.Signals[0].Code != "b_corp" {
		t.Errorf("other_locations[0] = %+v", l)
	}
	if len(store.signalIDs) != 1 || store.signalIDs[0] != mangoID {
		t.Errorf("signals fetched for %v, want only the operator", store.signalIDs)
	}
}

func TestPlaceHandler_OtherLocationsWithoutLocation(t *testing.T) {
	store := withMangoLocations(newTestStore())
	rec := serve(t, store, "/places/"+cafeID)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	if store.locCalls != 1 || store.locLat != nil || store.locLon != nil {
		t.Errorf("OtherLocations calls = %d with %v, %v; want one with no point", store.locCalls, store.locLat, store.locLon)
	}
	var raw struct {
		OtherLocations []map[string]json.RawMessage `json:"other_locations"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	if len(raw.OtherLocations) != 3 {
		t.Fatalf("other_locations = %d, want 3", len(raw.OtherLocations))
	}
	// A place without a distance (here the online store) leaves the key out
	// rather than sending null.
	if _, ok := raw.OtherLocations[2]["distance_m"]; ok {
		t.Errorf("online store has distance_m: %s", raw.OtherLocations[2]["distance_m"])
	}
}

func TestPlaceHandler_OnlyLocationHasNoOtherLocations(t *testing.T) {
	store := newTestStore()
	store.locations = map[string][]LocationRow{mangoID: {{PlaceRow: store.places[cafeID].PlaceRow}}}
	rec := serve(t, store, "/places/"+cafeID)
	var got map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if string(got["other_locations"]) != "[]" {
		t.Errorf("other_locations = %s, want []", got["other_locations"])
	}
}

func TestPlaceHandler_BadLocationIs400(t *testing.T) {
	for _, query := range []string{"lat=39.6", "lon=-104.99", "lat=91&lon=0", "lat=0&lon=181", "lat=x&lon=0"} {
		store := newTestStore()
		store.err = errors.New("store must not be called")
		rec := serve(t, store, "/places/"+cafeID+"?"+query)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400: %s", query, rec.Code, rec.Body)
			continue
		}
		var body map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["error"] != errLocation {
			t.Errorf("%s: body = %s, want error %q", query, rec.Body, errLocation)
		}
	}
}

func TestPlaceHandler_OtherLocationsErrorIs500(t *testing.T) {
	store := &erroringLocations{fakeStore: withMangoLocations(newTestStore())}
	rec := serve(t, store, "/places/"+cafeID)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500: %s", rec.Code, rec.Body)
	}
}

// erroringLocations fails only OtherLocations.
type erroringLocations struct{ *fakeStore }

func (e *erroringLocations) OtherLocations(_ context.Context, _, _ string, _, _ *float64) ([]LocationRow, error) {
	return nil, errors.New("boom")
}
