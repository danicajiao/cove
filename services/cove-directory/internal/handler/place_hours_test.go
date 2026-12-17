package handler

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestPlaceHandler_HoursAndDistance(t *testing.T) {
	store := newTestStore()
	p := store.places[cafeID]
	p.DistanceM = float64Ptr(1200)
	p.Hours = []HoursRow{{Day: 7, Opens: "09:00", Closes: "13:00"}, {Day: 2, Opens: "07:00", Closes: "11:30"}, {Day: 2, Opens: "13:00", Closes: "18:00"}}
	p.SeasonFromMonth, p.SeasonToMonth = intPtr(5), intPtr(11)
	store.places[cafeID] = p

	rec := serve(t, store, "/places/"+cafeID+"?lat=39.6&lon=-104.99")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	var got struct {
		DistanceM *float64   `json:"distance_m"`
		Hours     placeHours `json:"hours"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.DistanceM == nil || *got.DistanceM != 1200 {
		t.Errorf("distance_m = %v, want 1200", got.DistanceM)
	}
	// The store's order is kept; days are named as the spec's enum.
	want := []opening{{"sun", "09:00", "13:00"}, {"tue", "07:00", "11:30"}, {"tue", "13:00", "18:00"}}
	if len(got.Hours.Weekly) != len(want) {
		t.Fatalf("weekly = %+v, want %+v", got.Hours.Weekly, want)
	}
	for i := range want {
		if got.Hours.Weekly[i] != want[i] {
			t.Errorf("weekly[%d] = %+v, want %+v", i, got.Hours.Weekly[i], want[i])
		}
	}
	if got.Hours.Season == nil || got.Hours.Season.FromMonth != 5 || got.Hours.Season.ToMonth != 11 {
		t.Errorf("season = %+v, want May to November", got.Hours.Season)
	}
}

func TestPlaceHandler_NoHoursNoDistance(t *testing.T) {
	store := newTestStore()
	// A season without openings says nothing about when to go: no hours.
	p := store.places[cafeID]
	p.SeasonFromMonth, p.SeasonToMonth = intPtr(5), intPtr(11)
	store.places[cafeID] = p

	rec := serve(t, store, "/places/"+cafeID)
	var got map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"hours", "distance_m"} {
		if v, ok := got[key]; ok {
			t.Errorf("%s = %s, want it left out", key, v)
		}
	}
}
