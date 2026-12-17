package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/danicajiao/cove/packages/entity"
)

// serveNoDB routes a GET to the item handlers with no database, so a request
// that reaches the database panics. The cases here must answer before then.
func serveNoDB(t *testing.T, target string) *httptest.ResponseRecorder {
	t.Helper()
	d := &Deps{}
	r := chi.NewRouter()
	r.Get("/items", d.ItemsHandler)
	r.Get("/items/{id}", d.ItemHandler)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

const testItemID = "c0000000-0000-0000-0000-000000000001"

func TestItemHandler_BadLocationIs400(t *testing.T) {
	for _, query := range []string{
		"lat=39.7",                // lon missing
		"lon=-104.9",              // lat missing
		"lat=&lon=-104.9",         // lat empty
		"lat=91&lon=0",            // lat out of range
		"lat=0&lon=-180.5",        // lon out of range
		"lat=north&lon=-104.9",    // not a number
		"lat=NaN&lon=-104.9",      // NaN
		"lat=39.7&lon=-104.9,1.0", // trailing junk
	} {
		rec := serveNoDB(t, "/items/"+testItemID+"?"+query)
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

func TestParseLocation(t *testing.T) {
	for _, tc := range []struct {
		query  string
		ok     bool
		hasLoc bool
	}{
		{"", true, false},
		{"lat=39.68&lon=-104.98", true, true},
		{"lat=-90&lon=180", true, true},
		{"lat=39.68", false, false},
		{"lat=90.01&lon=0", false, false},
	} {
		q, _ := url.ParseQuery(tc.query)
		lat, lon, ok := parseLocation(q)
		if ok != tc.ok || (lat != nil) != tc.hasLoc || (lon != nil) != tc.hasLoc {
			t.Errorf("parseLocation(%q) = %v, %v, %v; want ok=%v location=%v", tc.query, lat, lon, ok, tc.ok, tc.hasLoc)
		}
	}
	q, _ := url.ParseQuery("lat=39.68&lon=-104.98")
	if lat, lon, _ := parseLocation(q); *lat != 39.68 || *lon != -104.98 {
		t.Errorf("parseLocation = %v, %v; want 39.68, -104.98", *lat, *lon)
	}
}

func TestItemsHandler_BadParamsAre400(t *testing.T) {
	for query, msg := range map[string]string{
		"":                       "business_id is required and must be a UUID",
		"business_id=":           "business_id is required and must be a UUID",
		"business_id=not-a-uuid": "business_id is required and must be a UUID",
		"business_id=b0000000000000000000000000000001": "business_id is required and must be a UUID",
		"business_id=" + testItemID + "&limit=0":       "limit must be 1 to 50",
		"business_id=" + testItemID + "&limit=51":      "limit must be 1 to 50",
		"business_id=" + testItemID + "&limit=x":       "limit must be 1 to 50",
	} {
		rec := serveNoDB(t, "/items?"+query)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%q: status = %d, want 400: %s", query, rec.Code, rec.Body)
			continue
		}
		var body map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["error"] != msg {
			t.Errorf("%q: body = %s, want error %q", query, rec.Body, msg)
		}
	}
}

// Other has no page, so "More from" never lists its items. The handler
// answers without a query.
func TestItemsHandler_OtherHasNoItems(t *testing.T) {
	for _, id := range []string{OtherBusinessID, strings.ToUpper(OtherBusinessID)} {
		rec := serveNoDB(t, "/items?business_id="+id)
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"items":[]}` {
			t.Errorf("%s: %d %s, want 200 with no items", id, rec.Code, rec.Body)
		}
	}
}

func TestParseItemListLimit(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want int
		ok   bool
	}{
		{"", defaultItemListLimit, true},
		{"1", 1, true},
		{"5", 5, true},
		{"50", 50, true},
		{"0", 0, false},
		{"51", 0, false},
		{"2.5", 0, false},
	} {
		if got, ok := parseItemListLimit(tc.raw); got != tc.want || ok != tc.ok {
			t.Errorf("parseItemListLimit(%q) = %d, %v; want %d, %v", tc.raw, got, ok, tc.want, tc.ok)
		}
	}
}

// An item's place is a flat PlaceSummary plus listing_url and distance_m;
// both are left out when unset.
func TestItemPlace_JSON(t *testing.T) {
	sum := entity.PlaceRow{
		ID: "p1", Name: "Mango Tree Englewood", Type: "cafe", City: strPtr("Englewood"), State: strPtr("CO"),
		OperatorID: "b1", OperatorName: "Mango Tree Coffee",
	}.Summary(nil, map[string][]Signal{"b1": {{Code: "b_corp"}}})
	dist := 1234.5

	b, err := json.Marshal(itemPlace{PlaceSummary: sum, ListingURL: strPtr("https://mango.example/beans"), DistanceM: &dist})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"id": `"p1"`, "type": `"cafe"`, "city": `"Englewood"`, "state": `"CO"`,
		"operated_by": `{"id":"b1","name":"Mango Tree Coffee"}`,
		"listing_url": `"https://mango.example/beans"`, "distance_m": `1234.5`,
	} {
		if string(got[key]) != want {
			t.Errorf("%s = %s, want %s", key, got[key], want)
		}
	}
	if !strings.Contains(string(got["signals"]), `"b_corp"`) {
		t.Errorf("signals = %s, want the operator's", got["signals"])
	}

	b, _ = json.Marshal(itemPlace{PlaceSummary: entity.PlaceRow{ID: "p2", Name: "Corner Shop", Type: "shop"}.Summary(nil, nil)})
	if s := string(b); strings.Contains(s, "listing_url") || strings.Contains(s, "distance_m") ||
		!strings.Contains(s, `"operated_by":null`) || !strings.Contains(s, `"signals":[]`) {
		t.Errorf("no listing or distance: %s", s)
	}
}
