package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

// TestRegisterProtectedRoutes_RoutesToUpstream sends requests through the
// gateway router and checks which upstream service each path reaches and the
// path that service receives.
func TestRegisterProtectedRoutes_RoutesToUpstream(t *testing.T) {
	hits := map[string]string{}
	newUpstream := func(name string) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits[name] = r.URL.Path
			w.WriteHeader(http.StatusOK)
		}))
	}
	media := newUpstream("cove-media")
	defer media.Close()
	catalog := newUpstream("cove-catalog")
	defer catalog.Close()
	directory := newUpstream("cove-directory")
	defer directory.Close()
	user := newUpstream("cove-user")
	defer user.Close()

	r := chi.NewRouter()
	registerProtectedRoutes(r, stubVerifier{provider: "password"}, upstreams{
		media:     media.URL,
		catalog:   catalog.URL,
		directory: directory.URL,
		user:      user.URL,
	})

	tests := []struct {
		path     string
		upstream string
	}{
		{"/businesses/biz-1", "cove-directory"},
		{"/producers/biz-1", "cove-directory"}, // deprecated alias
		{"/places/place-1", "cove-directory"},
		{"/places", "cove-directory"},
		{"/businesses", "cove-directory"},
		{"/cities/nearest", "cove-directory"},
		{"/items/item-1", "cove-catalog"},
		{"/items", "cove-catalog"},
		{"/discovery", "cove-catalog"},
		{"/users/me/follows", "cove-user"},
		{"/images", "cove-media"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			clear(hits)
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			req.Header.Set("Authorization", "Bearer token")
			rr := httptest.NewRecorder()
			r.ServeHTTP(rr, req)

			if rr.Code != http.StatusOK {
				t.Fatalf("status: got %d, want 200", rr.Code)
			}
			if len(hits) != 1 {
				t.Fatalf("upstreams hit: got %v, want only %s", hits, tt.upstream)
			}
			if got, ok := hits[tt.upstream]; !ok || got != tt.path {
				t.Errorf("upstream %s: got hits %v, want path %s", tt.upstream, hits, tt.path)
			}
		})
	}
}

// TestRegisterProtectedRoutes_RequiresToken checks the business routes are
// behind the auth middleware.
func TestRegisterProtectedRoutes_RequiresToken(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("upstream reached without a token")
	}))
	defer upstream.Close()

	r := chi.NewRouter()
	registerProtectedRoutes(r, stubVerifier{provider: "password"}, upstreams{
		media: upstream.URL, catalog: upstream.URL, directory: upstream.URL, user: upstream.URL,
	})

	for _, path := range []string{"/businesses/biz-1", "/producers/biz-1", "/businesses", "/places", "/cities/nearest", "/items"} {
		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, path, nil))
		if rr.Code != http.StatusUnauthorized {
			t.Errorf("%s without token: got %d, want 401", path, rr.Code)
		}
	}
}

// TestRegisterProtectedRoutes_HomeRoutesForGuests checks guests reach the Home
// and item view routes with their query strings, and that an upstream 404 (no
// city covers the location) comes back unchanged.
func TestRegisterProtectedRoutes_HomeRoutesForGuests(t *testing.T) {
	type hit struct{ uri, guest string }
	var got hit
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = hit{r.URL.RequestURI(), r.Header.Get("X-Cove-Guest")}
		if r.URL.Path == "/cities/nearest" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"no city covers this location"}`))
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()

	r := chi.NewRouter()
	registerProtectedRoutes(r, stubVerifier{provider: "anonymous"}, upstreams{
		media: upstream.URL, catalog: upstream.URL, directory: upstream.URL, user: upstream.URL,
	})

	tests := []struct {
		uri    string
		status int
	}{
		{"/places?lat=39.68&lon=-104.98&limit=5", http.StatusOK},
		{"/businesses?lat=39.68&lon=-104.98", http.StatusOK},
		{"/cities/nearest?lat=47.6&lon=-122.3", http.StatusNotFound},
		// The item view's routes, with their query strings.
		{"/items/item-1?lat=39.68&lon=-104.98", http.StatusOK},
		{"/items?business_id=biz-1&limit=5", http.StatusOK},
		{"/places/place-1?lat=39.68&lon=-104.98", http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.uri, func(t *testing.T) {
			got = hit{}
			req := httptest.NewRequest(http.MethodGet, tt.uri, nil)
			req.Header.Set("Authorization", "Bearer token")
			rr := httptest.NewRecorder()
			r.ServeHTTP(rr, req)

			if rr.Code != tt.status {
				t.Fatalf("status: got %d, want %d", rr.Code, tt.status)
			}
			if got.uri != tt.uri || got.guest != "true" {
				t.Errorf("upstream got %+v, want uri %s as a guest", got, tt.uri)
			}
			if tt.status == http.StatusNotFound && rr.Body.String() != `{"error":"no city covers this location"}` {
				t.Errorf("404 body: got %q", rr.Body.String())
			}
		})
	}
}
