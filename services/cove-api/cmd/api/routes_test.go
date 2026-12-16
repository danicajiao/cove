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
			hits[name] = r.Method + " " + r.URL.Path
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
		method   string
		path     string
		upstream string
	}{
		{http.MethodGet, "/businesses/biz-1", "cove-directory"},
		{http.MethodGet, "/producers/biz-1", "cove-directory"}, // deprecated alias
		{http.MethodGet, "/places/place-1", "cove-directory"},
		{http.MethodGet, "/places", "cove-directory"},
		{http.MethodGet, "/businesses", "cove-directory"},
		{http.MethodGet, "/cities/nearest", "cove-directory"},
		{http.MethodGet, "/items/item-1", "cove-catalog"},
		{http.MethodGet, "/items", "cove-catalog"},
		{http.MethodGet, "/discovery", "cove-catalog"},
		{http.MethodGet, "/users/me/follows", "cove-user"},
		{http.MethodGet, "/images", "cove-media"},
		// Confirmations all go to cove-directory, including the item one,
		// which wins over cove-catalog's "/items/*".
		{http.MethodPost, "/businesses/biz-1/confirmations", "cove-directory"},
		{http.MethodPost, "/places/place-1/confirmations", "cove-directory"},
		{http.MethodPost, "/items/item-1/confirmations", "cove-directory"},
		// Other paths under an item still go to cove-catalog.
		{http.MethodGet, "/items/item-1/confirmations/extra", "cove-catalog"},
		{http.MethodGet, "/items/confirmations", "cove-catalog"},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			clear(hits)
			req := httptest.NewRequest(tt.method, tt.path, nil)
			req.Header.Set("Authorization", "Bearer token")
			rr := httptest.NewRecorder()
			r.ServeHTTP(rr, req)

			if rr.Code != http.StatusOK {
				t.Fatalf("status: got %d, want 200", rr.Code)
			}
			if len(hits) != 1 {
				t.Fatalf("upstreams hit: got %v, want only %s", hits, tt.upstream)
			}
			if got, ok := hits[tt.upstream]; !ok || got != tt.method+" "+tt.path {
				t.Errorf("upstream %s: got hits %v, want %s %s", tt.upstream, hits, tt.method, tt.path)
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
	for _, path := range []string{"/businesses/biz-1/confirmations", "/places/place-1/confirmations", "/items/item-1/confirmations"} {
		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, path, nil))
		if rr.Code != http.StatusUnauthorized {
			t.Errorf("POST %s without token: got %d, want 401", path, rr.Code)
		}
	}
}

// TestRegisterProtectedRoutes_ConfirmationsForGuests checks the gateway
// doesn't block confirmations itself: each confirm request reaches
// cove-directory with X-Cove-Guest set from the token, and the upstream's
// answer (403 account_required for a guest, the new verification for a
// signed-up user) comes back unchanged. The upstream stands in for
// cove-directory's AccountRequiredMiddleware.
func TestRegisterProtectedRoutes_ConfirmationsForGuests(t *testing.T) {
	const verification = `{"level":"community_added","confirmation_count":1,"confirmed_by_me":true}`
	var reached []string
	directory := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = append(reached, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("X-Cove-Guest") == "true" {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":"account_required"}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(verification))
	}))
	defer directory.Close()
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("confirm request reached the wrong upstream: %s %s", r.Method, r.URL.Path)
	}))
	defer other.Close()

	tests := []struct {
		name     string
		provider string
		status   int
		body     string
	}{
		{"guest", "anonymous", http.StatusForbidden, `{"error":"account_required"}`},
		{"signed up", "password", http.StatusOK, verification},
	}
	for _, tt := range tests {
		r := chi.NewRouter()
		registerProtectedRoutes(r, stubVerifier{provider: tt.provider}, upstreams{
			media: other.URL, catalog: other.URL, directory: directory.URL, user: other.URL,
		})
		for _, path := range []string{"/businesses/biz-1/confirmations", "/places/place-1/confirmations", "/items/item-1/confirmations"} {
			t.Run(tt.name+" "+path, func(t *testing.T) {
				reached = nil
				req := httptest.NewRequest(http.MethodPost, path, nil)
				req.Header.Set("Authorization", "Bearer token")
				rr := httptest.NewRecorder()
				r.ServeHTTP(rr, req)

				if len(reached) != 1 || reached[0] != "POST "+path {
					t.Fatalf("cove-directory got %v, want [POST %s]", reached, path)
				}
				if rr.Code != tt.status {
					t.Errorf("status: got %d, want %d", rr.Code, tt.status)
				}
				if rr.Body.String() != tt.body {
					t.Errorf("body: got %q, want %q", rr.Body.String(), tt.body)
				}
			})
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
