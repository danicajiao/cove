package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/danicajiao/cove/packages/imgproxy"
)

const (
	testKey  = "943b421c9eb07c830af81030552c86009268de4e532ba2ee2eab8247c6da0881"
	testSalt = "520f986b998545b4785e0defbc4f3c1203f22de2374a3d53cb7a7fe9fea309c5"
)

// fakeStore is an in-memory Store keyed by ID.
type fakeStore struct {
	businesses map[string]BusinessRow
	signals    map[string][]Signal // by business ID
	places     map[string]PlaceRow
	opPlaces   map[string][]BusinessPlace // by operator ID
	items      map[string][]PlaceItemRow  // by place ID
	err        error                      // returned by every call when set
}

func (f *fakeStore) Business(_ context.Context, id string) (BusinessRow, error) {
	if f.err != nil {
		return BusinessRow{}, f.err
	}
	b, ok := f.businesses[id]
	if !ok {
		return BusinessRow{}, ErrNotFound
	}
	return b, nil
}

func (f *fakeStore) BusinessSignals(_ context.Context, id string) ([]Signal, error) {
	return f.signals[id], f.err
}

func (f *fakeStore) BusinessPlaces(_ context.Context, id string) ([]BusinessPlace, error) {
	return f.opPlaces[id], f.err
}

func (f *fakeStore) Place(_ context.Context, id string) (PlaceRow, error) {
	if f.err != nil {
		return PlaceRow{}, f.err
	}
	p, ok := f.places[id]
	if !ok {
		return PlaceRow{}, ErrNotFound
	}
	return p, nil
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
)

func newTestStore() *fakeStore {
	verified := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	return &fakeStore{
		businesses: map[string]BusinessRow{
			mangoID: {
				ID: mangoID, Name: "Mango Tree Coffee", Slug: strPtr("mango-tree-coffee"),
				Tier: "verified_business", TrustScore: 3, City: strPtr("Englewood"), State: strPtr("CO"),
			},
			otherID: {ID: otherID, Name: "Other", Slug: strPtr(OtherBusinessSlug), Tier: "individual_lister"},
		},
		signals: map[string][]Signal{
			mangoID: {{Code: "b_corp", Name: "B Corp Certified", Weight: 3, Status: "verified", VerifiedAt: &verified}},
		},
		places: map[string]PlaceRow{
			cafeID: {
				ID: cafeID, Name: "Mango Tree Englewood", Type: "cafe",
				OperatorID: mangoID, OperatorName: "Mango Tree Coffee", OperatorTrustScore: 3,
			},
		},
		opPlaces: map[string][]BusinessPlace{
			mangoID: {
				{ID: cafeID, Name: "Mango Tree Englewood", Type: "cafe", Slug: "mango-tree-englewood"},
				{ID: marketID, Name: "Mango Tree Littleton", Type: "cafe"},
			},
		},
		items: map[string][]PlaceItemRow{
			cafeID: {
				{ID: "c0000000-0000-0000-0000-000000000001", Name: "Mafafas beans", MediaKey: strPtr("images/items/mafafas.jpg"),
					ImageWidth: 800, ImageHeight: 800},
				{ID: "c0000000-0000-0000-0000-000000000002", Name: "Cold Brew"},
			},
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
	if got.ID != mangoID || got.Name != "Mango Tree Coffee" || got.Tier != "verified_business" || got.TrustScore != 3 {
		t.Errorf("business = %+v", got)
	}
	if len(got.Signals) != 1 || got.Signals[0].Code != "b_corp" {
		t.Errorf("signals = %+v, want b_corp", got.Signals)
	}
	if len(got.Places) != 2 || got.Places[0].ID != cafeID || got.Places[1].ID != marketID {
		t.Errorf("places = %+v, want both Mango Tree cafés", got.Places)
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
	if got["trust_score"] != float64(3) {
		t.Errorf("trust_score = %v, want the operator's (3)", got["trust_score"])
	}

	var detail placeDetailFull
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
}

func TestPlaceHandler_MissingIsNotFound(t *testing.T) {
	rec := serve(t, newTestStore(), "/places/"+missingID)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}
