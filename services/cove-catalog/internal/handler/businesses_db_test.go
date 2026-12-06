package handler

// Database tests for how item signals and discovery trust resolve from
// businesses. They need a Postgres with the cove-directory and cove-catalog
// migrations applied, and skip unless COVE_CATALOG_TEST_DATABASE_URL is set:
//
//	COVE_CATALOG_TEST_DATABASE_URL=postgres://... go test ./internal/handler/
//
// Each test adds its own rows under fresh IDs and removes them afterwards. They
// briefly raise the fallback business Other's trust_score to prove it's
// ignored, so point them at a throwaway database, never a shared one.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sort"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("COVE_CATALOG_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("COVE_CATALOG_TEST_DATABASE_URL not set")
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func randomToken(t *testing.T) string {
	t.Helper()
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(b)
}

func newUUID(t *testing.T) string {
	t.Helper()
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return hex.EncodeToString(b[0:4]) + "-" + hex.EncodeToString(b[4:6]) + "-" +
		hex.EncodeToString(b[6:8]) + "-" + hex.EncodeToString(b[8:10]) + "-" + hex.EncodeToString(b[10:16])
}

// fixture is a maker, a second business, and three places: one run by the
// maker, one by the second business, and one by Other. Each business, Other
// included, has a signal of its own.
type fixture struct {
	token                      string
	maker, operator            string
	makerPlace, operatorPlace  string
	otherPlace                 string
	category                   string
	makerSig, operatorSig      string
	otherSig, itemSig          string
	itemAtMakerPlace           string // made by maker, at the maker's place
	itemAtBothPlaces           string // made by maker, at both places
	itemByOtherAtOtherPlace    string // made by Other, at Other's place
	itemNoMakerAtOperatorPlace string // no maker, at the operator's place
	itemMakerAtOperatorPlace   string // made by maker, at the operator's place only
}

func exec(t *testing.T, db *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := db.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("exec %q: %v", sql, err)
	}
}

func setupFixture(t *testing.T, db *pgxpool.Pool) fixture {
	t.Helper()
	tok := randomToken(t)
	f := fixture{
		token:                      "zq" + tok,
		maker:                      newUUID(t),
		operator:                   newUUID(t),
		makerPlace:                 newUUID(t),
		operatorPlace:              newUUID(t),
		otherPlace:                 newUUID(t),
		category:                   newUUID(t),
		makerSig:                   newUUID(t),
		operatorSig:                newUUID(t),
		otherSig:                   newUUID(t),
		itemSig:                    newUUID(t),
		itemAtMakerPlace:           newUUID(t),
		itemAtBothPlaces:           newUUID(t),
		itemByOtherAtOtherPlace:    newUUID(t),
		itemNoMakerAtOperatorPlace: newUUID(t),
		itemMakerAtOperatorPlace:   newUUID(t),
	}

	var otherTrust float64
	if err := db.QueryRow(context.Background(),
		`SELECT trust_score FROM directory.businesses WHERE id = $1`, OtherBusinessID).Scan(&otherTrust); err != nil {
		t.Fatalf("fallback business Other missing (run cove-directory 000005): %v", err)
	}

	t.Cleanup(func() {
		ctx := context.Background()
		items := []string{f.itemAtMakerPlace, f.itemAtBothPlaces, f.itemByOtherAtOtherPlace,
			f.itemNoMakerAtOperatorPlace, f.itemMakerAtOperatorPlace}
		stmts := []struct {
			sql  string
			args []any
		}{
			{`DELETE FROM catalog.entity_signals WHERE signal_id = ANY($1::uuid[])`,
				[]any{[]string{f.makerSig, f.operatorSig, f.otherSig, f.itemSig}}},
			{`DELETE FROM catalog.availability WHERE item_id = ANY($1::uuid[])`, []any{items}},
			{`DELETE FROM catalog.items WHERE id = ANY($1::uuid[])`, []any{items}},
			{`DELETE FROM catalog.signals WHERE id = ANY($1::uuid[])`,
				[]any{[]string{f.makerSig, f.operatorSig, f.otherSig, f.itemSig}}},
			{`DELETE FROM catalog.categories WHERE id = $1`, []any{f.category}},
			{`DELETE FROM directory.places WHERE id = ANY($1::uuid[])`,
				[]any{[]string{f.makerPlace, f.operatorPlace, f.otherPlace}}},
			{`DELETE FROM directory.businesses WHERE id = ANY($1::uuid[])`,
				[]any{[]string{f.maker, f.operator}}},
			{`UPDATE directory.businesses SET trust_score = $2 WHERE id = $1`,
				[]any{OtherBusinessID, otherTrust}},
		}
		for _, s := range stmts {
			if _, err := db.Exec(ctx, s.sql, s.args...); err != nil {
				t.Errorf("cleanup %q: %v", s.sql, err)
			}
		}
	})

	exec(t, db, `INSERT INTO directory.businesses (id, name, trust_score) VALUES ($1, 'Maker '||$3, 2), ($2, 'Operator '||$3, 1.5)`,
		f.maker, f.operator, f.token)
	// Other gets a high score so any leak into base_trust shows.
	exec(t, db, `UPDATE directory.businesses SET trust_score = 10 WHERE id = $1`, OtherBusinessID)
	exec(t, db, `INSERT INTO directory.places (id, operated_by, name, type) VALUES
	    ($1, $2, 'Maker place', 'cafe'), ($3, $4, 'Operator place', 'cafe'), ($5, $6, 'Other place', 'cafe')`,
		f.makerPlace, f.maker, f.operatorPlace, f.operator, f.otherPlace, OtherBusinessID)
	exec(t, db, `INSERT INTO catalog.categories (id, name, path) VALUES ($1, 'Test', $2::ltree)`,
		f.category, f.token)
	exec(t, db, `INSERT INTO catalog.signals (id, code, name, verification_method, weight) VALUES
	    ($1, $5||'_maker', 'Maker signal', 'manual_review', 3),
	    ($2, $5||'_operator', 'Operator signal', 'manual_review', 2),
	    ($3, $5||'_other', 'Other signal', 'manual_review', 2),
	    ($4, $5||'_item', 'Item signal', 'manual_review', 1)`,
		f.makerSig, f.operatorSig, f.otherSig, f.itemSig, f.token)
	exec(t, db, `INSERT INTO catalog.items (id, business_id, category_id, name) VALUES
	    ($1, $6, $8, $9||' at maker place'),
	    ($2, $6, $8, $9||' at both places'),
	    ($3, $7, $8, $9||' by other'),
	    ($4, NULL, $8, $9||' no maker'),
	    ($5, $6, $8, $9||' maker at operator place')`,
		f.itemAtMakerPlace, f.itemAtBothPlaces, f.itemByOtherAtOtherPlace,
		f.itemNoMakerAtOperatorPlace, f.itemMakerAtOperatorPlace,
		f.maker, OtherBusinessID, f.category, f.token)
	exec(t, db, `INSERT INTO catalog.availability (item_id, place_id) VALUES
	    ($1, $6), ($2, $6), ($2, $7), ($3, $8), ($4, $7), ($5, $7)`,
		f.itemAtMakerPlace, f.itemAtBothPlaces, f.itemByOtherAtOtherPlace,
		f.itemNoMakerAtOperatorPlace, f.itemMakerAtOperatorPlace,
		f.makerPlace, f.operatorPlace, f.otherPlace)
	exec(t, db, `INSERT INTO catalog.entity_signals (signal_id, business_id, item_id, status) VALUES
	    ($1, $5, NULL, 'verified'),
	    ($2, $6, NULL, 'verified'),
	    ($3, $7, NULL, 'verified'),
	    ($4, NULL, $8, 'verified')`,
		f.makerSig, f.operatorSig, f.otherSig, f.itemSig,
		f.maker, f.operator, OtherBusinessID, f.itemAtMakerPlace)
	return f
}

func getJSON(t *testing.T, d *Deps, target string, v any) {
	t.Helper()
	r := chi.NewRouter()
	r.Get("/items/{id}", d.ItemHandler)
	r.Get("/discovery", d.DiscoveryHandler)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s = %d: %s", target, rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), v); err != nil {
		t.Fatalf("decode %s: %v", target, err)
	}
}

func signalNames(t *testing.T, d *Deps, itemID string) []string {
	t.Helper()
	var body struct {
		Business *businessSummary `json:"business"`
		Signals  []Signal         `json:"signals"`
	}
	getJSON(t, d, "/items/"+itemID, &body)
	names := make([]string, 0, len(body.Signals))
	for _, s := range body.Signals {
		names = append(names, s.Name)
	}
	sort.Strings(names)
	return names
}

func equal(a, b []string) bool {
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

func TestItemSignals_ResolveFromBusinesses(t *testing.T) {
	db := testPool(t)
	f := setupFixture(t, db)
	d := &Deps{DB: db}

	cases := []struct {
		name string
		item string
		want []string
	}{
		{"place run by the maker shows the maker's signals once",
			f.itemAtMakerPlace, []string{"Item signal", "Maker signal"}},
		{"place run by another business adds the operator's signals",
			f.itemMakerAtOperatorPlace, []string{"Maker signal", "Operator signal"}},
		{"maker's place and another's: each business once",
			f.itemAtBothPlaces, []string{"Maker signal", "Operator signal"}},
		{"Other contributes no signals as maker or operator",
			f.itemByOtherAtOtherPlace, []string{}},
		{"no maker: only the operator's signals",
			f.itemNoMakerAtOperatorPlace, []string{"Operator signal"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := signalNames(t, d, tc.item); !equal(got, tc.want) {
				t.Errorf("signals = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestItemSignals_SkipsInactiveOperator(t *testing.T) {
	db := testPool(t)
	f := setupFixture(t, db)
	d := &Deps{DB: db}

	exec(t, db, `UPDATE directory.businesses SET is_active = false WHERE id = $1`, f.operator)
	if got, want := signalNames(t, d, f.itemMakerAtOperatorPlace), []string{"Maker signal"}; !equal(got, want) {
		t.Errorf("signals = %v, want %v", got, want)
	}
}

func TestDiscoveryTrust_ResolvesFromBusinesses(t *testing.T) {
	db := testPool(t)
	f := setupFixture(t, db)
	d := &Deps{DB: db}

	var body struct {
		Results []struct {
			ID           string           `json:"id"`
			Business     *businessSummary `json:"business"`
			NearestPlace placeSummary     `json:"nearest_place"`
			BaseTrust    float64          `json:"base_trust"`
		} `json:"results"`
	}
	getJSON(t, d, "/discovery?q="+url.QueryEscape(f.token), &body)

	got := map[string]float64{}
	nearest := map[string]string{}
	for _, r := range body.Results {
		got[r.ID] = r.BaseTrust
		nearest[r.ID] = r.NearestPlace.ID
	}

	cases := []struct {
		name string
		item string
		want float64
	}{
		{"maker runs the place: counted once", f.itemAtMakerPlace, 2},
		{"maker plus another operator", f.itemMakerAtOperatorPlace, 3.5},
		{"no maker: operator only", f.itemNoMakerAtOperatorPlace, 1.5},
		{"Other adds nothing as maker or operator", f.itemByOtherAtOtherPlace, 0},
		// The operator's place ranks first: 2 + 1.5 beats the maker's own 2.
		{"two places: trust of the place shown", f.itemAtBothPlaces, 3.5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bt, ok := got[tc.item]
			if !ok {
				t.Fatalf("item %s missing from discovery results", tc.item)
			}
			if bt != tc.want {
				t.Errorf("base_trust = %v, want %v", bt, tc.want)
			}
		})
	}
	if nearest[f.itemAtBothPlaces] != f.operatorPlace {
		t.Errorf("nearest_place = %s, want the operator's place %s", nearest[f.itemAtBothPlaces], f.operatorPlace)
	}
}

func TestDiscoveryLimit_CapsResults(t *testing.T) {
	db := testPool(t)
	f := setupFixture(t, db)
	d := &Deps{DB: db}

	var all, two struct {
		Results []struct {
			ID string `json:"id"`
		} `json:"results"`
	}
	getJSON(t, d, "/discovery?q="+url.QueryEscape(f.token), &all)
	getJSON(t, d, "/discovery?limit=2&q="+url.QueryEscape(f.token), &two)

	if len(all.Results) <= 2 {
		t.Fatalf("fixture returned %d items without a limit; need more than 2", len(all.Results))
	}
	if len(two.Results) != 2 {
		t.Fatalf("limit=2 returned %d items", len(two.Results))
	}
	// The cap keeps the ranking: the two results are the top two.
	for i := range two.Results {
		if two.Results[i].ID != all.Results[i].ID {
			t.Errorf("result %d = %s, want %s", i, two.Results[i].ID, all.Results[i].ID)
		}
	}
}

func TestOtherMaker_ReturnsNoBusiness(t *testing.T) {
	db := testPool(t)
	f := setupFixture(t, db)
	d := &Deps{DB: db}

	for _, tc := range []struct {
		item    string
		wantBiz bool
	}{
		{f.itemByOtherAtOtherPlace, false},
		{f.itemAtMakerPlace, true},
	} {
		var item struct {
			Business *businessSummary `json:"business"`
		}
		getJSON(t, d, "/items/"+tc.item, &item)
		if (item.Business != nil) != tc.wantBiz {
			t.Errorf("item %s: business = %+v, want present=%v", tc.item, item.Business, tc.wantBiz)
		}
	}

	var disc struct {
		Results []struct {
			ID       string           `json:"id"`
			Business *businessSummary `json:"business"`
		} `json:"results"`
	}
	getJSON(t, d, "/discovery?q="+url.QueryEscape(f.token), &disc)
	seen := false
	for _, r := range disc.Results {
		if r.ID != f.itemByOtherAtOtherPlace {
			continue
		}
		seen = true
		if r.Business != nil {
			t.Errorf("discovery: item made by Other has business %+v, want none", r.Business)
		}
	}
	if !seen {
		t.Errorf("discovery: item made by Other missing from results")
	}
}
