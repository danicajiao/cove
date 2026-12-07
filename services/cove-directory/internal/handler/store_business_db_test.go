package handler

// Database tests for the business queries: PGStore.Business and
// PGStore.FeaturedBusinesses, which select entity.BusinessColumns. They reuse
// the vendor fixture, so they need the same Postgres and skip the same way.

import (
	"errors"
	"testing"
)

func TestPGStore_Business(t *testing.T) {
	db, ctx := vendorTestDB(t)
	f := newVendorFixture(t, db, ctx)
	store := NewPGStore(db)

	if _, err := db.Exec(ctx, `UPDATE directory.businesses
	        SET type = 'individual', kind = 'Farm', city = 'Denver', state = 'CO',
	            description = 'Vegetables', website_url = 'https://zeal.example'
	        WHERE id = $1`, f.rowVendor); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO catalog.media (business_id, media_key, role, width, height)
	        VALUES ($1, 'covers/zeal.jpg', 'cover', 1600, 900)`, f.rowVendor); err != nil {
		t.Fatal(err)
	}

	b, err := store.Business(ctx, f.rowVendor)
	if err != nil {
		t.Fatalf("Business: %v", err)
	}
	if b.ID != f.rowVendor || b.Name != "Vendor test Zeal" || b.Type != "individual" || !b.Active ||
		b.Kind == nil || *b.Kind != "Farm" || b.City == nil || *b.City != "Denver" || b.Description == nil ||
		b.WebsiteURL == nil || *b.WebsiteURL != "https://zeal.example" {
		t.Errorf("business = %+v", b)
	}
	if b.LogoKey == nil || *b.LogoKey != "logos/zeal.png" || b.LogoWidth != 256 ||
		b.CoverKey == nil || *b.CoverKey != "covers/zeal.jpg" || b.CoverHeight != 900 {
		t.Errorf("business media = %+v", b.BusinessRow)
	}

	// Inactive businesses and Other have no page.
	for _, id := range []string{f.inactive, OtherBusinessID} {
		if _, err := store.Business(ctx, id); !errors.Is(err, ErrNotFound) {
			t.Errorf("Business(%s) err = %v, want ErrNotFound", id, err)
		}
	}
}

func TestPGStore_FeaturedBusinesses(t *testing.T) {
	db, ctx := vendorTestDB(t)
	f := newVendorFixture(t, db, ctx)

	// Give the inactive business and Other the fixture's signal too: neither
	// may be featured. The fixture's cleanup removes these rows.
	for _, id := range []string{f.inactive, OtherBusinessID} {
		if _, err := db.Exec(ctx, `INSERT INTO catalog.entity_signals (signal_id, business_id, status) VALUES ($1, $2, 'verified')`,
			f.signalID, id); err != nil {
			t.Fatal(err)
		}
	}

	rows, err := NewPGStore(db).FeaturedBusinesses(ctx, nil, nil, maxListLimit)
	if err != nil {
		t.Fatalf("FeaturedBusinesses: %v", err)
	}
	byID := map[string]FeaturedBusinessRow{}
	for _, r := range rows {
		byID[r.ID] = r
	}
	zeal, ok := byID[f.rowVendor]
	if !ok {
		t.Fatalf("featured = %+v, want the row vendor, which has a signal", rows)
	}
	if !zeal.Active || zeal.LogoKey == nil || zeal.LogoWidth != 256 || zeal.DistanceM != nil {
		t.Errorf("zeal = %+v, want its logo and no distance without a location", zeal)
	}
	for id, why := range map[string]string{
		f.inactive: "inactive", OtherBusinessID: "Other", f.itemMaker: "without a signal",
	} {
		if _, ok := byID[id]; ok {
			t.Errorf("featured includes the business %s", why)
		}
	}
}
