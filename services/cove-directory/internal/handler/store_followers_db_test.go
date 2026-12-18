package handler

// Database test for the follower counts on PGStore.Business and PGStore.Place
// (danicajiao/cove#607). It reuses the vendor fixture, so it needs the same
// Postgres (with the cove-user migrations too, for profile.follows) and skips
// the same way.

import "testing"

func TestPGStore_FollowerCounts(t *testing.T) {
	db, ctx := vendorTestDB(t)
	f := newVendorFixture(t, db, ctx)
	store := NewPGStore(db)

	users := []string{newTestUUID(t), newTestUUID(t)}
	// Deleting the users deletes their follows.
	t.Cleanup(func() {
		_, _ = db.Exec(ctx, `DELETE FROM profile.users WHERE id = ANY($1::uuid[])`, users)
	})
	for _, id := range users {
		if _, err := db.Exec(ctx, `INSERT INTO profile.users (id, auth_uid) VALUES ($1, $2)`, id, "follow-test-"+id); err != nil {
			t.Fatal(err)
		}
	}
	// Both follow the row vendor; one follows the market, which the
	// operator runs. Nobody follows the operator itself or the cafe.
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO profile.follows (user_id, business_id) VALUES ($1, $3), ($2, $3)`, []any{users[0], users[1], f.rowVendor}},
		{`INSERT INTO profile.follows (user_id, place_id) VALUES ($1, $2)`, []any{users[0], f.market}},
	} {
		if _, err := db.Exec(ctx, q.sql, q.args...); err != nil {
			t.Fatalf("exec %q: %v", q.sql, err)
		}
	}

	for id, want := range map[string]int{
		f.rowVendor: 2,
		// A place's followers don't count toward the business that runs it.
		f.operator: 0,
	} {
		b, err := store.Business(ctx, id)
		if err != nil {
			t.Fatalf("Business(%s): %v", id, err)
		}
		if b.FollowerCount != want {
			t.Errorf("Business(%s).FollowerCount = %d, want %d", b.Name, b.FollowerCount, want)
		}
	}
	for id, want := range map[string]int{f.market: 1, f.cafe: 0} {
		p, err := store.Place(ctx, id, nil, nil)
		if err != nil {
			t.Fatalf("Place(%s): %v", id, err)
		}
		if p.FollowerCount != want {
			t.Errorf("Place(%s).FollowerCount = %d, want %d", p.Name, p.FollowerCount, want)
		}
	}
}
