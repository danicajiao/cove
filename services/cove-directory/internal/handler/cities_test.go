package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
)

func TestNearestCityHandler_ReturnsNearestCityWithoutImage(t *testing.T) {
	store := &fakeStore{cities: []CityRow{{ID: "c1", Name: "Denver", State: "CO", DistanceM: 1234.5}}}
	rec := serve(t, store, "/cities/nearest?lat=39.68&lon=-104.98")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}
	if store.cityLat != 39.68 || store.cityLon != -104.98 {
		t.Errorf("store got lat=%v lon=%v, want 39.68 -104.98", store.cityLat, store.cityLon)
	}

	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["name"] != "Denver" || got["state"] != "CO" || got["distance_m"] != 1234.5 {
		t.Errorf("city = %v", got)
	}
	// image is present and null, so the app knows to show the gradient.
	if img, ok := got["image"]; !ok || img != nil {
		t.Errorf("image = %v (present %v), want null", img, ok)
	}
}

func TestNearestCityHandler_SignsHeaderImage(t *testing.T) {
	key := "images/cities/denver.webp"
	store := &fakeStore{cities: []CityRow{{
		ID: "c1", Name: "Denver", State: "CO", ImageKey: &key, ImageWidth: 2400, ImageHeight: 1600,
	}}}
	rec := serve(t, store, "/cities/nearest?lat=39.7&lon=-105")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}

	var got nearestCity
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	img := got.Image
	if img == nil {
		t.Fatal("image is null, want signed variants")
	}
	if img.Width != 2400 || img.Height != 1600 {
		t.Errorf("size = %dx%d, want 2400x1600", img.Width, img.Height)
	}
	for name, u := range map[string]string{"thumb": img.Thumb, "sm": img.Sm, "md": img.Md, "lg": img.Lg} {
		if !strings.HasPrefix(u, "https://img.example.com/") {
			t.Errorf("%s = %q, want a signed URL", name, u)
		}
	}
	// The header crops lg itself, so lg keeps the photo's shape instead of
	// the catalog's square crop.
	if !strings.Contains(img.Lg, "/rs:fit:1600:1600/") {
		t.Errorf("lg = %q, want rs:fit:1600:1600", img.Lg)
	}
}

func TestNearestCityHandler_RejectsBadCoordinates(t *testing.T) {
	for _, q := range []string{
		"", "?lat=39.7", "?lon=-105", "?lat=abc&lon=-105", "?lat=91&lon=0", "?lat=0&lon=-181", "?lat=NaN&lon=0",
	} {
		rec := serve(t, &fakeStore{}, "/cities/nearest"+q)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%q: status = %d, want 400", q, rec.Code)
		}
	}
}

func TestNearestCityHandler_UncoveredIs404(t *testing.T) {
	rec := serve(t, &fakeStore{}, "/cities/nearest?lat=39.7&lon=-105")
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestNearestCityHandler_StoreErrorIs500(t *testing.T) {
	rec := serve(t, &fakeStore{err: errors.New("boom")}, "/cities/nearest?lat=39.7&lon=-105")
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}
