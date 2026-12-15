package handler

// Database tests for confirmations and the verification rules SQL applies
// (migration 000015_confirmations): one row per person per page, the
// independent_confirmations view (account age), the 6-month window, upheld
// reports, claims and a business's count across its places. Like the vendor
// tests they need a Postgres with every service migrated (cove-user too, for
// profile.users), skip unless COVE_DIRECTORY_TEST_DATABASE_URL is set, and
// remove the rows they add.

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// confirmFixture is a business with two active places and an inactive one, a
// business with no places that makes an item, and people: old accounts and
// one 2 days old. The old accounts predate every backdated confirmation.
type confirmFixture struct {
	db  *pgxpool.Pool
	ctx context.Context

	operator, solo        string // businesses
	place, place2, closed string // places run by operator
	categoryID, item      string // an item made by solo
	old                   []string
	young                 string
	authUIDs              map[string]string // by user ID
}

func newConfirmFixture(t *testing.T) *confirmFixture {
	t.Helper()
	db, ctx := vendorTestDB(t)
	f := &confirmFixture{
		db: db, ctx: ctx,
		operator: newTestUUID(t), solo: newTestUUID(t),
		place: newTestUUID(t), place2: newTestUUID(t), closed: newTestUUID(t),
		categoryID: newTestUUID(t), item: newTestUUID(t),
		young:    newTestUUID(t),
		authUIDs: map[string]string{},
	}
	for range 5 {
		f.old = append(f.old, newTestUUID(t))
	}
	users := append([]string{f.young}, f.old...)
	businesses := []string{f.operator, f.solo}
	places := []string{f.place, f.place2, f.closed}

	t.Cleanup(func() {
		_, _ = db.Exec(ctx, `DELETE FROM directory.confirmations WHERE user_id = ANY($1::uuid[])`, users)
		_, _ = db.Exec(ctx, `DELETE FROM directory.upheld_reports
		                     WHERE business_id = ANY($1::uuid[]) OR place_id = ANY($2::uuid[]) OR item_id = $3`,
			businesses, places, f.item)
		_, _ = db.Exec(ctx, `DELETE FROM profile.users WHERE id = ANY($1::uuid[])`, users)
		_, _ = db.Exec(ctx, `DELETE FROM catalog.items WHERE id = $1`, f.item)
		_, _ = db.Exec(ctx, `DELETE FROM catalog.categories WHERE id = $1`, f.categoryID)
		_, _ = db.Exec(ctx, `DELETE FROM directory.places WHERE id = ANY($1::uuid[])`, places)
		_, _ = db.Exec(ctx, `DELETE FROM directory.businesses WHERE id = ANY($1::uuid[])`, businesses)
	})

	f.exec(t, `INSERT INTO directory.businesses (id, name) VALUES ($1, 'Confirm test operator'), ($2, 'Confirm test solo')`,
		f.operator, f.solo)
	f.exec(t, `INSERT INTO directory.places (id, name, type, operated_by) VALUES
	        ($1, 'Confirm test cafe', 'cafe', $3), ($2, 'Confirm test bar', 'bar', $3)`,
		f.place, f.place2, f.operator)
	f.exec(t, `INSERT INTO directory.places (id, name, type, operated_by, is_active) VALUES ($1, 'Confirm test closed', 'shop', $2, false)`,
		f.closed, f.operator)
	f.exec(t, `INSERT INTO catalog.categories (id, name, path) VALUES ($1, 'Confirm test', $2::ltree)`,
		f.categoryID, "confirm_test_"+strings.ReplaceAll(f.categoryID, "-", ""))
	f.exec(t, `INSERT INTO catalog.items (id, business_id, category_id, name) VALUES ($1, $2, $3, 'Confirm test item')`,
		f.item, f.solo, f.categoryID)

	for _, id := range f.old {
		f.authUIDs[id] = "confirm-test-" + id
		f.exec(t, `INSERT INTO profile.users (id, auth_uid, created_at) VALUES ($1, $2, now() - interval '2 years')`,
			id, f.authUIDs[id])
	}
	f.authUIDs[f.young] = "confirm-test-" + f.young
	f.exec(t, `INSERT INTO profile.users (id, auth_uid, created_at) VALUES ($1, $2, now() - interval '2 days')`,
		f.young, f.authUIDs[f.young])
	return f
}

func (f *confirmFixture) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := f.db.Exec(f.ctx, sql, args...); err != nil {
		t.Fatalf("exec %q: %v", sql, err)
	}
}

// confirmAt adds a confirmation of a page (column is business_id, place_id or
// item_id) made ago (a Postgres interval) by user, copying the account's age
// as the store does.
func (f *confirmFixture) confirmAt(t *testing.T, user, column, page, ago string) {
	t.Helper()
	f.exec(t, `INSERT INTO directory.confirmations (user_id, `+column+`, confirmed_at, account_created_at)
	           SELECT u.id, $2::uuid, now() - $3::interval, u.created_at FROM profile.users u WHERE u.id = $1`,
		user, page, ago)
}

func since() time.Time { return confirmationsSince(time.Now()) }

func (f *confirmFixture) placeRow(t *testing.T, place, asUser string) VerificationRow {
	t.Helper()
	v, err := NewPGStore(f.db).PlaceVerification(f.ctx, place, f.authUIDs[asUser], since())
	if err != nil {
		t.Fatalf("PlaceVerification: %v", err)
	}
	return v
}

func (f *confirmFixture) businessRow(t *testing.T, business string) VerificationRow {
	t.Helper()
	v, err := NewPGStore(f.db).BusinessVerification(f.ctx, business, "", since())
	if err != nil {
		t.Fatalf("BusinessVerification: %v", err)
	}
	return v
}

func TestPGStore_ConfirmAgainMovesConfirmedAt(t *testing.T) {
	f := newConfirmFixture(t)
	store := NewPGStore(f.db)
	caller, err := store.Caller(f.ctx, f.authUIDs[f.old[0]])
	if err != nil {
		t.Fatalf("Caller: %v", err)
	}
	if caller.ID != f.old[0] || time.Since(caller.CreatedAt) < 29*24*time.Hour {
		t.Errorf("caller = %+v", caller)
	}

	if err := store.Confirm(f.ctx, PagePlace, f.place, caller); err != nil {
		t.Fatalf("Confirm: %v", err)
	}
	f.exec(t, `UPDATE directory.confirmations SET confirmed_at = now() - interval '2 months' WHERE user_id = $1`, f.old[0])
	if err := store.Confirm(f.ctx, PagePlace, f.place, caller); err != nil {
		t.Fatalf("Confirm again: %v", err)
	}

	var rows int
	var ageSeconds float64
	if err := f.db.QueryRow(f.ctx, `SELECT count(*), max(extract(epoch FROM now() - confirmed_at))::float8
	        FROM directory.confirmations WHERE user_id = $1 AND place_id = $2`, f.old[0], f.place).Scan(&rows, &ageSeconds); err != nil {
		t.Fatal(err)
	}
	if rows != 1 || ageSeconds > 60 {
		t.Errorf("rows = %d, confirmed %.0fs ago; want one row confirmed just now", rows, ageSeconds)
	}
	if v := f.placeRow(t, f.place, f.old[0]); v.Count != 1 || !v.ConfirmedByMe {
		t.Errorf("verification = %+v, want 1 confirmation, by me", v)
	}
}

func TestPGStore_ConfirmChecksThePage(t *testing.T) {
	f := newConfirmFixture(t)
	store := NewPGStore(f.db)
	caller, err := store.Caller(f.ctx, f.authUIDs[f.old[0]])
	if err != nil {
		t.Fatal(err)
	}

	for _, ok := range []struct {
		kind PageKind
		id   string
	}{{PageBusiness, f.solo}, {PagePlace, f.place}, {PageItem, f.item}} {
		if err := store.Confirm(f.ctx, ok.kind, ok.id, caller); err != nil {
			t.Errorf("Confirm(%s): %v", ok.kind, err)
		}
	}
	var items int
	if err := f.db.QueryRow(f.ctx, `SELECT count(*) FROM directory.confirmations WHERE item_id = $1`, f.item).Scan(&items); err != nil {
		t.Fatal(err)
	}
	if items != 1 {
		t.Errorf("item confirmations = %d, want 1", items)
	}

	for name, bad := range map[string]struct {
		kind PageKind
		id   string
	}{
		"unknown item":     {PageItem, newTestUUID(t)},
		"inactive place":   {PagePlace, f.closed},
		"unknown business": {PageBusiness, newTestUUID(t)},
		"Other":            {PageBusiness, OtherBusinessID},
	} {
		if err := store.Confirm(f.ctx, bad.kind, bad.id, caller); !errors.Is(err, ErrNotFound) {
			t.Errorf("%s: err = %v, want ErrNotFound", name, err)
		}
	}

	if _, err := store.Caller(f.ctx, "confirm-test-nobody"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Caller(nobody) err = %v, want ErrNotFound", err)
	}
}

func TestPGStore_ConfirmationsNeedOneRowPerPage(t *testing.T) {
	f := newConfirmFixture(t)
	// Exactly one page per row.
	if _, err := f.db.Exec(f.ctx, `INSERT INTO directory.confirmations (user_id, place_id, business_id, account_created_at)
	        VALUES ($1, $2, $3, now())`, f.old[0], f.place, f.operator); err == nil {
		t.Error("a confirmation of two pages was stored")
	}
	if _, err := f.db.Exec(f.ctx, `INSERT INTO directory.confirmations (user_id, account_created_at) VALUES ($1, now())`,
		f.old[0]); err == nil {
		t.Error("a confirmation of no page was stored")
	}
	// One per person per page.
	f.confirmAt(t, f.old[0], "item_id", f.item, "1 day")
	if _, err := f.db.Exec(f.ctx, `INSERT INTO directory.confirmations (user_id, item_id, account_created_at)
	        VALUES ($1, $2, now())`, f.old[0], f.item); err == nil {
		t.Error("a second confirmation of the same item was stored")
	}
}

func TestPGStore_PlaceReachesCommunityVerified(t *testing.T) {
	f := newConfirmFixture(t)
	for i, user := range f.old[:2] {
		f.confirmAt(t, user, "place_id", f.place, []string{"1 day", "3 months"}[i])
	}
	if v := f.placeRow(t, f.place, f.old[3]); v.Count != 2 || pageLevel(v) != LevelCommunityAdded || v.ConfirmedByMe {
		t.Errorf("two confirmations: %+v, want 2, Community added, not by me", v)
	}

	f.confirmAt(t, f.old[2], "place_id", f.place, "5 months")
	v := f.placeRow(t, f.place, f.old[0])
	if v.Count != 3 || pageLevel(v) != LevelCommunityVerified || !v.ConfirmedByMe || v.Claimed {
		t.Errorf("three confirmations: %+v, want 3, Community verified, by me", v)
	}
	if v.LastConfirmedAt == nil || time.Since(*v.LastConfirmedAt) > 25*time.Hour || time.Since(*v.LastConfirmedAt) < 23*time.Hour {
		t.Errorf("last_confirmed_at = %v, want a day ago", v.LastConfirmedAt)
	}
	// Each place counts its own confirmations.
	if v := f.placeRow(t, f.place2, f.old[0]); v.Count != 0 || v.ConfirmedByMe {
		t.Errorf("the other place: %+v, want nothing", v)
	}
}

func TestPGStore_YoungAccountsDontCount(t *testing.T) {
	f := newConfirmFixture(t)
	f.confirmAt(t, f.old[0], "place_id", f.place, "1 day")
	f.confirmAt(t, f.old[1], "place_id", f.place, "1 day")
	f.confirmAt(t, f.young, "place_id", f.place, "1 hour")
	if v := f.placeRow(t, f.place, f.young); v.Count != 2 || pageLevel(v) != LevelCommunityAdded || !v.ConfirmedByMe {
		t.Errorf("with a 2-day-old account: %+v, want 2 counted, Community added, by me", v)
	}

	// Age is settled when the confirmation is made: an account 10 days old
	// now that confirmed 5 days ago still doesn't count.
	f.exec(t, `UPDATE directory.confirmations SET account_created_at = now() - interval '10 days',
	                  confirmed_at = now() - interval '5 days' WHERE user_id = $1`, f.young)
	if v := f.placeRow(t, f.place, f.young); v.Count != 2 {
		t.Errorf("confirmed at 5 days old: count = %d, want 2", v.Count)
	}
	// Confirming again at 10 days old counts.
	f.exec(t, `UPDATE directory.confirmations SET confirmed_at = now() WHERE user_id = $1`, f.young)
	if v := f.placeRow(t, f.place, f.young); v.Count != 3 || pageLevel(v) != LevelCommunityVerified {
		t.Errorf("confirmed again at 10 days old: %+v, want 3, Community verified", v)
	}

	var inView int
	if err := f.db.QueryRow(f.ctx, `SELECT count(*) FROM directory.independent_confirmations WHERE place_id = $1`,
		f.place).Scan(&inView); err != nil {
		t.Fatal(err)
	}
	if inView != 3 {
		t.Errorf("independent_confirmations has %d rows, want 3", inView)
	}
}

func TestPGStore_PlaceFallsBack(t *testing.T) {
	f := newConfirmFixture(t)
	// Three confirmations, but one is older than 6 months.
	f.confirmAt(t, f.old[0], "place_id", f.place, "1 day")
	f.confirmAt(t, f.old[1], "place_id", f.place, "2 months")
	f.confirmAt(t, f.old[2], "place_id", f.place, "7 months")
	if v := f.placeRow(t, f.place, ""); v.Count != 2 || pageLevel(v) != LevelCommunityAdded {
		t.Errorf("one older than 6 months: %+v, want 2, Community added", v)
	}

	// Six months with none: nothing counts.
	f.exec(t, `UPDATE directory.confirmations SET confirmed_at = now() - interval '7 months' WHERE place_id = $1`, f.place)
	if v := f.placeRow(t, f.place, ""); v.Count != 0 || v.LastConfirmedAt != nil {
		t.Errorf("all older than 6 months: %+v, want none", v)
	}

	// Three recent confirmations, then an upheld report: back to Community added.
	f.exec(t, `UPDATE directory.confirmations SET confirmed_at = now() - interval '1 month' WHERE place_id = $1`, f.place)
	if v := f.placeRow(t, f.place, ""); pageLevel(v) != LevelCommunityVerified {
		t.Fatalf("three recent: %+v, want Community verified", v)
	}
	f.exec(t, `INSERT INTO directory.upheld_reports (place_id, reason, upheld_at) VALUES ($1, 'closed', now() - interval '1 week')`, f.place)
	if v := f.placeRow(t, f.place, ""); v.Count != 0 || pageLevel(v) != LevelCommunityAdded {
		t.Errorf("after an upheld report: %+v, want 0, Community added", v)
	}
	// Only confirmations after the report count again.
	f.confirmAt(t, f.old[3], "place_id", f.place, "1 day")
	if v := f.placeRow(t, f.place, ""); v.Count != 1 {
		t.Errorf("one confirmation after the report: count = %d, want 1", v.Count)
	}
	// A report against another place changes nothing here.
	f.exec(t, `INSERT INTO directory.upheld_reports (place_id, upheld_at) VALUES ($1, now())`, f.place2)
	if v := f.placeRow(t, f.place, ""); v.Count != 1 {
		t.Errorf("a report on another place: count = %d, want 1", v.Count)
	}
}

func TestPGStore_ClaimedPlace(t *testing.T) {
	f := newConfirmFixture(t)
	if v := f.placeRow(t, f.place, ""); v.Claimed {
		t.Fatalf("unclaimed place reports claimed: %+v", v)
	}
	// Its operator's claim makes the place Business verified.
	f.exec(t, `UPDATE directory.businesses SET claimed_at = now() WHERE id = $1`, f.operator)
	if v := f.placeRow(t, f.place, ""); !v.Claimed || pageLevel(v) != LevelBusinessVerified {
		t.Errorf("operator claimed: %+v, want Business verified", v)
	}
	if v := f.businessRow(t, f.operator); !v.Claimed || pageLevel(v) != LevelBusinessVerified {
		t.Errorf("claimed business: %+v, want Business verified", v)
	}
	// So does the place's own claim.
	f.exec(t, `UPDATE directory.businesses SET claimed_at = NULL WHERE id = $1`, f.operator)
	f.exec(t, `UPDATE directory.places SET claimed_at = now() WHERE id = $1`, f.place)
	if v := f.placeRow(t, f.place, ""); !v.Claimed {
		t.Errorf("place claimed: %+v, want claimed", v)
	}
	if v := f.placeRow(t, f.place2, ""); v.Claimed {
		t.Errorf("a sibling of a claimed place: %+v, want unclaimed", v)
	}
}

// A business is Community verified at 3 distinct people who confirmed it or
// any of its active places, and its level always matches its count.
func (f *confirmFixture) wantBusiness(t *testing.T, label, business string, count int, level string) {
	t.Helper()
	v := f.businessRow(t, business)
	if v.Count != count || pageLevel(v) != level {
		t.Errorf("%s: %+v (%s), want %d, %s", label, v, pageLevel(v), count, level)
	}
}

func TestPGStore_BusinessThreeOnItsOwnPage(t *testing.T) {
	f := newConfirmFixture(t)
	// A business with places, confirmed only on its own page.
	for _, user := range f.old[:2] {
		f.confirmAt(t, user, "business_id", f.operator, "1 day")
	}
	f.wantBusiness(t, "two on the business page", f.operator, 2, LevelCommunityAdded)
	f.confirmAt(t, f.old[2], "business_id", f.operator, "1 day")
	f.wantBusiness(t, "three on the business page", f.operator, 3, LevelCommunityVerified)
	// Its places count only their own confirmations.
	if v := f.placeRow(t, f.place, ""); v.Count != 0 {
		t.Errorf("its place: count = %d, want 0", v.Count)
	}
}

func TestPGStore_BusinessAcrossItsPlacesAndPage(t *testing.T) {
	f := newConfirmFixture(t)
	f.confirmAt(t, f.old[0], "place_id", f.place, "1 day")
	f.confirmAt(t, f.old[1], "place_id", f.place2, "2 months")
	f.wantBusiness(t, "one at each place", f.operator, 2, LevelCommunityAdded)
	f.confirmAt(t, f.old[2], "business_id", f.operator, "1 week")
	f.wantBusiness(t, "one at each place and one on the page", f.operator, 3, LevelCommunityVerified)
	v := f.businessRow(t, f.operator)
	if v.LastConfirmedAt == nil || time.Since(*v.LastConfirmedAt) > 25*time.Hour {
		t.Errorf("last_confirmed_at = %v, want a day ago", v.LastConfirmedAt)
	}
	// Neither place is verified on its own.
	for _, place := range []string{f.place, f.place2} {
		if v := f.placeRow(t, place, ""); v.Count != 1 || pageLevel(v) != LevelCommunityAdded {
			t.Errorf("place %s: %+v, want 1, Community added", place, v)
		}
	}
}

func TestPGStore_BusinessThreeAtOnePlace(t *testing.T) {
	f := newConfirmFixture(t)
	for _, user := range f.old[:3] {
		f.confirmAt(t, user, "place_id", f.place, "1 day")
	}
	f.wantBusiness(t, "three at one place", f.operator, 3, LevelCommunityVerified)
	// The inactive place doesn't add anyone.
	f.confirmAt(t, f.old[3], "place_id", f.closed, "1 day")
	f.wantBusiness(t, "plus one at an inactive place", f.operator, 3, LevelCommunityVerified)
}

func TestPGStore_BusinessCountsEachPersonOnce(t *testing.T) {
	f := newConfirmFixture(t)
	// One person at both places and on the business page, and a second at one
	// place: two people.
	f.confirmAt(t, f.old[0], "place_id", f.place, "1 day")
	f.confirmAt(t, f.old[0], "place_id", f.place2, "1 day")
	f.confirmAt(t, f.old[0], "business_id", f.operator, "1 day")
	f.confirmAt(t, f.old[1], "place_id", f.place2, "1 day")
	f.wantBusiness(t, "the same person at two places", f.operator, 2, LevelCommunityAdded)
	// A young account doesn't count toward the business either.
	f.confirmAt(t, f.young, "place_id", f.place, "1 hour")
	f.wantBusiness(t, "plus a 2-day-old account", f.operator, 2, LevelCommunityAdded)
}

func TestPGStore_BusinessReportResetsItsPlaces(t *testing.T) {
	f := newConfirmFixture(t)
	f.confirmAt(t, f.old[0], "place_id", f.place, "1 day")
	f.confirmAt(t, f.old[1], "place_id", f.place2, "1 day")
	f.confirmAt(t, f.old[2], "business_id", f.operator, "1 day")
	f.wantBusiness(t, "before the report", f.operator, 3, LevelCommunityVerified)

	// A report upheld against the business resets what came before it,
	// from its own page and its places.
	f.exec(t, `INSERT INTO directory.upheld_reports (business_id, upheld_at) VALUES ($1, now() - interval '1 hour')`, f.operator)
	f.wantBusiness(t, "after a report on the business", f.operator, 0, LevelCommunityAdded)
	// The places keep their own confirmations.
	if v := f.placeRow(t, f.place, ""); v.Count != 1 {
		t.Errorf("place after a report on the business: count = %d, want 1", v.Count)
	}
	// Only confirmations after the report count again, wherever they're made.
	f.confirmAt(t, f.old[3], "place_id", f.place, "1 minute")
	f.confirmAt(t, f.old[4], "business_id", f.operator, "1 minute")
	f.wantBusiness(t, "two after the report", f.operator, 2, LevelCommunityAdded)
}

func TestPGStore_PlaceReportResetsOnlyThatPlace(t *testing.T) {
	f := newConfirmFixture(t)
	f.confirmAt(t, f.old[0], "place_id", f.place, "1 day")
	f.confirmAt(t, f.old[1], "place_id", f.place, "1 day")
	f.confirmAt(t, f.old[2], "place_id", f.place2, "1 day")
	f.confirmAt(t, f.old[3], "business_id", f.operator, "1 day")
	f.wantBusiness(t, "before the report", f.operator, 4, LevelCommunityVerified)

	// A report upheld against the cafe drops its two people, for the cafe and
	// for the business; the bar and the business page still count.
	f.exec(t, `INSERT INTO directory.upheld_reports (place_id, upheld_at) VALUES ($1, now() - interval '1 hour')`, f.place)
	f.wantBusiness(t, "after a report on the cafe", f.operator, 2, LevelCommunityAdded)
	if v := f.placeRow(t, f.place, ""); v.Count != 0 {
		t.Errorf("the reported place: count = %d, want 0", v.Count)
	}
	if v := f.placeRow(t, f.place2, ""); v.Count != 1 {
		t.Errorf("the other place: count = %d, want 1", v.Count)
	}
	// Someone who confirmed the cafe before the report and the bar too still
	// counts, through the bar.
	f.confirmAt(t, f.old[0], "place_id", f.place2, "1 day")
	f.wantBusiness(t, "a reported cafe confirmer also at the bar", f.operator, 3, LevelCommunityVerified)
}

func TestPGStore_BusinessWithoutPlaces(t *testing.T) {
	f := newConfirmFixture(t)
	// The same rule with only its own page.
	f.confirmAt(t, f.old[0], "business_id", f.solo, "1 day")
	f.confirmAt(t, f.old[1], "business_id", f.solo, "1 day")
	f.confirmAt(t, f.young, "business_id", f.solo, "1 hour")
	f.wantBusiness(t, "two of its own and a young account", f.solo, 2, LevelCommunityAdded)
	f.confirmAt(t, f.old[2], "business_id", f.solo, "1 day")
	f.wantBusiness(t, "three of its own", f.solo, 3, LevelCommunityVerified)
	// Claimed still wins.
	f.exec(t, `UPDATE directory.businesses SET claimed_at = now() WHERE id = $1`, f.solo)
	if v := f.businessRow(t, f.solo); !v.Claimed || pageLevel(v) != LevelBusinessVerified {
		t.Errorf("claimed: %+v, want Business verified", v)
	}
	if _, err := NewPGStore(f.db).BusinessVerification(f.ctx, newTestUUID(t), "", since()); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown business err = %v, want ErrNotFound", err)
	}
}

func TestPGStore_ItemVerification(t *testing.T) {
	f := newConfirmFixture(t)
	store := NewPGStore(f.db)
	for _, user := range f.old[:3] {
		f.confirmAt(t, user, "item_id", f.item, "1 week")
	}
	v, err := store.ItemVerification(f.ctx, f.item, f.authUIDs[f.old[0]], since())
	if err != nil {
		t.Fatal(err)
	}
	if v.Count != 3 || !v.ConfirmedByMe || pageLevel(v) != LevelCommunityVerified {
		t.Errorf("item: %+v, want 3, by me, Community verified", v)
	}
	// An item is claimed through its maker.
	f.exec(t, `UPDATE directory.businesses SET claimed_at = now() WHERE id = $1`, f.solo)
	if v, _ := store.ItemVerification(f.ctx, f.item, "", since()); !v.Claimed || pageLevel(v) != LevelBusinessVerified {
		t.Errorf("maker claimed: %+v, want Business verified", v)
	}
	f.exec(t, `INSERT INTO directory.upheld_reports (item_id, upheld_at) VALUES ($1, now())`, f.item)
	if v, _ := store.ItemVerification(f.ctx, f.item, "", since()); v.Count != 0 {
		t.Errorf("after an upheld report: count = %d, want 0", v.Count)
	}
}
