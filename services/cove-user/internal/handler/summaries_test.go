package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/danicajiao/cove/packages/entity"
)

// fakeSigner signs a variant as "signed/<key>/<name>".
type fakeSigner struct{}

func (fakeSigner) SignVariants(key string, names ...string) map[string]string {
	out := map[string]string{}
	for _, n := range names {
		out[n] = "signed/" + key + "/" + n
	}
	return out
}

// valueRows is a Rows over fixed values. Scan copies each value into the
// matching destination; a nil value leaves the destination at its zero value.
type valueRows struct {
	rows [][]any
	pos  int
}

func (r *valueRows) Next() bool { r.pos++; return r.pos <= len(r.rows) }
func (r *valueRows) Scan(dest ...any) error {
	row := r.rows[r.pos-1]
	if len(row) != len(dest) {
		return fmt.Errorf("valueRows: row has %d values, scan has %d destinations", len(row), len(dest))
	}
	for i, v := range row {
		if v == nil {
			continue
		}
		reflect.ValueOf(dest[i]).Elem().Set(reflect.ValueOf(v))
	}
	return nil
}
func (r *valueRows) Close()     {}
func (r *valueRows) Err() error { return nil }

func i32(v int32) *int32   { return &v }
func str(v string) *string { return &v }

// ── GetFavoritesHandler ───────────────────────────────────────────────────────

func TestGetFavoritesHandler_ItemSummaries(t *testing.T) {
	at := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	var gotSQL string
	deps := &Deps{Signer: fakeSigner{}, DB: &mockStore{
		queryRowFn: func(ctx context.Context, sql string, args ...any) Row {
			if strings.Contains(sql, "FROM profile.users") {
				return userUUIDRow()
			}
			return &intRow{val: 2}
		},
		queryFn: func(ctx context.Context, sql string, args ...any) (Rows, error) {
			gotSQL = sql
			return &valueRows{rows: [][]any{
				// ItemColumns, then favorited_at.
				{"c1", "Mafafas beans", "cat1", i32(2000), i32(1800),
					testBusinessID, "Kona Roasters", true,
					str("images/items/mafafas.jpg"), i32(800), i32(800), str("contain"), at},
				// An item whose maker has no page (inactive): no business.
				{"c2", "Old mug", "cat2", nil, nil,
					testBusinessID, "Closed Co", false,
					nil, nil, nil, nil, at.Add(-time.Hour)},
			}}, nil
		},
	}}

	req := httptest.NewRequest(http.MethodGet, "/users/me/favorites", nil)
	req.Header.Set("X-Cove-Uid", "uid-123")
	rr := httptest.NewRecorder()
	deps.GetFavoritesHandler(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rr.Code, rr.Body)
	}
	if !strings.Contains(gotSQL, "profile.favorites") || !strings.Contains(gotSQL, "item_img") {
		t.Errorf("favorites query doesn't select ItemColumns: %s", gotSQL)
	}
	// Deactivated items stay listed: no ItemListed filter.
	if strings.Contains(gotSQL, entity.ItemListed) {
		t.Errorf("favorites query filters on ItemListed; favorites list every item")
	}

	var body struct {
		Favorites []map[string]any `json:"favorites"`
		Total     int              `json:"total"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Total != 2 || len(body.Favorites) != 2 {
		t.Fatalf("body = %+v, want 2 favorites", body)
	}
	beans, mug := body.Favorites[0], body.Favorites[1]
	if beans["id"] != "c1" || beans["name"] != "Mafafas beans" || beans["category_id"] != "cat1" ||
		beans["price_cents"] != 2000.0 || beans["sale_price_cents"] != 1800.0 || beans["favorited_at"] != "2026-12-01T00:00:00Z" {
		t.Errorf("beans = %v", beans)
	}
	if b, _ := beans["business"].(map[string]any); b == nil || b["id"] != testBusinessID || b["name"] != "Kona Roasters" {
		t.Errorf("beans business = %v", beans["business"])
	}
	if img, _ := beans["image"].(map[string]any); img == nil || img["thumb"] != "signed/images/items/mafafas.jpg/thumb" || img["fit"] != "contain" {
		t.Errorf("beans image = %v", beans["image"])
	}
	for _, absent := range []string{"business", "image", "price_cents", "item_id", "item_name"} {
		if _, ok := mug[absent]; ok {
			t.Errorf("mug has %s, want it omitted", absent)
		}
	}
}

// ── GetFollowsHandler ─────────────────────────────────────────────────────────

func TestGetFollowsHandler_BusinessAndPlaceSummaries(t *testing.T) {
	const operatorID = "b1000001-0000-0000-0000-000000000009"
	at := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	var signalIDs []string
	deps := &Deps{Signer: fakeSigner{}, DB: &mockStore{
		queryRowFn: func(ctx context.Context, sql string, args ...any) Row { return userUUIDRow() },
		queryFn: func(ctx context.Context, sql string, args ...any) (Rows, error) {
			switch {
			case sql == entity.SignalsByBusinessQuery:
				signalIDs = args[0].([]string)
				return &valueRows{rows: [][]any{
					{testBusinessID, "b_corp", "B Corp Certified", nil, nil, 3.0, "verified", nil, nil},
					{operatorID, "fair_trade", "Fair Trade", nil, nil, 2.0, "verified", nil, nil},
				}}, nil
			case strings.Contains(sql, "JOIN directory.businesses b ON b.id = f.business_id"):
				return &valueRows{rows: [][]any{
					// BusinessColumns, then followed_at.
					{testBusinessID, "Kona Roasters", "organization", str("Roaster"), "verified_business",
						str("Denver"), str("CO"), nil, true,
						str("logos/kona.png"), i32(256), i32(256), nil, nil, nil, nil, nil, at},
				}}, nil
			case strings.Contains(sql, "JOIN directory.places pl ON pl.id = f.place_id"):
				return &valueRows{rows: [][]any{
					// PlaceColumns, then followed_at.
					{testPlaceID, "Corner Cafe", "cafe", nil, str("Denver"), str("CO"), nil,
						str(operatorID), str("Corner Co"), nil, nil, nil, nil, at},
					// Its operator has no page, so PlaceJoins returns none.
					{"a1000001-0000-0000-0000-000000000002", "Closed Shop", "shop", nil, nil, nil, nil,
						nil, nil, nil, nil, nil, nil, at.Add(-time.Hour)},
				}}, nil
			}
			return nil, fmt.Errorf("unexpected query: %s", sql)
		},
	}}

	req := httptest.NewRequest(http.MethodGet, "/users/me/follows", nil)
	req.Header.Set("X-Cove-Uid", "uid-123")
	rr := httptest.NewRecorder()
	deps.GetFollowsHandler(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rr.Code, rr.Body)
	}

	// One signals query for the business and the visible operator.
	if strings.Join(signalIDs, ",") != testBusinessID+","+operatorID {
		t.Errorf("signals fetched for %v", signalIDs)
	}

	var body followsResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Businesses) != 1 || len(body.Places) != 2 {
		t.Fatalf("body = %+v, want 1 business and 2 places", body)
	}
	b := body.Businesses[0]
	if b.ID != testBusinessID || b.Type != "organization" || *b.Kind != "Roaster" || b.Tier != "verified_business" ||
		b.Logo == nil || b.Logo.Thumb != "signed/logos/kona.png/thumb" || len(b.Signals) != 1 || !b.FollowedAt.Equal(at) {
		t.Errorf("business = %+v", b)
	}
	p := body.Places[0]
	if p.ID != testPlaceID || p.Type != "cafe" || p.OperatedBy == nil || p.OperatedBy.ID != operatorID ||
		len(p.Signals) != 1 || p.Signals[0].Code != "fair_trade" || !p.FollowedAt.Equal(at) {
		t.Errorf("place = %+v", p)
	}
	if hidden := body.Places[1]; hidden.OperatedBy != nil || len(hidden.Signals) != 0 {
		t.Errorf("place with a hidden operator = %+v", hidden)
	}
}

func TestGetFollowsHandler_EmptyListsAreArrays(t *testing.T) {
	deps := &Deps{Signer: fakeSigner{}, DB: &mockStore{
		queryRowFn: func(ctx context.Context, sql string, args ...any) Row { return userUUIDRow() },
	}}
	req := httptest.NewRequest(http.MethodGet, "/users/me/follows", nil)
	req.Header.Set("X-Cove-Uid", "uid-123")
	rr := httptest.NewRecorder()
	deps.GetFollowsHandler(rr, req)
	if rr.Code != http.StatusOK || strings.TrimSpace(rr.Body.String()) != `{"businesses":[],"places":[]}` {
		t.Errorf("status = %d, body %s", rr.Code, rr.Body)
	}
}
