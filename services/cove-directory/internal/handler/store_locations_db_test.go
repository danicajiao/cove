package handler

// Database test for PGStore.OtherLocations. It reuses the vendor fixture (an
// operator running a market and a café), so it needs the same Postgres and
// skips the same way.

import (
	"testing"
)

func TestPGStore_OtherLocations(t *testing.T) {
	db, ctx := vendorTestDB(t)
	f := newVendorFixture(t, db, ctx)
	store := NewPGStore(db)

	// The operator also runs a shop near the point, a closed shop and an
	// online store; another business runs a place next door.
	near, closed, online, neighbor := newTestUUID(t), newTestUUID(t), newTestUUID(t), newTestUUID(t)
	t.Cleanup(func() {
		_, _ = db.Exec(ctx, `DELETE FROM directory.places WHERE id = ANY($1::uuid[])`,
			[]string{near, closed, online, neighbor})
	})
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`UPDATE directory.places SET location = ST_Point(-104.98, 39.70)::geography WHERE id = $1`, []any{f.cafe}},
		{`UPDATE directory.places SET location = ST_Point(-104.98, 39.75)::geography WHERE id = $1`, []any{f.market}},
		{`INSERT INTO directory.places (id, name, type, operated_by, location, city, state) VALUES
		    ($1, 'Vendor test shop', 'shop', $2, ST_Point(-104.98, 39.60)::geography, 'Englewood', 'CO')`, []any{near, f.operator}},
		{`INSERT INTO directory.places (id, name, type, operated_by, location, is_active) VALUES
		    ($1, 'Vendor test closed', 'shop', $2, ST_Point(-104.98, 39.59)::geography, false)`, []any{closed, f.operator}},
		{`INSERT INTO directory.places (id, name, type, operated_by) VALUES ($1, 'Vendor test online', 'online', $2)`,
			[]any{online, f.operator}},
		{`INSERT INTO directory.places (id, name, type, operated_by, location) VALUES
		    ($1, 'Vendor test neighbor', 'cafe', $2, ST_Point(-104.98, 39.59)::geography)`, []any{neighbor, f.rowVendor}},
	} {
		if _, err := db.Exec(ctx, q.sql, q.args...); err != nil {
			t.Fatalf("exec %q: %v", q.sql, err)
		}
	}

	ids := func(rows []LocationRow) []string {
		out := make([]string, len(rows))
		for i, r := range rows {
			out[i] = r.ID
		}
		return out
	}
	same := func(a, b []string) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	}

	// From the café, with a point just south of the shop: the nearest first,
	// the online store last, and never the café itself, a closed place or
	// another business's place.
	lat, lon := 39.59, -104.98
	rows, err := store.OtherLocations(ctx, f.cafe, f.operator, &lat, &lon)
	if err != nil {
		t.Fatalf("OtherLocations: %v", err)
	}
	if got, want := ids(rows), []string{near, f.market, online}; !same(got, want) {
		t.Fatalf("with a location = %v, want %v (shop, market, online)", got, want)
	}
	if d := rows[0].DistanceM; d == nil || *d < 1000 || *d > 1300 {
		t.Errorf("shop distance = %v, want about 1.1 km", d)
	}
	if rows[2].DistanceM != nil {
		t.Errorf("online store distance = %v, want none", *rows[2].DistanceM)
	}
	shop := rows[0]
	if shop.Name != "Vendor test shop" || shop.Type != "shop" || shop.City == nil || *shop.City != "Englewood" ||
		shop.OperatorID != f.operator || shop.OperatorName != "Vendor test operator" {
		t.Errorf("shop = %+v", shop.PlaceRow)
	}

	// Without a location: by name, no distances.
	rows, err = store.OtherLocations(ctx, f.cafe, f.operator, nil, nil)
	if err != nil {
		t.Fatalf("OtherLocations: %v", err)
	}
	if got, want := ids(rows), []string{f.market, online, near}; !same(got, want) {
		t.Errorf("without a location = %v, want %v (by name)", got, want)
	}
	for _, r := range rows {
		if r.DistanceM != nil {
			t.Errorf("%s: distance = %v without a location", r.Name, *r.DistanceM)
		}
	}

	// A business that runs only one place has no other locations.
	rows, err = store.OtherLocations(ctx, neighbor, f.rowVendor, nil, nil)
	if err != nil || len(rows) != 0 {
		t.Errorf("only location: %v, %v; want none", ids(rows), err)
	}
}
