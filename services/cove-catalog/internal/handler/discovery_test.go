package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestParseDiscoveryLimit(t *testing.T) {
	cases := []struct {
		raw    string
		want   int
		wantOK bool
	}{
		{"", defaultDiscoveryLimit, true},
		{"4", 4, true},
		{"1", 1, true},
		{"100", 100, true},
		{"0", 0, false},
		{"-1", 0, false},
		{"101", 0, false},
		{"2.5", 0, false},
		{"four", 0, false},
	}
	for _, tc := range cases {
		got, ok := parseDiscoveryLimit(tc.raw)
		if got != tc.want || ok != tc.wantOK {
			t.Errorf("parseDiscoveryLimit(%q) = %d, %v; want %d, %v", tc.raw, got, ok, tc.want, tc.wantOK)
		}
	}
}

// An out-of-range limit is rejected before the query runs, so no database is needed.
func TestDiscoveryHandler_RejectsBadLimit(t *testing.T) {
	d := &Deps{}
	for _, raw := range []string{"0", "101", "abc"} {
		rec := httptest.NewRecorder()
		d.DiscoveryHandler(rec, httptest.NewRequest(http.MethodGet, "/discovery?limit="+raw, nil))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("limit=%s: status = %d, want 400", raw, rec.Code)
		}
	}
}

func TestBuildDiscoverySQL_BindsLimit(t *testing.T) {
	lat, lon, radius := 39.75, -105.0, 50_000.0
	for _, tc := range []struct {
		name    string
		sqlArgs func() (string, []any)
		wantRef string
	}{
		{"no filters", func() (string, []any) { return buildDiscoverySQL("", nil, nil, nil, "", 4) }, "$1"},
		{"all filters", func() (string, []any) { return buildDiscoverySQL("coffee", &lat, &lon, &radius, "food", 4) }, "$6"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sql, args := tc.sqlArgs()
			if !strings.Contains(sql, "LIMIT "+tc.wantRef) {
				t.Errorf("SQL doesn't end with LIMIT %s:\n%s", tc.wantRef, sql)
			}
			if got := args[len(args)-1]; got != 4 {
				t.Errorf("last arg = %v, want 4", got)
			}
		})
	}
}
