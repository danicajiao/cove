package handler

// Tests for follower_count on the business and place pages
// (danicajiao/cove#607): the store's count is sent as is, and a page nobody
// follows sends 0 rather than leaving the field out.

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestDetailHandlers_FollowerCount(t *testing.T) {
	for _, tc := range []struct {
		name, path string
		want       string
	}{
		{"followed business", "/businesses/" + mangoID, "1342"},
		{"business nobody follows", "/businesses/" + emptyID, "0"},
		{"followed place", "/places/" + cafeID, "95"},
		{"place nobody follows", "/places/" + pearlID, "0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := serve(t, newTestStore(), tc.path)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
			}
			var got map[string]json.RawMessage
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			count, ok := got["follower_count"]
			if !ok {
				t.Fatalf("follower_count missing: %s", rec.Body)
			}
			if string(count) != tc.want {
				t.Errorf("follower_count = %s, want %s", count, tc.want)
			}
		})
	}
}
