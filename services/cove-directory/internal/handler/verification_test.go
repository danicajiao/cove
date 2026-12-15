package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/danicajiao/cove/packages/imgproxy"
)

// confirmCall is one stored confirmation in the fake store.
type confirmCall struct {
	kind   PageKind
	pageID string
	caller CallerRow
}

func (f *fakeStore) Caller(_ context.Context, authUID string) (CallerRow, error) {
	if f.err != nil {
		return CallerRow{}, f.err
	}
	c, ok := f.callers[authUID]
	if !ok {
		return CallerRow{}, ErrNotFound
	}
	return c, nil
}

// Confirm stores a row for listed pages only, as PGStore does: a business in
// businesses (never Other), a place in places, an item in itemIDs.
func (f *fakeStore) Confirm(_ context.Context, kind PageKind, pageID string, caller CallerRow) error {
	if f.err != nil {
		return f.err
	}
	var ok bool
	switch kind {
	case PageBusiness:
		_, ok = f.businesses[pageID]
		ok = ok && pageID != OtherBusinessID
	case PagePlace:
		_, ok = f.places[pageID]
	case PageItem:
		ok = f.itemIDs[pageID]
	}
	if !ok {
		return ErrNotFound
	}
	f.confirmed = append(f.confirmed, confirmCall{kind, pageID, caller})
	return nil
}

func (f *fakeStore) BusinessVerification(_ context.Context, id, _ string, since time.Time) (BusinessVerificationRow, error) {
	f.verifySince = since
	return f.bizVerifications[id], f.err
}

func (f *fakeStore) PlaceVerification(_ context.Context, id, _ string, since time.Time) (VerificationRow, error) {
	f.verifySince = since
	return f.verifications[id], f.err
}

func (f *fakeStore) ItemVerification(_ context.Context, id, _ string, since time.Time) (VerificationRow, error) {
	f.verifySince = since
	return f.verifications[id], f.err
}

const (
	itemID   = "c0000000-0000-0000-0000-000000000001"
	callerID = "d0000000-0000-0000-0000-000000000001"
	authUID  = "firebase-uid-1"
)

// newConfirmStore is newTestStore with a caller, an item and verification
// rows.
func newConfirmStore() *fakeStore {
	s := newTestStore()
	s.callers = map[string]CallerRow{
		authUID: {ID: callerID, CreatedAt: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)},
	}
	s.itemIDs = map[string]bool{itemID: true}
	last := time.Date(2026, 12, 1, 15, 4, 5, 0, time.UTC)
	s.verifications = map[string]VerificationRow{
		cafeID: {Count: 3, LastConfirmedAt: &last, ConfirmedByMe: true},
		itemID: {Count: 1, LastConfirmedAt: &last, ConfirmedByMe: true},
	}
	s.bizVerifications = map[string]BusinessVerificationRow{
		mangoID: {VerificationRow: VerificationRow{Claimed: true, Count: 4, LastConfirmedAt: &last}, HasPlaces: true},
	}
	return s
}

// servePost routes a POST through a chi router like main does: the confirm
// routes sit behind AccountRequiredMiddleware.
func servePost(t *testing.T, store Store, path string, header map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	signer, err := imgproxy.NewSigner(testKey, testSalt, "https://img.example.com", "cove-media", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	d := &Deps{Store: store, Signer: signer}
	r := chi.NewRouter()
	r.Group(func(r chi.Router) {
		r.Use(AccountRequiredMiddleware)
		r.Post("/businesses/{id}/confirmations", d.ConfirmBusinessHandler)
		r.Post("/places/{id}/confirmations", d.ConfirmPlaceHandler)
		r.Post("/items/{id}/confirmations", d.ConfirmItemHandler)
	})
	req := httptest.NewRequest(http.MethodPost, path, nil)
	for k, v := range header {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func signedIn() map[string]string {
	return map[string]string{"X-Cove-Uid": authUID, "X-Cove-Guest": "false"}
}

func TestPlaceLevel(t *testing.T) {
	for _, tc := range []struct {
		name string
		row  VerificationRow
		want string
	}{
		{"no confirmations", VerificationRow{}, LevelCommunityAdded},
		{"two confirmations", VerificationRow{Count: 2}, LevelCommunityAdded},
		{"three confirmations", VerificationRow{Count: 3}, LevelCommunityVerified},
		{"many confirmations", VerificationRow{Count: 23}, LevelCommunityVerified},
		{"claimed without confirmations", VerificationRow{Claimed: true}, LevelBusinessVerified},
		{"claimed with confirmations", VerificationRow{Claimed: true, Count: 5}, LevelBusinessVerified},
	} {
		if got := placeLevel(tc.row); got != tc.want {
			t.Errorf("%s: placeLevel = %s, want %s", tc.name, got, tc.want)
		}
	}
}

func TestBusinessLevel(t *testing.T) {
	for _, tc := range []struct {
		name string
		row  BusinessVerificationRow
		want string
	}{
		{"claimed", BusinessVerificationRow{VerificationRow: VerificationRow{Claimed: true}}, LevelBusinessVerified},
		{"claimed, with a verified place", BusinessVerificationRow{
			VerificationRow: VerificationRow{Claimed: true}, HasPlaces: true, BestPlaceCount: 3,
		}, LevelBusinessVerified},
		{"a place is verified", BusinessVerificationRow{HasPlaces: true, BestPlaceCount: 3}, LevelCommunityVerified},
		{"no place is verified", BusinessVerificationRow{HasPlaces: true, BestPlaceCount: 2}, LevelCommunityAdded},
		// With places, only a verified place verifies the business.
		{"places, own confirmations only", BusinessVerificationRow{
			VerificationRow: VerificationRow{Count: 5}, HasPlaces: true, OwnCount: 5, BestPlaceCount: 1,
		}, LevelCommunityAdded},
		{"no places, three of its own", BusinessVerificationRow{OwnCount: 3}, LevelCommunityVerified},
		{"no places, two of its own", BusinessVerificationRow{OwnCount: 2}, LevelCommunityAdded},
		{"nothing", BusinessVerificationRow{}, LevelCommunityAdded},
	} {
		if got := businessLevel(tc.row); got != tc.want {
			t.Errorf("%s: businessLevel = %s, want %s", tc.name, got, tc.want)
		}
	}
}

func TestConfirmationsSince(t *testing.T) {
	now := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	if got, want := confirmationsSince(now), time.Date(2026, 6, 15, 10, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("confirmationsSince = %v, want %v", got, want)
	}
}

func TestVerification_JSON(t *testing.T) {
	last := time.Date(2026, 12, 1, 15, 4, 5, 0, time.UTC)
	b, _ := json.Marshal(VerificationRow{Count: 2, LastConfirmedAt: &last}.verification(LevelCommunityAdded))
	if got, want := string(b), `{"level":"community_added","confirmation_count":2,"last_confirmed_at":"2026-12-01T15:04:05Z","confirmed_by_me":false}`; got != want {
		t.Errorf("json = %s, want %s", got, want)
	}
	// No confirmations: last_confirmed_at is left out.
	b, _ = json.Marshal(VerificationRow{}.verification(LevelCommunityAdded))
	if strings.Contains(string(b), "last_confirmed_at") {
		t.Errorf("json = %s, want no last_confirmed_at", b)
	}
}

func TestConfirm_GuestIsForbiddenAndStoresNothing(t *testing.T) {
	for _, path := range []string{
		"/businesses/" + mangoID + "/confirmations",
		"/places/" + cafeID + "/confirmations",
		"/items/" + itemID + "/confirmations",
	} {
		store := newConfirmStore()
		rec := servePost(t, store, path, map[string]string{"X-Cove-Uid": authUID, "X-Cove-Guest": "true"})
		if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), `"account_required"`) {
			t.Errorf("%s: %d %s, want 403 account_required", path, rec.Code, rec.Body)
		}
		if len(store.confirmed) != 0 {
			t.Errorf("%s: stored %+v, want nothing", path, store.confirmed)
		}
	}
}

func TestConfirm_RecordsAndReturnsVerification(t *testing.T) {
	for _, tc := range []struct {
		path      string
		kind      PageKind
		id, level string
		count     int
	}{
		{"/businesses/" + mangoID + "/confirmations", PageBusiness, mangoID, LevelBusinessVerified, 4},
		{"/places/" + cafeID + "/confirmations", PagePlace, cafeID, LevelCommunityVerified, 3},
		{"/items/" + itemID + "/confirmations", PageItem, itemID, LevelCommunityAdded, 1},
	} {
		store := newConfirmStore()
		rec := servePost(t, store, tc.path, signedIn())
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status = %d, want 200: %s", tc.path, rec.Code, rec.Body)
		}
		if len(store.confirmed) != 1 {
			t.Fatalf("%s: stored %+v, want one confirmation", tc.path, store.confirmed)
		}
		if c := store.confirmed[0]; c.kind != tc.kind || c.pageID != tc.id || c.caller.ID != callerID {
			t.Errorf("%s: stored %+v", tc.path, c)
		}
		var got Verification
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.Level != tc.level || got.ConfirmationCount != tc.count || got.LastConfirmedAt == nil {
			t.Errorf("%s: verification = %+v, want %s with %d", tc.path, got, tc.level, tc.count)
		}
		// The window starts 6 months back.
		if want := confirmationsSince(time.Now()); store.verifySince.Sub(want).Abs() > time.Minute {
			t.Errorf("%s: since = %v, want about %v", tc.path, store.verifySince, want)
		}
	}
}

func TestConfirm_NotFound(t *testing.T) {
	for name, path := range map[string]string{
		"unknown item":     "/items/" + missingID + "/confirmations",
		"unknown place":    "/places/" + missingID + "/confirmations",
		"unknown business": "/businesses/" + missingID + "/confirmations",
		"Other":            "/businesses/" + otherID + "/confirmations",
		"Other, uppercase": "/businesses/" + strings.ToUpper(otherID) + "/confirmations",
		"malformed ID":     "/items/not-a-uuid/confirmations",
	} {
		store := newConfirmStore()
		rec := servePost(t, store, path, signedIn())
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: status = %d, want 404: %s", name, rec.Code, rec.Body)
		}
		if len(store.confirmed) != 0 {
			t.Errorf("%s: stored %+v", name, store.confirmed)
		}
	}
}

func TestConfirm_NoProfileIsNotFound(t *testing.T) {
	store := newConfirmStore()
	rec := servePost(t, store, "/places/"+cafeID+"/confirmations", map[string]string{"X-Cove-Uid": "someone-else"})
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "user profile not found") {
		t.Errorf("status = %d %s, want 404 user profile not found", rec.Code, rec.Body)
	}
	if len(store.confirmed) != 0 {
		t.Errorf("stored %+v", store.confirmed)
	}
}

func TestConfirm_StoreErrorIs500(t *testing.T) {
	store := newConfirmStore()
	store.err = errors.New("boom")
	rec := servePost(t, store, "/places/"+cafeID+"/confirmations", signedIn())
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

func TestDetail_ReturnsVerification(t *testing.T) {
	store := newConfirmStore()
	for path, want := range map[string]Verification{
		"/businesses/" + mangoID: {Level: LevelBusinessVerified, ConfirmationCount: 4},
		"/places/" + cafeID:      {Level: LevelCommunityVerified, ConfirmationCount: 3, ConfirmedByMe: true},
		// A page with no confirmations still sends verification.
		"/businesses/" + emptyID: {Level: LevelCommunityAdded},
	} {
		rec := serve(t, store, path)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status = %d: %s", path, rec.Code, rec.Body)
		}
		var got struct {
			Verification *Verification `json:"verification"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		v := got.Verification
		if v == nil || v.Level != want.Level || v.ConfirmationCount != want.ConfirmationCount || v.ConfirmedByMe != want.ConfirmedByMe {
			t.Errorf("%s: verification = %+v, want %+v", path, v, want)
		}
	}
}
