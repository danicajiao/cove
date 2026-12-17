package entity

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestBusinessSummary(t *testing.T) {
	r := BusinessRow{
		ID: "b1", Name: "Mango Tree Coffee", Type: "organization", Kind: ptr("Roaster"), Tier: "verified_business",
		City: ptr("Englewood"), Active: true, LogoKey: ptr("logos/m.png"), LogoWidth: 256, LogoHeight: 256,
	}
	s := r.Summary(fakeSigner{}, map[string][]Signal{"b1": {{Code: "b_corp"}}, "b2": {{Code: "x"}}})
	if s.Type != "organization" || *s.Kind != "Roaster" || s.Tier != "verified_business" || *s.City != "Englewood" {
		t.Errorf("summary = %+v", s)
	}
	if s.Logo == nil || s.Logo.Width != 256 || s.Cover != nil {
		t.Errorf("logo = %+v, cover = %+v; want a logo and no cover", s.Logo, s.Cover)
	}
	if len(s.Signals) != 1 || s.Signals[0].Code != "b_corp" {
		t.Errorf("signals = %+v, want its own", s.Signals)
	}
	b, _ := json.Marshal(r.Summary(fakeSigner{}, nil))
	if !strings.Contains(string(b), `"signals":[]`) || strings.Contains(string(b), `"cover":`) {
		t.Errorf("no signals: %s, want signals [] and no cover", b)
	}
}

func TestBusinessRow_Listed(t *testing.T) {
	for name, tc := range map[string]struct {
		row  BusinessRow
		want bool
	}{
		"active":   {BusinessRow{ID: "b1", Name: "A", Active: true}, true},
		"inactive": {BusinessRow{ID: "b1", Name: "A"}, false},
		"other":    {BusinessRow{ID: OtherBusinessID, Name: "Other", Active: true}, false},
	} {
		if got := tc.row.Listed(); got != tc.want {
			t.Errorf("%s: Listed() = %v, want %v", name, got, tc.want)
		}
	}
}

func TestBusinessScan_Row(t *testing.T) {
	var s BusinessScan
	d := s.Dest()
	if len(d) != 17 {
		t.Fatalf("Dest has %d targets, want 17 (BusinessColumns)", len(d))
	}
	*d[10].(**int32) = ptr(int32(64))
	*d[15].(**int32) = ptr(int32(900))
	*d[12].(**string) = ptr(FitContain)
	r := s.Row()
	if r.LogoWidth != 64 || r.CoverHeight != 900 || r.LogoHeight != 0 || *r.LogoFit != FitContain || r.CoverFit != nil {
		t.Fatalf("row = %+v", r)
	}
}
