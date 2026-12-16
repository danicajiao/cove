package entity

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestVerificationRow_Level(t *testing.T) {
	for _, tc := range []struct {
		name string
		row  VerificationRow
		want string
	}{
		{"no confirmations", VerificationRow{}, LevelCommunityAdded},
		{"two confirmations", VerificationRow{Count: 2}, LevelCommunityAdded},
		{"three confirmations", VerificationRow{Count: 3}, LevelCommunityVerified},
		{"claimed without confirmations", VerificationRow{Claimed: true}, LevelBusinessVerified},
		{"claimed with confirmations", VerificationRow{Claimed: true, Count: 5}, LevelBusinessVerified},
	} {
		if got := tc.row.Level(); got != tc.want {
			t.Errorf("%s: Level = %s, want %s", tc.name, got, tc.want)
		}
		if got := tc.row.Verification().Level; got != tc.want {
			t.Errorf("%s: Verification().Level = %s, want %s", tc.name, got, tc.want)
		}
	}
}

func TestConfirmationsSince(t *testing.T) {
	now := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	if got, want := ConfirmationsSince(now), time.Date(2026, 6, 15, 10, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("ConfirmationsSince = %v, want %v", got, want)
	}
}

// last_confirmed_at is RFC 3339 and left out when nothing counts;
// confirmed_by_me is always sent.
func TestVerification_JSON(t *testing.T) {
	last := time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC)
	row := VerificationRow{Count: 3, LastConfirmedAt: &last, ConfirmedByMe: true}
	b, _ := json.Marshal(row.Verification())
	want := `{"level":"community_verified","confirmation_count":3,"last_confirmed_at":"2026-12-01T09:30:00Z","confirmed_by_me":true}`
	if string(b) != want {
		t.Errorf("JSON = %s, want %s", b, want)
	}
	b, _ = json.Marshal(VerificationRow{}.Verification())
	if want := `{"level":"community_added","confirmation_count":0,"confirmed_by_me":false}`; string(b) != want {
		t.Errorf("JSON = %s, want %s", b, want)
	}
}

func TestVerificationRow_DestOrder(t *testing.T) {
	var v VerificationRow
	dest := v.Dest()
	if len(dest) != 4 {
		t.Fatalf("Dest has %d targets, want 4", len(dest))
	}
	*dest[0].(*bool) = true
	*dest[1].(*int) = 2
	now := time.Now()
	*dest[2].(**time.Time) = &now
	*dest[3].(*bool) = true
	if !v.Claimed || v.Count != 2 || v.LastConfirmedAt != &now || !v.ConfirmedByMe {
		t.Errorf("row = %+v", v)
	}
}

// The item query counts item confirmations and reports only, and is claimed
// through the maker.
func TestItemVerificationSQL(t *testing.T) {
	for _, want := range []string{
		"FROM   directory.upheld_reports\n    WHERE  item_id = $1",
		"c.item_id = $1 AND c.confirmed_at >= $3",
		"directory.independent_confirmations",
		"u.auth_uid = $2",
		"mk.claimed_at IS NOT NULL",
		"JOIN   directory.businesses mk ON mk.id = i.business_id",
	} {
		if !strings.Contains(ItemVerificationSQL, want) {
			t.Errorf("ItemVerificationSQL lacks %q", want)
		}
	}
	for _, bad := range []string{"place_id", "business_id ="} {
		if strings.Contains(ItemVerificationSQL, bad) {
			t.Errorf("ItemVerificationSQL has %q", bad)
		}
	}
}
