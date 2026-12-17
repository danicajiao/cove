package entity

import (
	"encoding/json"
	"testing"
)

type fakeSigner struct{}

func (fakeSigner) SignVariants(key string, names ...string) map[string]string {
	out := map[string]string{}
	for _, n := range names {
		out[n] = "https://img/" + n + "/" + key
	}
	return out
}

func ptr[T any](v T) *T { return &v }

func TestItemSummary_MakerOnSale(t *testing.T) {
	r := ItemRow{
		ID: "i1", Name: "Southern Weather", CategoryID: "c1",
		PriceCents: ptr(2300), SalePriceCents: ptr(1800),
		BusinessID: "b1", BusinessName: "Onyx Coffee Lab", BusinessActive: true,
		ImageKey: ptr("images/a.webp"), ImageWidth: 800, ImageHeight: 600,
	}
	s := r.Summary(fakeSigner{})
	if s.Business == nil || s.Business.ID != "b1" || s.Business.Name != "Onyx Coffee Lab" {
		t.Fatalf("business = %+v, want the maker", s.Business)
	}
	if *s.SalePriceCents != 1800 || *s.PriceCents != 2300 {
		t.Fatalf("prices = %v / %v", *s.PriceCents, *s.SalePriceCents)
	}
	if s.Image == nil || s.Image.Md != "https://img/md/images/a.webp" || s.Image.Width != 800 {
		t.Fatalf("image = %+v", s.Image)
	}
}

func TestItemSummary_NoMakerPage(t *testing.T) {
	for name, r := range map[string]ItemRow{
		"other":    {ID: "i1", BusinessID: OtherBusinessID, BusinessName: "Other", BusinessActive: true},
		"inactive": {ID: "i1", BusinessID: "b1", BusinessName: "Gone", BusinessActive: false},
	} {
		s := r.Summary(fakeSigner{})
		if s.Business != nil {
			t.Errorf("%s: business = %+v, want nil", name, s.Business)
		}
		b, _ := json.Marshal(s)
		var m map[string]any
		_ = json.Unmarshal(b, &m)
		for _, k := range []string{"business", "image", "sale_price_cents", "price_cents"} {
			if _, ok := m[k]; ok {
				t.Errorf("%s: %q present in %s", name, k, b)
			}
		}
		if _, ok := m["category_id"]; !ok {
			t.Errorf("%s: category_id missing in %s", name, b)
		}
	}
}

func TestItemScan_Row(t *testing.T) {
	var s ItemScan
	d := s.Dest()
	if len(d) != 12 {
		t.Fatalf("Dest has %d targets, want 12 (ItemColumns)", len(d))
	}
	*d[11].(**string) = ptr(FitContain)
	*d[3].(**int32) = ptr(int32(2300))
	*d[9].(**int32) = ptr(int32(640))
	r := s.Row()
	if r.PriceCents == nil || *r.PriceCents != 2300 || r.SalePriceCents != nil || r.ImageWidth != 640 || r.ImageHeight != 0 ||
		r.ImageFit == nil || *r.ImageFit != FitContain {
		t.Fatalf("row = %+v", r)
	}
}
