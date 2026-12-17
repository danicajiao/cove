package handler

// Database tests for vendors: PGStore.PlaceVendors, PGStore.BusinessSellsAt,
// PGStore.SignalsByBusiness and the place_vendors rules from migration
// 000006_place_vendors. Like store_db_test.go they need a Postgres with the
// cove-directory and cove-catalog migrations applied, skip unless
// COVE_DIRECTORY_TEST_DATABASE_URL is set, and remove the rows they add.

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/danicajiao/cove/packages/imgproxy"
)

func vendorTestDB(t *testing.T) (*pgxpool.Pool, context.Context) {
	t.Helper()
	dsn := os.Getenv("COVE_DIRECTORY_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("COVE_DIRECTORY_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(db.Close)
	return db, ctx
}

// vendorFixture is a market with an operator and vendors of every kind.
type vendorFixture struct {
	categoryID, signalID                                   string
	operator, rowVendor, itemMaker, inactive, rowWithItems string
	market, cafe                                           string
	itemIDs                                                []string
}

func newVendorFixture(t *testing.T, db *pgxpool.Pool, ctx context.Context) vendorFixture {
	t.Helper()
	f := vendorFixture{
		categoryID: newTestUUID(t), signalID: newTestUUID(t),
		operator: newTestUUID(t), rowVendor: newTestUUID(t), itemMaker: newTestUUID(t),
		inactive: newTestUUID(t), rowWithItems: newTestUUID(t),
		market: newTestUUID(t), cafe: newTestUUID(t),
		itemIDs: []string{newTestUUID(t), newTestUUID(t), newTestUUID(t), newTestUUID(t), newTestUUID(t)},
	}
	path := "vendor_test_" + strings.ReplaceAll(f.categoryID, "-", "")
	businesses := []string{f.operator, f.rowVendor, f.itemMaker, f.inactive, f.rowWithItems}
	places := []string{f.market, f.cafe}

	t.Cleanup(func() {
		_, _ = db.Exec(ctx, `DELETE FROM catalog.availability WHERE item_id = ANY($1::uuid[])`, f.itemIDs)
		_, _ = db.Exec(ctx, `DELETE FROM catalog.items WHERE id = ANY($1::uuid[])`, f.itemIDs)
		_, _ = db.Exec(ctx, `DELETE FROM catalog.entity_signals WHERE signal_id = $1`, f.signalID)
		_, _ = db.Exec(ctx, `DELETE FROM catalog.signals WHERE id = $1`, f.signalID)
		_, _ = db.Exec(ctx, `DELETE FROM catalog.media WHERE business_id = ANY($1::uuid[])`, businesses)
		_, _ = db.Exec(ctx, `DELETE FROM catalog.categories WHERE id = $1`, f.categoryID)
		_, _ = db.Exec(ctx, `DELETE FROM directory.places WHERE id = ANY($1::uuid[])`, places)
		_, _ = db.Exec(ctx, `DELETE FROM directory.businesses WHERE id = ANY($1::uuid[])`, businesses)
	})

	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("exec %q: %v", sql, err)
		}
	}
	exec(`INSERT INTO directory.businesses (id, name) VALUES
	        ($1, 'Vendor test operator'), ($2, 'Vendor test Zeal'), ($3, 'Vendor test Bonfire'),
	        ($4, 'Vendor test Alpine')`,
		f.operator, f.rowVendor, f.itemMaker, f.rowWithItems)
	exec(`INSERT INTO directory.businesses (id, name, is_active) VALUES ($1, 'Vendor test Closed', false)`, f.inactive)
	exec(`INSERT INTO directory.places (id, name, type, operated_by, location) VALUES
	        ($1, 'Vendor test market', 'market', $3, ST_Point(-104.99, 39.74)::geography), ($2, 'Vendor test cafe', 'cafe', $3, ST_Point(-104.99, 39.74)::geography)`,
		f.market, f.cafe, f.operator)
	exec(`INSERT INTO catalog.categories (id, name, path) VALUES ($1, 'Vendor test', $2::ltree)`, f.categoryID, path)

	// Items at the market: one by a maker with no vendor row, one by a vendor
	// with a row, one by the operator, one by Other and one by the inactive
	// business.
	makers := []string{f.itemMaker, f.rowWithItems, f.operator, OtherBusinessID, f.inactive}
	for i, maker := range makers {
		exec(`INSERT INTO catalog.items (id, business_id, category_id, name) VALUES ($1, $2, $3, 'Vendor test item')`,
			f.itemIDs[i], maker, f.categoryID)
		exec(`INSERT INTO catalog.availability (item_id, place_id) VALUES ($1, $2)`, f.itemIDs[i], f.market)
	}

	exec(`INSERT INTO directory.place_vendors (business_id, place_id, schedule, note) VALUES
	        ($1, $3, 'Sundays', 'Booth 4'), ($2, $3, NULL, NULL), ($4, $3, NULL, NULL)`,
		f.rowVendor, f.inactive, f.market, f.rowWithItems)

	exec(`INSERT INTO catalog.media (business_id, media_key, role, width, height) VALUES ($1, 'logos/zeal.png', 'logo', 256, 256)`,
		f.rowVendor)
	exec(`INSERT INTO catalog.signals (id, code, name, verification_method) VALUES ($1, $2, 'Vendor test signal', 'manual_review')`,
		f.signalID, "test_"+f.signalID)
	exec(`INSERT INTO catalog.entity_signals (signal_id, business_id, status) VALUES ($1, $2, 'verified')`,
		f.signalID, f.rowVendor)
	return f
}

func TestPGStore_PlaceVendors(t *testing.T) {
	db, ctx := vendorTestDB(t)
	f := newVendorFixture(t, db, ctx)
	store := NewPGStore(db)

	rows, err := store.PlaceVendors(ctx, f.market)
	if err != nil {
		t.Fatalf("PlaceVendors: %v", err)
	}
	byID := map[string]VendorRow{}
	for _, r := range rows {
		if _, dup := byID[r.ID]; dup {
			t.Errorf("business %s listed twice", r.ID)
		}
		byID[r.ID] = r
	}
	// Every candidate, flagged; the handler does the dropping.
	checks := map[string]struct{ hasRow, active, operator bool }{
		f.rowVendor:     {hasRow: true, active: true},
		f.rowWithItems:  {hasRow: true, active: true},
		f.inactive:      {hasRow: true},
		f.itemMaker:     {active: true},
		f.operator:      {active: true, operator: true},
		OtherBusinessID: {active: true},
	}
	if len(byID) != len(checks) {
		t.Errorf("got %d candidates, want %d: %+v", len(byID), len(checks), rows)
	}
	for id, want := range checks {
		got, ok := byID[id]
		if !ok {
			t.Errorf("candidate %s missing", id)
			continue
		}
		if got.HasRow != want.hasRow || got.Active != want.active || got.IsOperator != want.operator {
			t.Errorf("%s (%s): row=%v active=%v operator=%v, want %+v", id, got.Name, got.HasRow, got.Active, got.IsOperator, want)
		}
	}
	zeal := byID[f.rowVendor]
	if zeal.Schedule == nil || *zeal.Schedule != "Sundays" || zeal.LogoKey == nil || zeal.LogoWidth != 256 {
		t.Errorf("zeal = %+v, want schedule and logo", zeal)
	}

	signals, err := store.SignalsByBusiness(ctx, []string{f.rowVendor, f.itemMaker})
	if err != nil {
		t.Fatalf("SignalsByBusiness: %v", err)
	}
	if len(signals[f.rowVendor]) != 1 || len(signals[f.itemMaker]) != 0 {
		t.Errorf("signals = %+v, want one for the row vendor only", signals)
	}

	// Through the handler: the operator, Other and the inactive business are
	// dropped, and row vendors come first.
	vendors, err := (&Deps{Store: store, Signer: testSigner(t)}).placeVendors(ctx, f.market, f.operator)
	if err != nil {
		t.Fatalf("placeVendors: %v", err)
	}
	var names []string
	for _, v := range vendors {
		names = append(names, v.Name)
	}
	want := "Vendor test Alpine,Vendor test Zeal,Vendor test Bonfire"
	if strings.Join(names, ",") != want {
		t.Errorf("vendors = %v, want %s", names, want)
	}
}

func TestPGStore_BusinessSellsAt(t *testing.T) {
	db, ctx := vendorTestDB(t)
	f := newVendorFixture(t, db, ctx)

	places, err := NewPGStore(db).BusinessSellsAt(ctx, f.rowVendor, nil, nil)
	if err != nil {
		t.Fatalf("BusinessSellsAt: %v", err)
	}
	if len(places) != 1 || places[0].ID != f.market || places[0].Type != "market" ||
		places[0].Schedule == nil || *places[0].Schedule != "Sundays" || places[0].Note == nil {
		t.Errorf("sells at = %+v, want the market on Sundays", places)
	}

	// An inactive place drops out.
	if _, err := db.Exec(ctx, `UPDATE directory.places SET is_active = false WHERE id = $1`, f.market); err != nil {
		t.Fatal(err)
	}
	places, err = NewPGStore(db).BusinessSellsAt(ctx, f.rowVendor, nil, nil)
	if err != nil || len(places) != 0 {
		t.Errorf("sells at = %+v, %v; want none once the market is inactive", places, err)
	}

	// A business that only makes items there sells at nothing.
	places, err = NewPGStore(db).BusinessSellsAt(ctx, f.itemMaker, nil, nil)
	if err != nil || len(places) != 0 {
		t.Errorf("item maker sells at = %+v, %v; want none", places, err)
	}
}

func TestPlaceVendorsRules(t *testing.T) {
	db, ctx := vendorTestDB(t)
	f := newVendorFixture(t, db, ctx)

	cases := map[string]string{
		"operator as vendor": `INSERT INTO directory.place_vendors (business_id, place_id) VALUES ('` + f.operator + `', '` + f.market + `')`,
		"Other as vendor": `INSERT INTO directory.place_vendors (business_id, place_id) VALUES ('` + OtherBusinessID + `', '` +
			f.market + `')`,
		"vendor made operator": `UPDATE directory.places SET operated_by = '` + f.rowVendor + `' WHERE id = '` + f.market + `'`,
	}
	for name, sql := range cases {
		if _, err := db.Exec(ctx, sql); err == nil {
			t.Errorf("%s: succeeded, want an error", name)
		}
	}

	// A vendor at the market can still run another place.
	if _, err := db.Exec(ctx, `UPDATE directory.places SET operated_by = $1 WHERE id = $2`, f.rowVendor, f.cafe); err != nil {
		t.Errorf("vendor operating another place: %v", err)
	}
}

func testSigner(t *testing.T) *imgproxy.Signer {
	t.Helper()
	signer, err := imgproxy.NewSigner(testKey, testSalt, "https://img.example.com", "cove-media", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	return signer
}

// Place items are the shared ItemSummary: the maker (none for Other), the
// category and the sale price. An item whose maker is inactive isn't listed.
func TestPGStore_PlaceItems(t *testing.T) {
	db, ctx := vendorTestDB(t)
	f := newVendorFixture(t, db, ctx)
	if _, err := db.Exec(ctx, `UPDATE catalog.items SET price_cents = 2300, sale_price_cents = 1800 WHERE id = $1`, f.itemIDs[0]); err != nil {
		t.Fatal(err)
	}

	rows, err := NewPGStore(db).PlaceItems(ctx, f.market)
	if err != nil {
		t.Fatalf("PlaceItems: %v", err)
	}
	byID := map[string]PlaceItemRow{}
	for _, r := range rows {
		byID[r.ID] = r
	}
	// itemIDs: maker, vendor with a row, operator, Other, inactive maker.
	if len(rows) != 4 {
		t.Fatalf("PlaceItems = %d rows, want 4 (not the inactive maker's)", len(rows))
	}
	if _, ok := byID[f.itemIDs[4]]; ok {
		t.Errorf("item by the inactive business is listed")
	}

	signer, err := imgproxy.NewSigner(strings.Repeat("ab", 32), strings.Repeat("cd", 32), "https://img.test", "cove", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	onSale := byID[f.itemIDs[0]].Summary(signer)
	if onSale.Business == nil || onSale.Business.ID != f.itemMaker || onSale.Business.Name != "Vendor test Bonfire" {
		t.Errorf("maker's item business = %+v, want Vendor test Bonfire", onSale.Business)
	}
	if onSale.CategoryID != f.categoryID {
		t.Errorf("category_id = %q, want %q", onSale.CategoryID, f.categoryID)
	}
	if onSale.PriceCents == nil || *onSale.PriceCents != 2300 || onSale.SalePriceCents == nil || *onSale.SalePriceCents != 1800 {
		t.Errorf("prices = %v / %v, want 2300 / 1800", onSale.PriceCents, onSale.SalePriceCents)
	}
	if other := byID[f.itemIDs[3]].Summary(signer); other.Business != nil || other.SalePriceCents != nil {
		t.Errorf("Other's item = %+v, want no business and no sale price", other)
	}
}

// Every place query selects a PlaceSummary: the operator when it has a page,
// none when it is inactive or Other.
func TestPGStore_PlaceSummaries(t *testing.T) {
	db, ctx := vendorTestDB(t)
	f := newVendorFixture(t, db, ctx)
	store := NewPGStore(db)
	otherPlace := newTestUUID(t)
	t.Cleanup(func() { _, _ = db.Exec(ctx, `DELETE FROM directory.places WHERE id = $1`, otherPlace) })
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("exec %q: %v", sql, err)
		}
	}
	exec(`UPDATE directory.places SET kind = 'Farmers market', city = 'Denver', state = 'CO', address = '1 Pearl St',
	        location = ST_Point(-104.98, 39.68)::geography WHERE id = $1`, f.market)
	exec(`INSERT INTO directory.places (id, name, type, operated_by, location) VALUES ($1, 'Vendor test stall', 'shop', $2, ST_Point(-104.98, 39.68)::geography)`,
		otherPlace, OtherBusinessID)

	p, err := store.Place(ctx, f.market, nil, nil)
	if err != nil {
		t.Fatalf("Place: %v", err)
	}
	if p.OperatorID != f.operator || p.OperatorName != "Vendor test operator" || *p.Kind != "Farmers market" ||
		*p.City != "Denver" || *p.Address != "1 Pearl St" || p.Type != "market" {
		t.Errorf("Place = %+v", p)
	}
	if p.DistanceM != nil || len(p.Hours) != 0 || p.SeasonFromMonth != nil {
		t.Errorf("without hours or a point: distance %v, hours %v, season %v", p.DistanceM, p.Hours, p.SeasonFromMonth)
	}

	// Hours by day and then time, the season, and the distance from a point
	// about 1.1 km south.
	exec(`INSERT INTO directory.place_hours (place_id, day, opens, closes) VALUES
	        ($1, 7, '09:00', '13:00'), ($1, 2, '13:00', '18:00'), ($1, 2, '07:30', '11:00')`, f.market)
	exec(`UPDATE directory.places SET season_from_month = 5, season_to_month = 11 WHERE id = $1`, f.market)
	lat, lon := 39.67, -104.98
	p, err = store.Place(ctx, f.market, &lat, &lon)
	if err != nil {
		t.Fatalf("Place with hours: %v", err)
	}
	wantHours := []HoursRow{{2, "07:30", "11:00"}, {2, "13:00", "18:00"}, {7, "09:00", "13:00"}}
	if len(p.Hours) != len(wantHours) {
		t.Fatalf("hours = %+v, want %+v", p.Hours, wantHours)
	}
	for i := range wantHours {
		if p.Hours[i] != wantHours[i] {
			t.Errorf("hours[%d] = %+v, want %+v", i, p.Hours[i], wantHours[i])
		}
	}
	if p.SeasonFromMonth == nil || *p.SeasonFromMonth != 5 || p.SeasonToMonth == nil || *p.SeasonToMonth != 11 {
		t.Errorf("season = %v to %v, want 5 to 11", p.SeasonFromMonth, p.SeasonToMonth)
	}
	if p.DistanceM == nil || *p.DistanceM < 1000 || *p.DistanceM > 1300 {
		t.Errorf("distance = %v, want about 1.1 km", p.DistanceM)
	}

	operated, err := store.BusinessPlaces(ctx, f.operator, nil, nil)
	if err != nil {
		t.Fatalf("BusinessPlaces: %v", err)
	}
	if len(operated) != 2 || operated[0].OperatorID != f.operator || operated[1].OperatorID != f.operator {
		t.Errorf("BusinessPlaces = %+v, want the cafe and the market, operated by the operator", operated)
	}

	sellsAt, err := store.BusinessSellsAt(ctx, f.rowVendor, nil, nil)
	if err != nil {
		t.Fatalf("BusinessSellsAt: %v", err)
	}
	if len(sellsAt) != 1 || sellsAt[0].ID != f.market || sellsAt[0].OperatorID != f.operator ||
		*sellsAt[0].Schedule != "Sundays" || *sellsAt[0].Note != "Booth 4" || *sellsAt[0].Kind != "Farmers market" {
		t.Errorf("BusinessSellsAt = %+v", sellsAt)
	}

	nearby, err := store.NearbyPlaces(ctx, 39.68, -104.98, 50)
	if err != nil {
		t.Fatalf("NearbyPlaces: %v", err)
	}
	found := map[string]NearbyPlaceRow{}
	for _, n := range nearby {
		found[n.ID] = n
	}
	if n, ok := found[f.market]; !ok || n.OperatorID != f.operator || n.DistanceM != 0 {
		t.Errorf("nearby market = %+v (found %v), want its operator at 0 m", n, ok)
	}
	if n, ok := found[otherPlace]; !ok || n.OperatorID != "" {
		t.Errorf("nearby place run by Other = %+v (found %v), want no operator", n, ok)
	}

	other, err := store.Place(ctx, otherPlace, nil, nil)
	if err != nil || other.OperatorID != "" || other.Operator() != "" {
		t.Errorf("place run by Other: %+v, %v; want no operator", other, err)
	}
	exec(`UPDATE directory.businesses SET is_active = false WHERE id = $1`, f.operator)
	hidden, err := store.Place(ctx, f.market, nil, nil)
	if err != nil || hidden.OperatorID != "" || hidden.OperatorName != "" {
		t.Errorf("place with an inactive operator: %+v, %v; want no operator", hidden, err)
	}
}
