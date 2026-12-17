package handler

// Database test for the Summaries that favorites and follows return. It needs
// a Postgres with every service's migrations applied (cove-catalog,
// cove-directory and cove-user) and skips unless
// COVE_USER_MIGRATED_TEST_DATABASE_URL is set. Unlike follows_db_test.go it
// drops nothing: it adds its own rows under fresh IDs and removes them
// afterwards.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func newTestUUID(t *testing.T) string {
	t.Helper()
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	h := hex.EncodeToString(b)
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

func TestFavoritesAndFollows_Postgres(t *testing.T) {
	dsn := os.Getenv("COVE_USER_MIGRATED_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("COVE_USER_MIGRATED_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(db.Close)

	var (
		uid                    = "summaries-test-" + newTestUUID(t)
		roaster, closed        = newTestUUID(t), newTestUUID(t)
		cafe, shop             = newTestUUID(t), newTestUUID(t)
		beans, mug, categoryID = newTestUUID(t), newTestUUID(t), newTestUUID(t)
		signalID               = newTestUUID(t)
		businesses             = []string{roaster, closed}
		places                 = []string{cafe, shop}
		items                  = []string{beans, mug}
		categoryPath           = "summaries_test_" + strings.ReplaceAll(categoryID, "-", "")
		earlier, later         = time.Now().Add(-time.Hour), time.Now()
	)
	t.Cleanup(func() {
		_, _ = db.Exec(ctx, `DELETE FROM profile.users WHERE auth_uid = $1`, uid)
		_, _ = db.Exec(ctx, `DELETE FROM catalog.items WHERE id = ANY($1::uuid[])`, items)
		_, _ = db.Exec(ctx, `DELETE FROM catalog.entity_signals WHERE signal_id = $1`, signalID)
		_, _ = db.Exec(ctx, `DELETE FROM catalog.signals WHERE id = $1`, signalID)
		_, _ = db.Exec(ctx, `DELETE FROM catalog.media WHERE business_id = ANY($1::uuid[]) OR item_id = ANY($2::uuid[])`, businesses, items)
		_, _ = db.Exec(ctx, `DELETE FROM catalog.categories WHERE id = $1`, categoryID)
		_, _ = db.Exec(ctx, `DELETE FROM directory.places WHERE id = ANY($1::uuid[])`, places)
		_, _ = db.Exec(ctx, `DELETE FROM directory.businesses WHERE id = ANY($1::uuid[])`, businesses)
	})
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("exec %q: %v", sql, err)
		}
	}

	exec(`INSERT INTO directory.businesses (id, name, type, kind, tier) VALUES ($1, 'Summaries Roaster', 'organization', 'Roaster', 'verified_business')`, roaster)
	exec(`INSERT INTO directory.businesses (id, name, is_active) VALUES ($1, 'Summaries Closed', false)`, closed)
	exec(`INSERT INTO directory.places (id, name, type, operated_by, location) VALUES
	        ($1, 'Summaries Cafe', 'cafe', $3, ST_Point(-104.99, 39.74)::geography), ($2, 'Summaries Shop', 'shop', $4, ST_Point(-104.99, 39.74)::geography)`, cafe, shop, roaster, closed)
	exec(`INSERT INTO catalog.categories (id, name, path) VALUES ($1, 'Summaries test', $2::ltree)`, categoryID, categoryPath)
	exec(`INSERT INTO catalog.items (id, business_id, category_id, name, price_cents) VALUES ($1, $2, $3, 'Summaries beans', 2000)`, beans, roaster, categoryID)
	exec(`INSERT INTO catalog.items (id, business_id, category_id, name, is_active) VALUES ($1, $2, $3, 'Summaries mug', false)`, mug, closed, categoryID)
	exec(`INSERT INTO catalog.media (item_id, media_key, role, width, height) VALUES ($1, 'items/beans.jpg', 'primary', 800, 600)`, beans)
	exec(`INSERT INTO catalog.media (business_id, media_key, role, width, height) VALUES ($1, 'logos/roaster.png', 'logo', 256, 256)`, roaster)
	exec(`INSERT INTO catalog.signals (id, code, name, verification_method) VALUES ($1, $2, 'Summaries signal', 'manual_review')`, signalID, "test_"+signalID)
	exec(`INSERT INTO catalog.entity_signals (signal_id, business_id, status) VALUES ($1, $2, 'verified')`, signalID, roaster)

	exec(`INSERT INTO profile.users (auth_uid, username) VALUES ($1, $1)`, uid)
	exec(`INSERT INTO profile.favorites (user_id, item_id, created_at)
	      SELECT id, $2::uuid, $4::timestamptz FROM profile.users WHERE auth_uid = $1
	      UNION ALL SELECT id, $3::uuid, $5::timestamptz FROM profile.users WHERE auth_uid = $1`, uid, beans, mug, later, earlier)
	exec(`INSERT INTO profile.follows (user_id, business_id, created_at)
	      SELECT id, $2::uuid, $4::timestamptz FROM profile.users WHERE auth_uid = $1
	      UNION ALL SELECT id, $3::uuid, $5::timestamptz FROM profile.users WHERE auth_uid = $1`, uid, roaster, closed, later, earlier)
	exec(`INSERT INTO profile.follows (user_id, place_id, created_at)
	      SELECT id, $2::uuid, $4::timestamptz FROM profile.users WHERE auth_uid = $1
	      UNION ALL SELECT id, $3::uuid, $5::timestamptz FROM profile.users WHERE auth_uid = $1`, uid, cafe, shop, later, earlier)

	deps := &Deps{DB: NewStore(db), Signer: fakeSigner{}}
	get := func(path string, h http.HandlerFunc, v any) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("X-Cove-Uid", uid)
		rr := httptest.NewRecorder()
		h(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("GET %s: %d %s", path, rr.Code, rr.Body)
		}
		if err := json.Unmarshal(rr.Body.Bytes(), v); err != nil {
			t.Fatal(err)
		}
	}

	// Favorites: newest first, the deactivated mug still listed without its
	// inactive maker.
	var favs struct {
		Favorites []favoriteItem `json:"favorites"`
		Total     int            `json:"total"`
	}
	get("/users/me/favorites", deps.GetFavoritesHandler, &favs)
	if favs.Total != 2 || len(favs.Favorites) != 2 {
		t.Fatalf("favorites = %+v, want beans and the mug", favs)
	}
	b, m := favs.Favorites[0], favs.Favorites[1]
	if b.ID != beans || b.Name != "Summaries beans" || b.CategoryID != categoryID || b.PriceCents == nil || *b.PriceCents != 2000 ||
		b.Business == nil || b.Business.ID != roaster || b.Image == nil || b.Image.Width != 800 {
		t.Errorf("beans = %+v", b)
	}
	if m.ID != mug || m.Business != nil || m.Image != nil {
		t.Errorf("mug = %+v, want no maker (inactive) and no image", m)
	}

	// Follows: both lists newest first; inactive ones still listed, and the
	// shop's inactive operator hidden.
	var follows followsResponse
	get("/users/me/follows", deps.GetFollowsHandler, &follows)
	if len(follows.Businesses) != 2 || len(follows.Places) != 2 {
		t.Fatalf("follows = %+v, want 2 businesses and 2 places", follows)
	}
	r, c := follows.Businesses[0], follows.Businesses[1]
	if r.ID != roaster || r.Type != "organization" || r.Kind == nil || *r.Kind != "Roaster" || r.Tier != "verified_business" ||
		r.Logo == nil || r.Logo.Thumb != "signed/logos/roaster.png/thumb" || len(r.Signals) != 1 || r.Signals[0].Name != "Summaries signal" {
		t.Errorf("roaster = %+v", r)
	}
	if c.ID != closed || len(c.Signals) != 0 {
		t.Errorf("closed = %+v", c)
	}
	cf, sh := follows.Places[0], follows.Places[1]
	if cf.ID != cafe || cf.Type != "cafe" || cf.OperatedBy == nil || cf.OperatedBy.ID != roaster || len(cf.Signals) != 1 {
		t.Errorf("cafe = %+v, want the roaster as operator with its signal", cf)
	}
	if sh.ID != shop || sh.OperatedBy != nil || len(sh.Signals) != 0 {
		t.Errorf("shop = %+v, want its inactive operator hidden", sh)
	}
}
