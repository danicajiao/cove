package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/danicajiao/cove/packages/entity"
	"github.com/danicajiao/cove/packages/imgproxy"
)

const (
	testKey  = "943b421c9eb07c830af81030552c86009268de4e532ba2ee2eab8247c6da0881"
	testSalt = "520f986b998545b4785e0defbc4f3c1203f22de2374a3d53cb7a7fe9fea309c5"
)

// fakeStore is an in-memory Store keyed by ID.
type fakeStore struct {
	businesses map[string]BusinessDetailRow
	signals    map[string][]Signal // by business ID
	places     map[string]PlaceDetailRow
	opPlaces   map[string][]entity.PlaceRow // by operator ID
	// opDistances gives BusinessPlaces rows a distance, by place ID.
	opDistances map[string]*float64
	items       map[string][]PlaceItemRow // by place ID
	vendors     map[string][]VendorRow    // by place ID
	sellsAt     map[string][]SellsAtRow   // by business ID
	cities      []CityRow                 // NearestCity returns the first
	nearby      []NearbyPlaceRow          // NearbyPlaces returns these
	featured    []FeaturedBusinessRow     // FeaturedBusinesses returns these
	locations   map[string][]LocationRow  // by operator ID, in the store's order
	err         error                     // returned by every call when set

	// The arguments of the last OtherLocations call; locCalls counts calls.
	locPlace, locOperator string
	locLat, locLon        *float64
	// bizLat and bizLon record the last BusinessPlaces or BusinessSellsAt call.
	bizLat, bizLon *float64
	locCalls       int

	// cityLat and cityLon record the last NearestCity call.
	cityLat, cityLon float64

	// The arguments of the last NearbyPlaces / FeaturedBusinesses call.
	listLat, listLon *float64
	listLimit        int

	// signalIDs records the IDs of the last SignalsByBusiness call.
	signalIDs []string

	// Confirmations (verification_test.go): callers by auth UID, the items
	// that exist, and the verification rows each page reads.
	callers          map[string]CallerRow
	itemIDs          map[string]bool
	verifications    map[string]VerificationRow // place and item rows, by ID
	bizVerifications map[string]VerificationRow // by business ID
	// confirmed records each Confirm call that stored a row.
	confirmed []confirmCall
	// verifySince records the since of the last verification read.
	verifySince time.Time
}

func (f *fakeStore) PlaceVendors(_ context.Context, id string) ([]VendorRow, error) {
	return f.vendors[id], f.err
}

func (f *fakeStore) SignalsByBusiness(_ context.Context, ids []string) (map[string][]Signal, error) {
	f.signalIDs = ids
	out := map[string][]Signal{}
	for _, id := range ids {
		if s, ok := f.signals[id]; ok {
			out[id] = s
		}
	}
	return out, f.err
}

func (f *fakeStore) NearestCity(_ context.Context, lat, lon float64) (CityRow, error) {
	f.cityLat, f.cityLon = lat, lon
	if f.err != nil {
		return CityRow{}, f.err
	}
	if len(f.cities) == 0 {
		return CityRow{}, ErrNotFound
	}
	return f.cities[0], nil
}

func (f *fakeStore) NearbyPlaces(_ context.Context, lat, lon float64, limit int) ([]NearbyPlaceRow, error) {
	f.listLat, f.listLon, f.listLimit = &lat, &lon, limit
	return f.nearby, f.err
}

func (f *fakeStore) FeaturedBusinesses(_ context.Context, lat, lon *float64, limit int) ([]FeaturedBusinessRow, error) {
	f.listLat, f.listLon, f.listLimit = lat, lon, limit
	return f.featured, f.err
}

func (f *fakeStore) BusinessSellsAt(_ context.Context, id string, lat, lon *float64) ([]SellsAtRow, error) {
	f.bizLat, f.bizLon = lat, lon
	return f.sellsAt[id], f.err
}

func (f *fakeStore) Business(_ context.Context, id string) (BusinessDetailRow, error) {
	if f.err != nil {
		return BusinessDetailRow{}, f.err
	}
	b, ok := f.businesses[id]
	if !ok {
		return BusinessDetailRow{}, ErrNotFound
	}
	return b, nil
}

func (f *fakeStore) BusinessPlaces(_ context.Context, id string, lat, lon *float64) ([]LocationRow, error) {
	f.bizLat, f.bizLon = lat, lon
	var out []LocationRow
	for _, p := range f.opPlaces[id] {
		out = append(out, LocationRow{PlaceRow: p, DistanceM: f.opDistances[p.ID]})
	}
	return out, f.err
}

func (f *fakeStore) Place(_ context.Context, id string, _, _ *float64) (PlaceDetailRow, error) {
	if f.err != nil {
		return PlaceDetailRow{}, f.err
	}
	p, ok := f.places[id]
	if !ok {
		return PlaceDetailRow{}, ErrNotFound
	}
	return p, nil
}

// OtherLocations returns the operator's places but the given one, keeping
// their order, as the store's contract says.
func (f *fakeStore) OtherLocations(_ context.Context, placeID, operatorID string, lat, lon *float64) ([]LocationRow, error) {
	f.locCalls++
	f.locPlace, f.locOperator, f.locLat, f.locLon = placeID, operatorID, lat, lon
	var out []LocationRow
	for _, l := range f.locations[operatorID] {
		if l.ID != placeID {
			out = append(out, l)
		}
	}
	return out, f.err
}

func (f *fakeStore) PlaceItems(_ context.Context, id string) ([]PlaceItemRow, error) {
	return f.items[id], f.err
}

func strPtr(s string) *string { return &s }

const (
	mangoID   = "b0000000-0000-0000-0000-000000000001"
	otherID   = "f1000001-c0ff-0000-0000-000000000000"
	cafeID    = "a0000000-0000-0000-0000-000000000001"
	marketID  = "a0000000-0000-0000-0000-000000000002"
	missingID = "00000000-0000-0000-0000-000000000000"
	emptyID   = "b0000000-0000-0000-0000-000000000002"
	hiddenOp  = "a0000000-0000-0000-0000-000000000003"
	otherOp   = "a0000000-0000-0000-0000-000000000004"
	pearlID   = "a0000000-0000-0000-0000-000000000005" // a market

	jarmanOp  = "b0000000-0000-0000-0000-000000000010" // operates the market
	zealID    = "b0000000-0000-0000-0000-000000000011" // vendor with no items yet
	bonfireID = "b0000000-0000-0000-0000-000000000012" // items there, no vendor row
	alpineID  = "b0000000-0000-0000-0000-000000000013" // items there, no vendor row
	closedID  = "b0000000-0000-0000-0000-000000000014" // inactive vendor
)

func newTestStore() *fakeStore {
	verified := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	return &fakeStore{
		businesses: map[string]BusinessDetailRow{
			mangoID: {BusinessRow: entity.BusinessRow{
				ID: mangoID, Name: "Mango Tree Coffee", Type: "organization", Kind: strPtr("Roaster"),
				Tier: "verified_business", City: strPtr("Englewood"), State: strPtr("CO"),
				Description: strPtr("Single-origin coffee"), Active: true,
				LogoKey: strPtr("images/businesses/mango-logo.png"), LogoWidth: 512, LogoHeight: 512,
				CoverKey: strPtr("images/businesses/mango-cover.jpg"), CoverWidth: 1600, CoverHeight: 900,
			}, WebsiteURL: strPtr("https://mangotree.example"), FollowerCount: 1342},
			emptyID: {BusinessRow: entity.BusinessRow{ID: emptyID, Name: "Jarman and Co", Type: "organization", Tier: "individual_lister", Active: true}},
			otherID: {BusinessRow: entity.BusinessRow{ID: otherID, Name: "Other", Type: "organization", Tier: "individual_lister", Active: true}},
		},
		signals: map[string][]Signal{
			otherID: {{Code: "should_not_show", Name: "Hidden", Weight: 1, Status: "verified"}},
			mangoID: {{Code: "b_corp", Name: "B Corp Certified", Weight: 3, Status: "verified", VerifiedAt: &verified}},
		},
		places: map[string]PlaceDetailRow{
			cafeID: {PlaceRow: entity.PlaceRow{
				ID: cafeID, Name: "Mango Tree Englewood", Type: "cafe", City: strPtr("Englewood"), State: strPtr("CO"),
				OperatorID: mangoID, OperatorName: "Mango Tree Coffee",
				ImageKey: strPtr("images/places/mango-englewood.jpg"), ImageWidth: 1200, ImageHeight: 800,
			}, Address: strPtr("3955 S Broadway"), WebsiteURL: strPtr("https://mangotree.example"), FollowerCount: 95},
			pearlID: {PlaceRow: entity.PlaceRow{
				ID: pearlID, Name: "South Pearl Street Market", Type: "market",
				OperatorID: jarmanOp, OperatorName: "Jarman and Co",
			}},
			// The store hides an inactive operator by returning no operator.
			hiddenOp: {PlaceRow: entity.PlaceRow{ID: hiddenOp, Name: "Closed Co Shop", Type: "shop"}},
			// Defense in depth: even if the store returned Other, the handler hides it.
			otherOp: {PlaceRow: entity.PlaceRow{
				ID: otherOp, Name: "Unknown Stall", Type: "shop",
				OperatorID: otherID, OperatorName: "Other",
			}},
		},
		opPlaces: map[string][]entity.PlaceRow{
			// Must never be read for Other: the handler 404s first.
			otherID: {{ID: otherOp, Name: "Should not show", Type: "shop"}},
			mangoID: {
				{ID: cafeID, Name: "Mango Tree Englewood", Type: "cafe", City: strPtr("Englewood"), OperatorID: mangoID, OperatorName: "Mango Tree Coffee"},
				{ID: marketID, Name: "Mango Tree Littleton", Type: "cafe", OperatorID: mangoID, OperatorName: "Mango Tree Coffee"},
			},
		},
		items: map[string][]PlaceItemRow{
			cafeID: {
				{ItemRow: entity.ItemRow{
					ID: "c0000000-0000-0000-0000-000000000001", Name: "Mafafas beans", CategoryID: "a0000000-0000-0000-0000-0000000000c1",
					PriceCents: intPtr(2000), SalePriceCents: intPtr(1800),
					BusinessID: mangoID, BusinessName: "Mango Tree Coffee", BusinessActive: true,
					ImageKey: strPtr("images/items/mafafas.jpg"), ImageWidth: 800, ImageHeight: 800,
				}, ListingURL: strPtr("https://mangotree.example/mafafas")},
				{ItemRow: entity.ItemRow{
					ID: "c0000000-0000-0000-0000-000000000002", Name: "Cold Brew", CategoryID: "a0000000-0000-0000-0000-0000000000c2",
					PriceCents: intPtr(500), BusinessID: otherID, BusinessName: "Other", BusinessActive: true,
				}},
			},
		},
		// Out of order on purpose: the handler orders vendors and drops the
		// operator, Other and inactive businesses.
		vendors: map[string][]VendorRow{
			pearlID: {
				{BusinessRow: entity.BusinessRow{ID: bonfireID, Name: "Bonfire Burritos", Type: "organization", Tier: "verified_business", Active: true}},
				{BusinessRow: entity.BusinessRow{ID: jarmanOp, Name: "Jarman and Co", Type: "organization", Tier: "verified_business", Active: true}, IsOperator: true},
				{BusinessRow: entity.BusinessRow{ID: zealID, Name: "Zeal Farm", Type: "individual", Tier: "individual_lister", Active: true}, HasRow: true},
				{BusinessRow: entity.BusinessRow{ID: otherID, Name: "Other", Type: "organization", Tier: "individual_lister", Active: true}},
				{BusinessRow: entity.BusinessRow{ID: closedID, Name: "Closed Co", Type: "organization", Tier: "individual_lister"}, HasRow: true},
				{
					BusinessRow: entity.BusinessRow{
						ID: mangoID, Name: "Mango Tree Coffee", Type: "organization", Kind: strPtr("Roaster"), Tier: "verified_business",
						City: strPtr("Englewood"), State: strPtr("CO"), Active: true,
						LogoKey: strPtr("images/businesses/mango-logo.png"), LogoWidth: 512, LogoHeight: 512,
					},
					HasRow: true, Schedule: strPtr("Sundays, May–Nov"), Note: strPtr("Booth 12"),
				},
				{BusinessRow: entity.BusinessRow{ID: alpineID, Name: "alpine Honey", Type: "individual", Tier: "individual_lister", Active: true}},
			},
		},
		sellsAt: map[string][]SellsAtRow{
			mangoID: {{PlaceRow: entity.PlaceRow{
				ID: pearlID, Name: "South Pearl Street Market", Type: "market", Kind: strPtr("Farmers market"),
				OperatorID: jarmanOp, OperatorName: "Jarman and Co",
			}, Schedule: strPtr("Sundays, May–Nov"), Note: strPtr("Booth 12")}},
		},
	}
}

// serve routes a GET through a chi router like main does, so {id} resolves.
func serve(t *testing.T, store Store, path string) *httptest.ResponseRecorder {
	t.Helper()
	signer, err := imgproxy.NewSigner(testKey, testSalt, "https://img.example.com", "cove-media", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	d := &Deps{Store: store, Signer: signer}
	r := chi.NewRouter()
	r.Get("/businesses/{id}", d.BusinessHandler)
	r.Get("/producers/{id}", d.BusinessHandler)
	r.Get("/places/{id}", d.PlaceHandler)
	r.Get("/cities/nearest", d.NearestCityHandler)
	r.Get("/places", d.NearbyPlacesHandler)
	r.Get("/businesses", d.FeaturedBusinessesHandler)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestBusinessHandler_ReturnsBusinessSignalsAndPlaces(t *testing.T) {
	rec := serve(t, newTestStore(), "/businesses/"+mangoID)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}

	var got businessDetail
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	// The business is a BusinessSummary plus its website.
	if got.ID != mangoID || got.Name != "Mango Tree Coffee" || got.Type != "organization" || got.Tier != "verified_business" ||
		got.Kind == nil || *got.Kind != "Roaster" || got.Description == nil || *got.City != "Englewood" || *got.State != "CO" ||
		got.WebsiteURL == nil || *got.WebsiteURL != "https://mangotree.example" {
		t.Errorf("business = %+v", got)
	}
	if got.Logo == nil || got.Logo.Thumb == "" || got.Logo.Width != 512 || got.Cover == nil || got.Cover.Width != 1600 {
		t.Errorf("logo = %+v, cover = %+v, want signed variants", got.Logo, got.Cover)
	}
	if len(got.Signals) != 1 || got.Signals[0].Code != "b_corp" {
		t.Errorf("signals = %+v, want b_corp", got.Signals)
	}
	if len(got.Places) != 2 || got.Places[0].ID != cafeID || got.Places[1].ID != marketID {
		t.Errorf("places = %+v, want both Mango Tree cafés", got.Places)
	}
	// The places it operates are PlaceSummaries: the business is their
	// operator, with its signals.
	if p := got.Places[0]; p.OperatedBy == nil || p.OperatedBy.ID != mangoID || len(p.Signals) != 1 || p.Signals[0].Code != "b_corp" || *p.City != "Englewood" {
		t.Errorf("places[0] = %+v, want Mango Tree as operator with b_corp", p)
	}
	// sells_at is a PlaceSummary plus the "sells at" row's schedule and note.
	if len(got.SellsAt) != 1 {
		t.Fatalf("sells_at = %+v, want South Pearl", got.SellsAt)
	}
	sa := got.SellsAt[0]
	if sa.ID != pearlID || *sa.Kind != "Farmers market" || sa.OperatedBy == nil || sa.OperatedBy.ID != jarmanOp ||
		*sa.Schedule != "Sundays, May–Nov" || *sa.Note != "Booth 12" {
		t.Errorf("sells_at[0] = %+v", sa)
	}
}

func TestBusinessHandler_ProducersAliasMatchesBusinesses(t *testing.T) {
	store := newTestStore()
	biz := serve(t, store, "/businesses/"+mangoID)
	alias := serve(t, store, "/producers/"+mangoID)
	if alias.Code != http.StatusOK || alias.Body.String() != biz.Body.String() {
		t.Errorf("alias = %d %s, want %d %s", alias.Code, alias.Body, biz.Code, biz.Body)
	}
}

func TestBusinessHandler_OtherIsNotFound(t *testing.T) {
	for _, path := range []string{"/businesses/" + otherID, "/producers/" + otherID} {
		rec := serve(t, newTestStore(), path)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: status = %d, want 404: %s", path, rec.Code, rec.Body)
		}
	}
}

func TestBusinessHandler_MissingIsNotFound(t *testing.T) {
	rec := serve(t, newTestStore(), "/businesses/"+missingID)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestBusinessHandler_StoreErrorIs500(t *testing.T) {
	store := newTestStore()
	store.err = errors.New("boom")
	rec := serve(t, store, "/businesses/"+mangoID)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestPlaceHandler_ReturnsOperatorAndItsSignals(t *testing.T) {
	rec := serve(t, newTestStore(), "/places/"+cafeID)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}

	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	op, ok := got["operated_by"].(map[string]any)
	if !ok || op["id"] != mangoID || op["name"] != "Mango Tree Coffee" {
		t.Errorf("operated_by = %v, want Mango Tree Coffee", got["operated_by"])
	}
	for _, gone := range []string{"producer_id", "producer_name"} {
		if _, ok := got[gone]; ok {
			t.Errorf("response still has %s", gone)
		}
	}
	for _, gone := range []string{"trust_score", "slug"} {
		if _, ok := got[gone]; ok {
			t.Errorf("response still has %s", gone)
		}
	}
	if got["address"] != "3955 S Broadway" || got["city"] != "Englewood" || got["website_url"] != "https://mangotree.example" {
		t.Errorf("address, city, website_url = %v, %v, %v", got["address"], got["city"], got["website_url"])
	}
	if img, ok := got["image"].(map[string]any); !ok || img["md"] == "" {
		t.Errorf("image = %v, want the place's signed photo", got["image"])
	}

	var detail placeDetail
	if err := json.Unmarshal(rec.Body.Bytes(), &detail); err != nil {
		t.Fatal(err)
	}
	if len(detail.Signals) != 1 || detail.Signals[0].Code != "b_corp" {
		t.Errorf("signals = %+v, want the operator's b_corp", detail.Signals)
	}
	if len(detail.Items) != 2 {
		t.Fatalf("items = %+v, want 2", detail.Items)
	}
	if detail.Items[0].Image == nil || detail.Items[0].Image.Md == "" {
		t.Errorf("first item image = %+v, want signed variants", detail.Items[0].Image)
	}
	if detail.Items[1].Image != nil {
		t.Errorf("second item image = %+v, want none", detail.Items[1].Image)
	}

	// Place items are the shared ItemSummary: the maker, the category and the
	// sale price, with no maker for Other.
	onSale, other := detail.Items[0], detail.Items[1]
	if onSale.Business == nil || onSale.Business.ID != mangoID || onSale.Business.Name != "Mango Tree Coffee" {
		t.Errorf("first item business = %+v, want Mango Tree Coffee", onSale.Business)
	}
	if onSale.CategoryID != "a0000000-0000-0000-0000-0000000000c1" {
		t.Errorf("first item category_id = %q", onSale.CategoryID)
	}
	if onSale.PriceCents == nil || *onSale.PriceCents != 2000 || onSale.SalePriceCents == nil || *onSale.SalePriceCents != 1800 {
		t.Errorf("first item prices = %v / %v, want 2000 / 1800", onSale.PriceCents, onSale.SalePriceCents)
	}
	if onSale.ListingURL == nil || *onSale.ListingURL != "https://mangotree.example/mafafas" {
		t.Errorf("first item listing_url = %v", onSale.ListingURL)
	}
	if other.Business != nil || other.SalePriceCents != nil {
		t.Errorf("Other item = %+v, want no business and no sale price", other)
	}
	var raw struct {
		Items []map[string]json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	if _, ok := raw.Items[1]["business"]; ok {
		t.Errorf("Other item has a business key: %s", raw.Items[1]["business"])
	}
}

func TestPlaceHandler_MissingIsNotFound(t *testing.T) {
	rec := serve(t, newTestStore(), "/places/"+missingID)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestBusinessHandler_EmptyListsAreArrays(t *testing.T) {
	rec := serve(t, newTestStore(), "/businesses/"+emptyID)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"signals", "places", "sells_at"} {
		if string(got[key]) != "[]" {
			t.Errorf("%s = %s, want []", key, got[key])
		}
	}
}

func TestBusinessHandler_OtherIsNotFoundInAnyCase(t *testing.T) {
	rec := serve(t, newTestStore(), "/businesses/"+strings.ToUpper(otherID))
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404: %s", rec.Code, rec.Body)
	}
}

func TestHandlers_MalformedIDIsNotFound(t *testing.T) {
	bad := []string{
		"not-a-uuid",
		"1234",
		"f1000001c0ff00000000000000000000",     // 32 hex digits, no hyphens
		"f1000001xc0ffx0000x0000x000000000000", // hyphens replaced
		"' OR 1=1 --",
	}
	routes := map[string]string{
		"/businesses/": "business not found",
		"/producers/":  "business not found",
		"/places/":     "place not found",
	}
	for prefix, msg := range routes {
		for _, id := range bad {
			store := newTestStore()
			store.err = errors.New("store must not be called")
			rec := serve(t, store, prefix+url.PathEscape(id))
			if rec.Code != http.StatusNotFound {
				t.Errorf("%s%q: status = %d, want 404: %s", prefix, id, rec.Code, rec.Body)
				continue
			}
			var body map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["error"] != msg {
				t.Errorf("%s%q: body = %s, want error %q", prefix, id, rec.Body, msg)
			}
		}
	}
}

func TestPlaceHandler_HiddenOperator(t *testing.T) {
	for name, id := range map[string]string{"inactive operator": hiddenOp, "operated by Other": otherOp} {
		store := newTestStore()
		// Other runs many places; none of them are this place's other locations.
		store.locations = map[string][]LocationRow{otherID: {{PlaceRow: entity.PlaceRow{ID: cafeID, Name: "Should not show", Type: "cafe"}}}}
		rec := serve(t, store, "/places/"+id)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status = %d, want 200: %s", name, rec.Code, rec.Body)
		}
		var got map[string]json.RawMessage
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		want := map[string]string{"operated_by": "null", "signals": "[]", "items": "[]", "vendors": "[]", "other_locations": "[]"}
		for key, v := range want {
			if string(got[key]) != v {
				t.Errorf("%s: %s = %s, want %s", name, key, got[key], v)
			}
		}
		if store.locCalls != 0 {
			t.Errorf("%s: OtherLocations called for an operator without a page", name)
		}
	}
}

func TestPlaceHandler_VendorsOrderAndExclusions(t *testing.T) {
	store := newTestStore()
	rec := serve(t, store, "/places/"+pearlID)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}
	var got placeDetail
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}

	// Row vendors first by name, then item-derived vendors by name
	// (case-insensitive). The operator, Other and the inactive vendor are gone.
	want := []string{mangoID, zealID, alpineID, bonfireID}
	var ids []string
	for _, v := range got.Vendors {
		ids = append(ids, v.ID)
	}
	if strings.Join(ids, ",") != strings.Join(want, ",") {
		t.Fatalf("vendor IDs = %v, want %v", ids, want)
	}

	// Signals are fetched only for the vendors shown.
	if strings.Join(store.signalIDs, ",") != strings.Join(want, ",") {
		t.Errorf("signals fetched for %v, want %v", store.signalIDs, want)
	}

	mango := got.Vendors[0]
	if mango.Name != "Mango Tree Coffee" || mango.Type != "organization" || mango.Kind == nil || *mango.Kind != "Roaster" || mango.Tier != "verified_business" ||
		mango.City == nil || *mango.City != "Englewood" || mango.State == nil || *mango.State != "CO" {
		t.Errorf("mango = %+v", mango)
	}
	if mango.Schedule == nil || *mango.Schedule != "Sundays, May–Nov" || mango.Note == nil || *mango.Note != "Booth 12" {
		t.Errorf("mango schedule/note = %v/%v", mango.Schedule, mango.Note)
	}
	if mango.Logo == nil || mango.Logo.Thumb == "" || mango.Logo.Width != 512 {
		t.Errorf("mango logo = %+v, want signed variants", mango.Logo)
	}
	if len(mango.Signals) != 1 || mango.Signals[0].Code != "b_corp" {
		t.Errorf("mango signals = %+v, want b_corp", mango.Signals)
	}
	// The place's own signals are still only the operator's.
	if len(got.Signals) != 0 {
		t.Errorf("place signals = %+v, want the operator's (none)", got.Signals)
	}
}

func TestPlaceHandler_VendorWithNoItems(t *testing.T) {
	rec := serve(t, newTestStore(), "/places/"+pearlID)
	var got struct {
		Items   []json.RawMessage            `json:"items"`
		Vendors []map[string]json.RawMessage `json:"vendors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 0 {
		t.Fatalf("items = %d, want none listed at the market", len(got.Items))
	}
	for _, v := range got.Vendors {
		if string(v["id"]) != `"`+zealID+`"` {
			continue
		}
		if string(v["signals"]) != "[]" {
			t.Errorf("zeal signals = %s, want []", v["signals"])
		}
		for _, absent := range []string{"logo", "schedule", "note", "slug", "city", "state"} {
			if _, ok := v[absent]; ok {
				t.Errorf("zeal has %s, want it omitted", absent)
			}
		}
		return
	}
	t.Errorf("vendors = %v, want Zeal Farm, which has a vendor row and no items", got.Vendors)
}

func TestPlaceHandler_VendorsEmpty(t *testing.T) {
	store := newTestStore()
	rec := serve(t, store, "/places/"+cafeID)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if string(got["vendors"]) != "[]" {
		t.Errorf("vendors = %s, want []", got["vendors"])
	}
	// The only signals call is the operator's: none for vendors.
	if len(store.signalIDs) != 1 || store.signalIDs[0] != mangoID {
		t.Errorf("last signals call for %v, want only the operator", store.signalIDs)
	}
}

func TestPlaceHandler_OnlyExcludedVendorsIsEmpty(t *testing.T) {
	store := newTestStore()
	store.vendors[cafeID] = []VendorRow{
		// Not flagged by the store, but it's the visible operator.
		{BusinessRow: entity.BusinessRow{ID: mangoID, Name: "Mango Tree Coffee", Active: true}},
		{BusinessRow: entity.BusinessRow{ID: otherID, Name: "Other", Active: true}, HasRow: true},
		{BusinessRow: entity.BusinessRow{ID: closedID, Name: "Closed Co"}, HasRow: true},
	}
	rec := serve(t, store, "/places/"+cafeID)
	var got map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if string(got["vendors"]) != "[]" {
		t.Errorf("vendors = %s, want []", got["vendors"])
	}
}

func TestBusinessHandler_SellsAt(t *testing.T) {
	rec := serve(t, newTestStore(), "/businesses/"+mangoID)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}
	var got businessDetail
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.SellsAt) != 1 || got.SellsAt[0].ID != pearlID || got.SellsAt[0].Type != "market" ||
		got.SellsAt[0].Schedule == nil || *got.SellsAt[0].Schedule != "Sundays, May–Nov" {
		t.Errorf("sells_at = %+v, want South Pearl Street Market on Sundays", got.SellsAt)
	}
	// Operated places stay separate from places it sells at.
	if len(got.Places) != 2 {
		t.Errorf("places = %+v, want its two cafés", got.Places)
	}
}

func intPtr(v int) *int { return &v }
