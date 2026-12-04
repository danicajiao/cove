package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	testBusinessID = "b1000001-0000-0000-0000-000000000001"
	testPlaceID    = "a1000001-0000-0000-0000-000000000001"
)

// followStore mocks the follow queries: the user lookup, the duplicate COUNT
// and the INSERT or DELETE. It records the Exec calls.
type followStore struct {
	existing int   // COUNT(*) result
	execErr  error // returned by Exec
	affected int   // rows a DELETE affects
	execSQL  []string
	execArgs [][]any
}

func (f *followStore) store() *mockStore {
	return &mockStore{
		queryRowFn: func(ctx context.Context, sql string, args ...any) Row {
			if strings.Contains(sql, "FROM profile.users") {
				return userUUIDRow()
			}
			return &intRow{val: f.existing}
		},
		execFn: func(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
			f.execSQL = append(f.execSQL, sql)
			f.execArgs = append(f.execArgs, args)
			if f.execErr != nil {
				return pgconn.CommandTag{}, f.execErr
			}
			if strings.HasPrefix(strings.TrimSpace(sql), "DELETE") {
				return pgconn.NewCommandTag(fmt.Sprintf("DELETE %d", f.affected)), nil
			}
			return pgconn.NewCommandTag("INSERT 0 1"), nil
		},
	}
}

func postFollow(t *testing.T, fs *followStore, body string) (*httptest.ResponseRecorder, string) {
	t.Helper()
	deps := &Deps{DB: fs.store()}
	req := httptest.NewRequest(http.MethodPost, "/users/me/follows", strings.NewReader(body))
	req.Header.Set("X-Cove-Uid", "uid-123")
	rr := httptest.NewRecorder()
	deps.AddFollowHandler(rr, req)
	var resp map[string]string
	_ = json.NewDecoder(rr.Body).Decode(&resp)
	return rr, resp["error"]
}

// ── AddFollowHandler ──────────────────────────────────────────────────────────

func TestAddFollowHandler_Business(t *testing.T) {
	fs := &followStore{}
	rr, _ := postFollow(t, fs, `{"business_id":"`+testBusinessID+`"}`)

	if rr.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rr.Code)
	}
	if len(fs.execSQL) != 1 || !strings.Contains(fs.execSQL[0], "(user_id, business_id)") {
		t.Fatalf("expected one INSERT into business_id, got %q", fs.execSQL)
	}
	if got := fs.execArgs[0][1]; got != testBusinessID {
		t.Errorf("inserted business %v, want %s", got, testBusinessID)
	}
}

func TestAddFollowHandler_BusinessIDIsCanonicalized(t *testing.T) {
	fs := &followStore{}
	rr, _ := postFollow(t, fs, `{"business_id":"`+strings.ToUpper(testBusinessID)+`"}`)

	if rr.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rr.Code)
	}
	if got := fs.execArgs[0][1]; got != testBusinessID {
		t.Errorf("inserted business %v, want %s", got, testBusinessID)
	}
}

func TestAddFollowHandler_Place(t *testing.T) {
	fs := &followStore{}
	rr, _ := postFollow(t, fs, `{"place_id":"`+testPlaceID+`"}`)

	if rr.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rr.Code)
	}
	if len(fs.execSQL) != 1 || !strings.Contains(fs.execSQL[0], "(user_id, place_id)") {
		t.Fatalf("expected one INSERT into place_id, got %q", fs.execSQL)
	}
}

func TestAddFollowHandler_OtherBusinessIsNotFound(t *testing.T) {
	for _, id := range []string{otherBusinessID, strings.ToUpper(otherBusinessID)} {
		fs := &followStore{}
		rr, msg := postFollow(t, fs, `{"business_id":"`+id+`"}`)

		if rr.Code != http.StatusNotFound {
			t.Errorf("%s: expected 404, got %d", id, rr.Code)
		}
		if msg != "business not found" {
			t.Errorf("%s: unexpected error %q", id, msg)
		}
		if len(fs.execSQL) != 0 {
			t.Errorf("%s: expected no INSERT, got %q", id, fs.execSQL)
		}
	}
}

func TestAddFollowHandler_MissingTargetIsNotFound(t *testing.T) {
	fkErr := &pgconn.PgError{Code: "23503", ConstraintName: "follows_business_id_fkey"}
	tests := []struct {
		body, want string
	}{
		{`{"business_id":"` + testBusinessID + `"}`, "business not found"},
		{`{"place_id":"` + testPlaceID + `"}`, "place not found"},
	}
	for _, tt := range tests {
		rr, msg := postFollow(t, &followStore{execErr: fkErr}, tt.body)
		if rr.Code != http.StatusNotFound {
			t.Errorf("%s: expected 404, got %d", tt.body, rr.Code)
		}
		if msg != tt.want {
			t.Errorf("%s: error %q, want %q", tt.body, msg, tt.want)
		}
	}
}

func TestAddFollowHandler_AlreadyFollowing(t *testing.T) {
	fs := &followStore{existing: 1}
	rr, _ := postFollow(t, fs, `{"business_id":"`+testBusinessID+`"}`)

	if rr.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", rr.Code)
	}
	if len(fs.execSQL) != 0 {
		t.Errorf("expected no INSERT, got %q", fs.execSQL)
	}
}

func TestAddFollowHandler_BadRequests(t *testing.T) {
	tests := []struct {
		name, body, want string
	}{
		{"neither", `{}`, "exactly one of business_id or place_id must be provided"},
		{"both", `{"business_id":"` + testBusinessID + `","place_id":"` + testPlaceID + `"}`,
			"exactly one of business_id or place_id must be provided"},
		{"old producer_id field", `{"producer_id":"` + testBusinessID + `"}`,
			"exactly one of business_id or place_id must be provided"},
		{"malformed business_id", `{"business_id":"not-a-uuid"}`, "invalid business_id"},
		{"malformed place_id", `{"place_id":"not-a-uuid"}`, "invalid place_id"},
		{"bad json", `{`, "invalid request body"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fs := &followStore{}
			rr, msg := postFollow(t, fs, tt.body)
			if rr.Code != http.StatusBadRequest {
				t.Errorf("expected 400, got %d", rr.Code)
			}
			if msg != tt.want {
				t.Errorf("error %q, want %q", msg, tt.want)
			}
			if len(fs.execSQL) != 0 {
				t.Errorf("expected no INSERT, got %q", fs.execSQL)
			}
		})
	}
}

// ── RemoveFollowHandler ───────────────────────────────────────────────────────

func deleteFollow(fs *followStore, entityID string) *httptest.ResponseRecorder {
	deps := &Deps{DB: fs.store()}
	req := httptest.NewRequest(http.MethodDelete, "/users/me/follows/"+entityID, nil)
	req.Header.Set("X-Cove-Uid", "uid-123")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("entityId", entityID)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rr := httptest.NewRecorder()
	deps.RemoveFollowHandler(rr, req)
	return rr
}

func TestRemoveFollowHandler_Business(t *testing.T) {
	fs := &followStore{affected: 1}
	rr := deleteFollow(fs, testBusinessID)

	if rr.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rr.Code)
	}
	if len(fs.execSQL) != 1 || !strings.Contains(fs.execSQL[0], "business_id = $2") {
		t.Fatalf("expected one DELETE matching business_id, got %q", fs.execSQL)
	}
	if got := fs.execArgs[0][1]; got != testBusinessID {
		t.Errorf("deleted entity %v, want %s", got, testBusinessID)
	}
}

func TestRemoveFollowHandler_Place(t *testing.T) {
	fs := &followStore{affected: 1}
	rr := deleteFollow(fs, testPlaceID)

	if rr.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rr.Code)
	}
	if !strings.Contains(fs.execSQL[0], "place_id = $2") {
		t.Fatalf("expected the DELETE to match place_id, got %q", fs.execSQL[0])
	}
}

func TestRemoveFollowHandler_NotFollowing(t *testing.T) {
	for _, id := range []string{testBusinessID, otherBusinessID} {
		rr := deleteFollow(&followStore{affected: 0}, id)
		if rr.Code != http.StatusNotFound {
			t.Errorf("%s: expected 404, got %d", id, rr.Code)
		}
	}
}

func TestRemoveFollowHandler_MalformedID(t *testing.T) {
	fs := &followStore{}
	rr := deleteFollow(fs, "not-a-uuid")
	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rr.Code)
	}
	if len(fs.execSQL) != 0 {
		t.Errorf("expected no DELETE, got %q", fs.execSQL)
	}
}

// ── GetFollowsHandler ─────────────────────────────────────────────────────────

type followRow struct {
	entityType, name string
	id               pgtype.UUID
	at               time.Time
}

// followRows is a Rows over (entity_type, id, name, created_at).
type followRows struct {
	rows []followRow
	pos  int
}

func (r *followRows) Next() bool { r.pos++; return r.pos <= len(r.rows) }
func (r *followRows) Scan(dest ...any) error {
	row := r.rows[r.pos-1]
	*dest[0].(*string) = row.entityType
	*dest[1].(*pgtype.UUID) = row.id
	*dest[2].(*string) = row.name
	*dest[3].(*time.Time) = row.at
	return nil
}
func (r *followRows) Close()     {}
func (r *followRows) Err() error { return nil }

func TestGetFollowsHandler_BusinessesAndPlaces(t *testing.T) {
	var gotSQL string
	at := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	deps := &Deps{DB: &mockStore{
		queryRowFn: func(ctx context.Context, sql string, args ...any) Row { return userUUIDRow() },
		queryFn: func(ctx context.Context, sql string, args ...any) (Rows, error) {
			gotSQL = sql
			return &followRows{rows: []followRow{
				{"business", "Kona Roasters", newCategoryUUID("b1000001000000000000000000000001"), at},
				{"place", "Corner Cafe", newCategoryUUID("a1000001000000000000000000000001"), at.Add(-time.Hour)},
			}}, nil
		},
	}}

	req := httptest.NewRequest(http.MethodGet, "/users/me/follows", nil)
	req.Header.Set("X-Cove-Uid", "uid-123")
	rr := httptest.NewRecorder()
	deps.GetFollowsHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	for _, want := range []string{"directory.businesses", "f.business_id", "directory.places"} {
		if !strings.Contains(gotSQL, want) {
			t.Errorf("follows query doesn't mention %s", want)
		}
	}
	var body followsResponse
	if err := json.NewDecoder(rr.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if len(body.Follows) != 2 {
		t.Fatalf("got %d follows, want 2", len(body.Follows))
	}
	if f := body.Follows[0]; f.EntityType != "business" || f.EntityID != testBusinessID || f.EntityName != "Kona Roasters" {
		t.Errorf("first follow = %+v", f)
	}
	if f := body.Follows[1]; f.EntityType != "place" || f.EntityID != testPlaceID {
		t.Errorf("second follow = %+v", f)
	}
}
