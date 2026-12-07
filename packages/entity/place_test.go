package entity

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPlaceSummary_Operator(t *testing.T) {
	signals := map[string][]Signal{"b1": {{Code: "b_corp", Name: "B Corp"}}, OtherBusinessID: {{Code: "x"}}}
	s := PlaceRow{
		ID: "p1", Name: "South Pearl", Type: "market", Kind: ptr("Farmers market"), City: ptr("Denver"),
		OperatorID: "b1", OperatorName: "Jarman and Co", ImageKey: ptr("images/p.webp"), ImageWidth: 10,
	}.Summary(fakeSigner{}, signals)
	if s.OperatedBy == nil || s.OperatedBy.ID != "b1" || s.OperatedBy.Name != "Jarman and Co" {
		t.Errorf("operated_by = %+v", s.OperatedBy)
	}
	if len(s.Signals) != 1 || s.Signals[0].Code != "b_corp" {
		t.Errorf("signals = %+v, want the operator's", s.Signals)
	}
	if s.Image == nil || s.Image.Sm == "" || *s.Kind != "Farmers market" {
		t.Errorf("summary = %+v", s)
	}
}

// An operator without a page (none found, or Other) is sent as null with no
// signals.
func TestPlaceSummary_HiddenOperator(t *testing.T) {
	signals := map[string][]Signal{OtherBusinessID: {{Code: "x"}}}
	for name, r := range map[string]PlaceRow{
		"hidden": {ID: "p1", Name: "A", Type: "cafe"},
		"other":  {ID: "p1", Name: "A", Type: "cafe", OperatorID: OtherBusinessID, OperatorName: "Other"},
	} {
		if r.Operator() != "" {
			t.Errorf("%s: Operator() = %q, want none", name, r.Operator())
		}
		b, _ := json.Marshal(r.Summary(fakeSigner{}, signals))
		if !strings.Contains(string(b), `"operated_by":null`) || !strings.Contains(string(b), `"signals":[]`) {
			t.Errorf("%s: %s, want operated_by null and signals []", name, b)
		}
		if strings.Contains(string(b), `"image"`) {
			t.Errorf("%s: image present without one: %s", name, b)
		}
	}
}

func TestPlaceScan_Row(t *testing.T) {
	var s PlaceScan
	d := s.Dest()
	if len(d) != 12 {
		t.Fatalf("Dest has %d targets, want 12 (PlaceColumns)", len(d))
	}
	*d[7].(**string) = ptr("b1")
	*d[8].(**string) = ptr("Jarman")
	*d[11].(**int32) = ptr(int32(300))
	r := s.Row()
	if r.OperatorID != "b1" || r.OperatorName != "Jarman" || r.ImageHeight != 300 || r.ImageWidth != 0 {
		t.Fatalf("row = %+v", r)
	}
}
