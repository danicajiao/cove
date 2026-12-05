package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TestBusinessFollows_Postgres runs the profile migrations against stand-in
// directory and catalog tables, renames directory.producers the way
// cove-directory 000005 does, then checks that 000004_business_follows keeps
// existing follows in both directions and that the follow handlers work
// against the renamed schema.
//
// It needs a disposable Postgres database and is skipped unless
// COVE_USER_TEST_DATABASE_URL is set. It creates and drops the profile,
// catalog and directory schemas, so never point it at a real database. The
// cleanup package's Postgres test uses the same schemas: run with -p 1.
func TestBusinessFollows_Postgres(t *testing.T) {
	url := os.Getenv("COVE_USER_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("COVE_USER_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer pool.Close()

	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%v\n%s", err, sql)
		}
	}
	migrate := func(name string) {
		t.Helper()
		b, err := os.ReadFile(filepath.Join("..", "..", "migrations", name))
		if err != nil {
			t.Fatal(err)
		}
		exec(string(b))
	}
	count := func(sql string, args ...any) int {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
			t.Fatalf("%v\n%s", err, sql)
		}
		return n
	}
	columns := func() string {
		t.Helper()
		var s string
		if err := pool.QueryRow(ctx, `
			SELECT string_agg(column_name, ',' ORDER BY column_name)
			FROM information_schema.columns
			WHERE table_schema = 'profile' AND table_name = 'follows'`).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	constraints := func() string {
		t.Helper()
		var s string
		if err := pool.QueryRow(ctx, `
			SELECT string_agg(conname || '=' || pg_get_constraintdef(oid), '; ' ORDER BY conname)
			FROM pg_constraint WHERE conrelid = 'profile.follows'::regclass`).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}

	const (
		roaster = "b1000001-0000-0000-0000-000000000001"
		bakery  = "b1000001-0000-0000-0000-000000000002"
		cafe    = "a1000001-0000-0000-0000-000000000001"
		missing = "b1000001-0000-0000-0000-0000000000ff"
	)

	// Stand-ins for the tables other services own, as they were before
	// cove-directory 000005.
	exec(`DO $$ BEGIN CREATE ROLE cove_user; EXCEPTION WHEN duplicate_object THEN NULL; END $$`)
	exec(`DROP SCHEMA IF EXISTS profile, catalog, directory CASCADE`)
	exec(`CREATE SCHEMA catalog; CREATE SCHEMA directory;
	      CREATE TABLE catalog.categories (id uuid PRIMARY KEY DEFAULT gen_random_uuid());
	      CREATE TABLE catalog.items      (id uuid PRIMARY KEY DEFAULT gen_random_uuid());
	      CREATE TABLE directory.producers (id uuid PRIMARY KEY, name text NOT NULL);
	      CREATE TABLE directory.places    (id uuid PRIMARY KEY, name text NOT NULL);`)
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DROP SCHEMA IF EXISTS profile, catalog, directory CASCADE`) })
	exec(`INSERT INTO directory.producers VALUES ($1, 'Kona Roasters'), ($2, 'Rise Bakery')`, roaster, bakery)
	exec(`INSERT INTO directory.places VALUES ($1, 'Corner Cafe')`, cafe)

	for _, m := range []string{"000001_profile_schema.up.sql", "000002_guest_profiles.up.sql", "000003_guest_last_seen.up.sql"} {
		migrate(m)
	}

	// Existing follows: one producer and one place for "ana", one producer for "ben".
	exec(`INSERT INTO profile.users (auth_uid, username) VALUES ('uid-ana', 'ana'), ('uid-ben', 'ben')`)
	exec(`INSERT INTO profile.follows (user_id, producer_id)
	      SELECT id, $1::uuid FROM profile.users WHERE auth_uid = 'uid-ana'`, roaster)
	exec(`INSERT INTO profile.follows (user_id, place_id)
	      SELECT id, $1::uuid FROM profile.users WHERE auth_uid = 'uid-ana'`, cafe)
	exec(`INSERT INTO profile.follows (user_id, producer_id)
	      SELECT id, $1::uuid FROM profile.users WHERE auth_uid = 'uid-ben'`, bakery)

	// cove-directory 000005: rename the table and add the fallback business.
	exec(`ALTER TABLE directory.producers RENAME TO businesses;
	      ALTER TABLE directory.businesses RENAME CONSTRAINT producers_pkey TO businesses_pkey;`)
	exec(`INSERT INTO directory.businesses VALUES ($1, 'Other')`, otherBusinessID)

	migrate("000004_business_follows.up.sql")

	if got := columns(); got != "business_id,created_at,place_id,user_id" {
		t.Fatalf("follows columns after up = %s", got)
	}
	if got := constraints(); !strings.Contains(got, "follows_business_id_fkey=FOREIGN KEY (business_id) REFERENCES directory.businesses(id) ON DELETE CASCADE") ||
		!strings.Contains(got, "follows_one_target_check=CHECK ((num_nonnulls(business_id, place_id) = 1))") ||
		strings.Contains(got, "producer") {
		t.Fatalf("follows constraints after up = %s", got)
	}
	if n := count(`SELECT count(*) FROM profile.follows WHERE business_id IN ($1, $2)`, roaster, bakery); n != 2 {
		t.Fatalf("%d business follows survived the up migration, want 2", n)
	}
	if n := count(`SELECT count(*) FROM profile.follows WHERE place_id = $1`, cafe); n != 1 {
		t.Fatalf("%d place follows survived the up migration, want 1", n)
	}
	// The exclusive arc still holds.
	if _, err := pool.Exec(ctx, `INSERT INTO profile.follows (user_id, business_id, place_id)
		SELECT id, $1::uuid, $2::uuid FROM profile.users WHERE auth_uid = 'uid-ana'`, roaster, cafe); err == nil {
		t.Fatal("a follow with both business_id and place_id was accepted")
	}

	// The handlers against the migrated schema.
	deps := &Deps{DB: NewStore(pool)}
	call := func(method, path, entityID, body string) (int, string) {
		t.Helper()
		if path == "" {
			path = "/users/me/follows/" + entityID
		}
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("X-Cove-Uid", "uid-ben")
		rr := httptest.NewRecorder()
		switch method {
		case http.MethodGet:
			deps.GetFollowsHandler(rr, req)
		case http.MethodPost:
			deps.AddFollowHandler(rr, req)
		case http.MethodDelete:
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("entityId", entityID)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
			deps.RemoveFollowHandler(rr, req)
		}
		return rr.Code, rr.Body.String()
	}

	if code, body := call(http.MethodPost, "/users/me/follows", "", `{"business_id":"`+roaster+`"}`); code != http.StatusNoContent {
		t.Fatalf("follow business: %d %s", code, body)
	}
	if code, _ := call(http.MethodPost, "/users/me/follows", "", `{"business_id":"`+roaster+`"}`); code != http.StatusConflict {
		t.Fatalf("follow business twice: %d, want 409", code)
	}
	if code, body := call(http.MethodPost, "/users/me/follows", "", `{"business_id":"`+otherBusinessID+`"}`); code != http.StatusNotFound {
		t.Fatalf("follow Other: %d %s, want 404", code, body)
	}
	if code, body := call(http.MethodPost, "/users/me/follows", "", `{"business_id":"`+missing+`"}`); code != http.StatusNotFound ||
		!strings.Contains(body, "business not found") {
		t.Fatalf("follow missing business: %d %s, want 404", code, body)
	}
	if code, body := call(http.MethodPost, "/users/me/follows", "", `{"place_id":"`+cafe+`"}`); code != http.StatusNoContent {
		t.Fatalf("follow place: %d %s", code, body)
	}

	code, body := call(http.MethodGet, "/users/me/follows", "", "")
	if code != http.StatusOK {
		t.Fatalf("list follows: %d %s", code, body)
	}
	var list followsResponse
	if err := json.Unmarshal([]byte(body), &list); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range list.Follows {
		got[f.EntityID] = f.EntityType + ":" + f.EntityName
	}
	want := map[string]string{roaster: "business:Kona Roasters", bakery: "business:Rise Bakery", cafe: "place:Corner Cafe"}
	if len(got) != len(want) || len(list.Follows) != len(want) {
		t.Fatalf("follows = %+v, want %v", list.Follows, want)
	}
	for id, w := range want {
		if got[id] != w {
			t.Errorf("follow %s = %q, want %q", id, got[id], w)
		}
	}

	if code, body := call(http.MethodDelete, "", roaster, ""); code != http.StatusNoContent {
		t.Fatalf("unfollow business: %d %s", code, body)
	}
	if code, body := call(http.MethodDelete, "", cafe, ""); code != http.StatusNoContent {
		t.Fatalf("unfollow place: %d %s", code, body)
	}
	if code, _ := call(http.MethodDelete, "", roaster, ""); code != http.StatusNotFound {
		t.Fatalf("unfollow business twice: %d, want 404", code)
	}

	// Down keeps every follow and restores the old names; up again is clean.
	before := count(`SELECT count(*) FROM profile.follows`)
	migrate("000004_business_follows.down.sql")
	if got := columns(); got != "created_at,place_id,producer_id,user_id" {
		t.Fatalf("follows columns after down = %s", got)
	}
	if got := constraints(); !strings.Contains(got, "follows_producer_id_fkey=") || !strings.Contains(got, "follows_check=") {
		t.Fatalf("follows constraints after down = %s", got)
	}
	if n := count(`SELECT count(*) FROM profile.follows`); n != before {
		t.Fatalf("%d follows after down, want %d", n, before)
	}
	migrate("000004_business_follows.up.sql")
	if n := count(`SELECT count(*) FROM profile.follows`); n != before {
		t.Fatalf("%d follows after up again, want %d", n, before)
	}

	for _, m := range []string{
		"000004_business_follows.down.sql", "000003_guest_last_seen.down.sql",
		"000002_guest_profiles.down.sql", "000001_profile_schema.down.sql",
	} {
		migrate(m)
	}
	if c := count(`SELECT count(*) FROM information_schema.schemata WHERE schema_name = 'profile'`); c != 0 {
		t.Errorf("profile schema still exists after the down migrations")
	}
}
