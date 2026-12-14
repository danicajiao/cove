package handler

// Database tests for an item's places (GET /items/{id}) and a business's items
// (GET /items?business_id=). They use the fixture in businesses_db_test.go, so
// they need the same Postgres and skip the same way.

import (
	"net/url"
	"testing"

	"github.com/danicajiao/cove/packages/entity"
)

type itemPlaceBody struct {
	entity.PlaceSummary
	ListingURL *string  `json:"listing_url"`
	DistanceM  *float64 `json:"distance_m"`
}

func placeIDs(places []itemPlaceBody) []string {
	ids := make([]string, len(places))
	for i, p := range places {
		ids[i] = p.ID
	}
	return ids
}

// The item at both places is also at Other's place, which has no location
// (like an online store). The operator's place is the nearest to the point.
func setupItemPlaces(t *testing.T) (*Deps, fixture) {
	t.Helper()
	db := testPool(t)
	f := setupFixture(t, db)
	exec(t, db, `UPDATE directory.places SET location = ST_Point(-104.98, 39.70)::geography, city = 'Englewood', state = 'CO'
	    WHERE id = $1`, f.makerPlace)
	exec(t, db, `UPDATE directory.places SET location = ST_Point(-104.98, 39.60)::geography WHERE id = $1`, f.operatorPlace)
	exec(t, db, `UPDATE catalog.availability SET listing_url = 'https://maker.example/item'
	    WHERE item_id = $1 AND place_id = $2`, f.itemAtBothPlaces, f.makerPlace)
	exec(t, db, `INSERT INTO catalog.availability (item_id, place_id) VALUES ($1, $2)`, f.itemAtBothPlaces, f.otherPlace)
	return &Deps{DB: db}, f
}

func TestItemPlaces_SummariesByName(t *testing.T) {
	d, f := setupItemPlaces(t)

	var body struct {
		Places []itemPlaceBody `json:"places"`
	}
	getJSON(t, d, "/items/"+f.itemAtBothPlaces, &body)

	// Without a location: by name, and no distances.
	want := []string{f.makerPlace, f.operatorPlace, f.otherPlace}
	if got := placeIDs(body.Places); !equal(got, want) {
		t.Fatalf("places = %v, want %v (by name)", got, want)
	}
	for _, p := range body.Places {
		if p.DistanceM != nil {
			t.Errorf("%s: distance_m = %v without a location", p.Name, *p.DistanceM)
		}
	}

	// Each place is a PlaceSummary: its operator (none for Other) and the
	// operator's signals, its city, and the listing when there is one.
	maker, operator, other := body.Places[0], body.Places[1], body.Places[2]
	if maker.OperatedBy == nil || maker.OperatedBy.ID != f.maker || len(maker.Signals) != 1 || maker.Signals[0].Name != "Maker signal" ||
		maker.City == nil || *maker.City != "Englewood" || maker.State == nil || *maker.State != "CO" || maker.Type != "cafe" {
		t.Errorf("maker's place = %+v", maker)
	}
	if maker.ListingURL == nil || *maker.ListingURL != "https://maker.example/item" {
		t.Errorf("maker's place listing_url = %v", maker.ListingURL)
	}
	if operator.OperatedBy == nil || operator.OperatedBy.ID != f.operator || len(operator.Signals) != 1 ||
		operator.Signals[0].Name != "Operator signal" || operator.ListingURL != nil {
		t.Errorf("operator's place = %+v", operator)
	}
	if other.OperatedBy != nil || len(other.Signals) != 0 {
		t.Errorf("Other's place = %+v, want no operator and no signals", other)
	}
}

func TestItemPlaces_NearestFirst(t *testing.T) {
	d, f := setupItemPlaces(t)

	var body struct {
		Places []itemPlaceBody `json:"places"`
	}
	getJSON(t, d, "/items/"+f.itemAtBothPlaces+"?lat=39.59&lon=-104.98", &body)

	// The operator's place is about 1 km away, the maker's about 12 km, and
	// Other's place has no location, so it comes last with no distance.
	want := []string{f.operatorPlace, f.makerPlace, f.otherPlace}
	if got := placeIDs(body.Places); !equal(got, want) {
		t.Fatalf("places = %v, want %v (nearest first)", got, want)
	}
	near, far, none := body.Places[0].DistanceM, body.Places[1].DistanceM, body.Places[2].DistanceM
	if near == nil || far == nil || *near < 1000 || *near > 1300 || *far < *near {
		t.Errorf("distances = %v, %v; want about 1.1 km then farther", near, far)
	}
	if none != nil {
		t.Errorf("place without a location: distance_m = %v, want none", *none)
	}
}

func TestItemPlaces_InactiveListingAndPlaceLeftOut(t *testing.T) {
	d, f := setupItemPlaces(t)
	exec(t, d.DB, `UPDATE catalog.availability SET is_active = false WHERE item_id = $1 AND place_id = $2`,
		f.itemAtBothPlaces, f.makerPlace)
	exec(t, d.DB, `UPDATE directory.places SET is_active = false WHERE id = $1`, f.otherPlace)

	var body struct {
		Places []itemPlaceBody `json:"places"`
	}
	getJSON(t, d, "/items/"+f.itemAtBothPlaces+"?lat=39.59&lon=-104.98", &body)
	if got := placeIDs(body.Places); !equal(got, []string{f.operatorPlace}) {
		t.Errorf("places = %v, want only the operator's", got)
	}
}

func businessItemIDs(t *testing.T, d *Deps, businessID, query string) []string {
	t.Helper()
	var body struct {
		Items []itemBody `json:"items"`
	}
	getJSON(t, d, "/items?business_id="+url.QueryEscape(businessID)+query, &body)
	ids := make([]string, len(body.Items))
	for i, it := range body.Items {
		ids[i] = it.ID
		if it.Business == nil || it.Business.ID != businessID {
			t.Errorf("item %s: business = %+v, want %s", it.ID, it.Business, businessID)
		}
	}
	return ids
}

func TestBusinessItems_NewestFirstWithLimit(t *testing.T) {
	db := testPool(t)
	f := setupFixture(t, db)
	d := &Deps{DB: db}
	// The maker makes three items; give them distinct ages.
	exec(t, db, `UPDATE catalog.items SET created_at = now() - interval '3 days' WHERE id = $1`, f.itemAtMakerPlace)
	exec(t, db, `UPDATE catalog.items SET created_at = now() - interval '1 day' WHERE id = $1`, f.itemAtBothPlaces)
	exec(t, db, `UPDATE catalog.items SET created_at = now() - interval '2 days', price_cents = 2300, sale_price_cents = 1800
	    WHERE id = $1`, f.itemMakerAtOperatorPlace)

	all := []string{f.itemAtBothPlaces, f.itemMakerAtOperatorPlace, f.itemAtMakerPlace}
	if got := businessItemIDs(t, d, f.maker, ""); !equal(got, all) {
		t.Errorf("items = %v, want %v (newest first)", got, all)
	}
	if got := businessItemIDs(t, d, f.maker, "&limit=2"); !equal(got, all[:2]) {
		t.Errorf("limit=2: items = %v, want %v", got, all[:2])
	}

	// Items are ItemSummaries.
	var body struct {
		Items []itemBody `json:"items"`
	}
	getJSON(t, d, "/items?business_id="+f.maker, &body)
	if it := body.Items[1]; it.CategoryID != f.category || it.PriceCents == nil || *it.PriceCents != 2300 ||
		it.SalePriceCents == nil || *it.SalePriceCents != 1800 {
		t.Errorf("item = %+v, want its category and prices", it)
	}

	// An inactive item drops out; a business that makes nothing has none.
	exec(t, db, `UPDATE catalog.items SET is_active = false WHERE id = $1`, f.itemAtBothPlaces)
	if got := businessItemIDs(t, d, f.maker, ""); !equal(got, all[1:]) {
		t.Errorf("with an inactive item: items = %v, want %v", got, all[1:])
	}
	if got := businessItemIDs(t, d, f.operator, ""); len(got) != 0 {
		t.Errorf("operator's items = %v, want none: it makes nothing", got)
	}
	if got := businessItemIDs(t, d, newUUID(t), ""); len(got) != 0 {
		t.Errorf("unknown business: items = %v, want none", got)
	}

	// An inactive maker has no page, so no items either.
	exec(t, db, `UPDATE directory.businesses SET is_active = false WHERE id = $1`, f.maker)
	if got := businessItemIDs(t, d, f.maker, ""); len(got) != 0 {
		t.Errorf("inactive maker: items = %v, want none", got)
	}
}
