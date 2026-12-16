package handler

// Database tests for an item's verification on GET /items/{id}
// (danicajiao/cove#473). They read cove-directory's confirmations, view and
// upheld reports, and cove-user's profile.users, so they need every service
// migrated (scripts/migrate-fresh.sh, as CI does). They use the fixture in
// businesses_db_test.go and remove the rows they add.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/danicajiao/cove/packages/entity"
)

// verifyFixture adds people to the businesses fixture: old accounts, one 2
// days old, and a guest. The old accounts predate every backdated
// confirmation.
type verifyFixture struct {
	fixture
	d        *Deps
	db       *pgxpool.Pool
	old      []string // profile IDs
	young    string
	guest    string
	authUIDs map[string]string // by profile ID
}

func setupVerifyFixture(t *testing.T) *verifyFixture {
	t.Helper()
	// In CI the database is always there: never skip silently.
	if os.Getenv("CI") == "true" && os.Getenv("COVE_CATALOG_TEST_DATABASE_URL") == "" {
		t.Fatal("COVE_CATALOG_TEST_DATABASE_URL must be set in CI")
	}
	db := testPool(t)
	f := &verifyFixture{
		fixture:  setupFixture(t, db),
		d:        &Deps{DB: db},
		db:       db,
		young:    newUUID(t),
		guest:    newUUID(t),
		authUIDs: map[string]string{},
	}
	for range 4 {
		f.old = append(f.old, newUUID(t))
	}
	users := append([]string{f.young, f.guest}, f.old...)
	items := []string{f.itemAtMakerPlace, f.itemAtBothPlaces, f.itemByOtherAtOtherPlace,
		f.itemOtherAtOperatorPlace, f.itemMakerAtOperatorPlace}

	t.Cleanup(func() {
		ctx := context.Background()
		for _, s := range []struct {
			sql string
			arg any
		}{
			{`DELETE FROM directory.confirmations WHERE user_id = ANY($1::uuid[])`, users},
			{`DELETE FROM directory.upheld_reports WHERE item_id = ANY($1::uuid[])`, items},
			{`DELETE FROM profile.users WHERE id = ANY($1::uuid[])`, users},
		} {
			if _, err := db.Exec(ctx, s.sql, s.arg); err != nil {
				t.Errorf("cleanup %q: %v", s.sql, err)
			}
		}
	})

	for _, id := range f.old {
		f.authUIDs[id] = "verify-test-" + id
		exec(t, db, `INSERT INTO profile.users (id, auth_uid, created_at) VALUES ($1, $2, now() - interval '2 years')`,
			id, f.authUIDs[id])
	}
	f.authUIDs[f.young] = "verify-test-" + f.young
	exec(t, db, `INSERT INTO profile.users (id, auth_uid, created_at) VALUES ($1, $2, now() - interval '2 days')`,
		f.young, f.authUIDs[f.young])
	f.authUIDs[f.guest] = "verify-test-" + f.guest
	exec(t, db, `INSERT INTO profile.users (id, auth_uid, is_guest, created_at) VALUES ($1, $2, true, now() - interval '1 year')`,
		f.guest, f.authUIDs[f.guest])
	return f
}

// confirmAt adds a confirmation of an item made ago (a Postgres interval) by
// user, copying the account's age as cove-directory does.
func (f *verifyFixture) confirmAt(t *testing.T, user, item, ago string) {
	t.Helper()
	exec(t, f.db, `INSERT INTO directory.confirmations (user_id, item_id, confirmed_at, account_created_at)
	    SELECT u.id, $2::uuid, now() - $3::interval, u.created_at FROM profile.users u WHERE u.id = $1`,
		user, item, ago)
}

// get requests the item's detail as the profile asUser ("" for no
// X-Cove-Uid) and returns its verification and the raw JSON of it.
func (f *verifyFixture) get(t *testing.T, item, asUser string) (entity.Verification, string) {
	t.Helper()
	r := chi.NewRouter()
	r.Get("/items/{id}", f.d.ItemHandler)
	req := httptest.NewRequest(http.MethodGet, "/items/"+item, nil)
	if asUser != "" {
		req.Header.Set("X-Cove-Uid", f.authUIDs[asUser])
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /items/%s = %d: %s", item, rec.Code, rec.Body)
	}
	var body struct {
		Verification json.RawMessage `json:"verification"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Verification) == 0 {
		t.Fatalf("GET /items/%s has no verification: %s", item, rec.Body)
	}
	var v entity.Verification
	if err := json.Unmarshal(body.Verification, &v); err != nil {
		t.Fatal(err)
	}
	return v, string(body.Verification)
}

// want checks an item's level and count as asUser.
func (f *verifyFixture) want(t *testing.T, label, item, asUser string, count int, level string) entity.Verification {
	t.Helper()
	v, _ := f.get(t, item, asUser)
	if v.ConfirmationCount != count || v.Level != level {
		t.Errorf("%s: %+v, want %d, %s", label, v, count, level)
	}
	return v
}

func TestItemVerification_NoConfirmations(t *testing.T) {
	f := setupVerifyFixture(t)
	v, raw := f.get(t, f.itemAtMakerPlace, f.old[0])
	if want := `{"level":"community_added","confirmation_count":0,"confirmed_by_me":false}`; raw != want {
		t.Errorf("verification = %s, want %s", raw, want)
	}
	if v.LastConfirmedAt != nil {
		t.Errorf("last_confirmed_at = %v, want none", v.LastConfirmedAt)
	}
}

func TestItemVerification_ThreeIndependentVerify(t *testing.T) {
	f := setupVerifyFixture(t)
	f.confirmAt(t, f.old[0], f.itemAtMakerPlace, "1 day")
	f.confirmAt(t, f.old[1], f.itemAtMakerPlace, "3 months")
	f.want(t, "two confirmations", f.itemAtMakerPlace, "", 2, entity.LevelCommunityAdded)

	f.confirmAt(t, f.old[2], f.itemAtMakerPlace, "5 months")
	v := f.want(t, "three confirmations", f.itemAtMakerPlace, "", 3, entity.LevelCommunityVerified)
	if v.LastConfirmedAt == nil || time.Since(*v.LastConfirmedAt) > 25*time.Hour || time.Since(*v.LastConfirmedAt) < 23*time.Hour {
		t.Errorf("last_confirmed_at = %v, want a day ago", v.LastConfirmedAt)
	}

	// Each item counts only its own confirmations.
	f.want(t, "another item by the same maker", f.itemAtBothPlaces, "", 0, entity.LevelCommunityAdded)

	// Older than 6 months doesn't count.
	exec(t, f.db, `UPDATE directory.confirmations SET confirmed_at = now() - interval '7 months' WHERE user_id = $1`, f.old[2])
	f.want(t, "one older than 6 months", f.itemAtMakerPlace, "", 2, entity.LevelCommunityAdded)
}

func TestItemVerification_YoungAccountDoesntCount(t *testing.T) {
	f := setupVerifyFixture(t)
	f.confirmAt(t, f.old[0], f.itemAtMakerPlace, "1 day")
	f.confirmAt(t, f.old[1], f.itemAtMakerPlace, "1 day")
	f.confirmAt(t, f.young, f.itemAtMakerPlace, "1 hour")
	v := f.want(t, "with a 2-day-old account", f.itemAtMakerPlace, f.young, 2, entity.LevelCommunityAdded)
	if !v.ConfirmedByMe {
		t.Errorf("the young account's own view: confirmed_by_me = false, want true")
	}
}

func TestItemVerification_UpheldReportResets(t *testing.T) {
	f := setupVerifyFixture(t)
	for _, user := range f.old[:3] {
		f.confirmAt(t, user, f.itemAtMakerPlace, "1 month")
	}
	f.want(t, "three recent", f.itemAtMakerPlace, "", 3, entity.LevelCommunityVerified)

	exec(t, f.db, `INSERT INTO directory.upheld_reports (item_id, reason, upheld_at) VALUES ($1, 'wrong price', now() - interval '1 week')`,
		f.itemAtMakerPlace)
	v := f.want(t, "after an upheld report", f.itemAtMakerPlace, "", 0, entity.LevelCommunityAdded)
	if v.LastConfirmedAt != nil {
		t.Errorf("after an upheld report: last_confirmed_at = %v, want none", v.LastConfirmedAt)
	}

	// Only confirmations after the report count again.
	f.confirmAt(t, f.old[3], f.itemAtMakerPlace, "1 day")
	f.want(t, "one after the report", f.itemAtMakerPlace, "", 1, entity.LevelCommunityAdded)

	// A report against another item changes nothing here.
	exec(t, f.db, `INSERT INTO directory.upheld_reports (item_id, upheld_at) VALUES ($1, now())`, f.itemAtBothPlaces)
	f.want(t, "a report on another item", f.itemAtMakerPlace, "", 1, entity.LevelCommunityAdded)
}

func TestItemVerification_MakerClaimed(t *testing.T) {
	f := setupVerifyFixture(t)
	f.confirmAt(t, f.old[0], f.itemMakerAtOperatorPlace, "1 day")

	// The item is at the operator's place, but a place's claim says nothing
	// about the item's details: that stays with the availability line.
	exec(t, f.db, `UPDATE directory.businesses SET claimed_at = now() WHERE id = $1`, f.operator)
	exec(t, f.db, `UPDATE directory.places SET claimed_at = now() WHERE id = $1`, f.operatorPlace)
	f.want(t, "its place and operator claimed", f.itemMakerAtOperatorPlace, "", 1, entity.LevelCommunityAdded)

	// Its maker's claim makes it Business verified; the count stays.
	exec(t, f.db, `UPDATE directory.businesses SET claimed_at = now() WHERE id = $1`, f.maker)
	f.want(t, "maker claimed", f.itemMakerAtOperatorPlace, "", 1, entity.LevelBusinessVerified)
	f.want(t, "another item by the claimed maker", f.itemAtMakerPlace, "", 0, entity.LevelBusinessVerified)
}

func TestItemVerification_ConfirmedByMe(t *testing.T) {
	f := setupVerifyFixture(t)
	f.confirmAt(t, f.old[0], f.itemAtMakerPlace, "1 day")
	// An old confirmation no longer counts, but it's still the caller's.
	f.confirmAt(t, f.old[1], f.itemAtMakerPlace, "8 months")

	for _, tc := range []struct {
		label  string
		asUser string
		want   bool
	}{
		{"the confirmer", f.old[0], true},
		{"a confirmer whose confirmation no longer counts", f.old[1], true},
		{"someone else", f.old[2], false},
		{"a guest", f.guest, false},
		{"no X-Cove-Uid", "", false},
	} {
		v, _ := f.get(t, f.itemAtMakerPlace, tc.asUser)
		if v.ConfirmedByMe != tc.want || v.ConfirmationCount != 1 {
			t.Errorf("%s: %+v, want confirmed_by_me %v and 1 confirmation", tc.label, v, tc.want)
		}
	}
	// A caller with no profile.
	r := chi.NewRouter()
	r.Get("/items/{id}", f.d.ItemHandler)
	req := httptest.NewRequest(http.MethodGet, "/items/"+f.itemAtMakerPlace, nil)
	req.Header.Set("X-Cove-Uid", "verify-test-nobody")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"confirmed_by_me":false`) {
		t.Errorf("no profile: %d %s, want confirmed_by_me false", rec.Code, rec.Body)
	}
}

// cove-directory computes an item's verification with entity.ItemVerificationSQL
// and entity.VerificationRow (its itemVerificationSQL is that value). Item
// detail here must report exactly what that query gives, for every caller and
// state.
func TestItemVerification_MatchesDirectory(t *testing.T) {
	f := setupVerifyFixture(t)
	ctx := context.Background()
	directory := func(item, asUser string) entity.Verification {
		t.Helper()
		var row entity.VerificationRow
		if err := f.db.QueryRow(ctx, entity.ItemVerificationSQL, item, f.authUIDs[asUser],
			entity.ConfirmationsSince(time.Now())).Scan(row.Dest()...); err != nil {
			t.Fatalf("directory query: %v", err)
		}
		return row.Verification()
	}
	same := func(label string) {
		t.Helper()
		for _, item := range []string{f.itemAtMakerPlace, f.itemAtBothPlaces} {
			for _, asUser := range []string{"", f.old[0], f.young, f.guest} {
				got, _ := f.get(t, item, asUser)
				want := directory(item, asUser)
				if got.Level != want.Level || got.ConfirmationCount != want.ConfirmationCount ||
					got.ConfirmedByMe != want.ConfirmedByMe || (got.LastConfirmedAt == nil) != (want.LastConfirmedAt == nil) ||
					(got.LastConfirmedAt != nil && !got.LastConfirmedAt.Equal(*want.LastConfirmedAt)) {
					t.Errorf("%s, item %s as %q: catalog %+v, directory %+v", label, item, asUser, got, want)
				}
			}
		}
	}

	same("nothing")
	f.confirmAt(t, f.old[0], f.itemAtMakerPlace, "1 day")
	f.confirmAt(t, f.old[1], f.itemAtMakerPlace, "2 months")
	f.confirmAt(t, f.young, f.itemAtMakerPlace, "1 hour")
	f.confirmAt(t, f.old[2], f.itemAtBothPlaces, "7 months")
	same("some confirmations")
	f.confirmAt(t, f.old[3], f.itemAtMakerPlace, "3 days")
	if v := directory(f.itemAtMakerPlace, ""); v.ConfirmationCount != 3 || v.Level != entity.LevelCommunityVerified {
		t.Fatalf("three counted: %+v, want 3, Community verified", v)
	}
	same("verified")
	exec(t, f.db, `INSERT INTO directory.upheld_reports (item_id, upheld_at) VALUES ($1, now() - interval '2 days')`, f.itemAtMakerPlace)
	same("after a report")
	exec(t, f.db, `UPDATE directory.businesses SET claimed_at = now() WHERE id = $1`, f.maker)
	same("maker claimed")
}
