package entity

// ItemSummary is an item in a list or on a card (the Item Card).
type ItemSummary struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	CategoryID string `json:"category_id"`
	// Business is the maker. Nil when it has no page (Other, or inactive);
	// the app shows "Other".
	Business   *BusinessRef `json:"business,omitempty"`
	PriceCents *int         `json:"price_cents,omitempty"`
	// SalePriceCents is the price while on sale; nil when not on sale.
	SalePriceCents *int           `json:"sale_price_cents,omitempty"`
	Image          *ImageVariants `json:"image,omitempty"`
}

// ItemColumns selects an ItemSummary's columns, in ItemRow.Dest's order. It
// needs the item aliased i and the joins in ItemJoins.
const ItemColumns = `i.id::text, i.name, i.category_id::text, i.price_cents, i.sale_price_cents,
    mk.id::text, mk.name, mk.is_active,
    item_img.media_key, item_img.width, item_img.height, item_img.fit`

// ItemJoins joins an item (aliased i) to its maker (mk) and its primary photo
// (item_img), for ItemColumns.
const ItemJoins = `JOIN directory.businesses mk ON mk.id = i.business_id
LEFT JOIN LATERAL (
    SELECT media_key, width, height, fit
    FROM   catalog.media
    WHERE  item_id = i.id AND role = 'primary'
    ORDER  BY sort_order
    LIMIT  1
) item_img ON TRUE`

// ItemListed is the condition for an item to appear in a list: it is active
// and so is its maker. Other is always active.
const ItemListed = `i.is_active AND mk.is_active`

// ItemRow is the unsigned data behind an ItemSummary, as ItemColumns selects
// it. Stores return it, and handlers turn it into an ItemSummary with
// Summary, which signs the image.
type ItemRow struct {
	ID             string
	Name           string
	CategoryID     string
	PriceCents     *int
	SalePriceCents *int
	BusinessID     string
	BusinessName   string
	BusinessActive bool
	ImageKey       *string
	ImageWidth     int
	ImageHeight    int
	// ImageFit is the photo's catalog.media.fit; nil without a photo.
	ImageFit *string
}

// ItemScan receives the columns of ItemColumns. Pass Dest() to rows.Scan,
// followed by any other columns, then call Row.
type ItemScan struct {
	row                        ItemRow
	price, sale, width, height *int32
}

// Dest returns the scan targets for ItemColumns, in order.
func (s *ItemScan) Dest() []any {
	return []any{
		&s.row.ID, &s.row.Name, &s.row.CategoryID, &s.price, &s.sale,
		&s.row.BusinessID, &s.row.BusinessName, &s.row.BusinessActive,
		&s.row.ImageKey, &s.width, &s.height, &s.row.ImageFit,
	}
}

// Row returns the scanned row.
func (s *ItemScan) Row() ItemRow {
	r := s.row
	r.PriceCents = intPtr(s.price)
	r.SalePriceCents = intPtr(s.sale)
	if s.width != nil {
		r.ImageWidth = int(*s.width)
	}
	if s.height != nil {
		r.ImageHeight = int(*s.height)
	}
	return r
}

// Summary returns the ItemSummary for the row, signing its image.
func (r ItemRow) Summary(s Signer) ItemSummary {
	return ItemSummary{
		ID:             r.ID,
		Name:           r.Name,
		CategoryID:     r.CategoryID,
		Business:       businessRef(r.BusinessID, r.BusinessName, r.BusinessActive),
		PriceCents:     r.PriceCents,
		SalePriceCents: r.SalePriceCents,
		Image:          SignListVariants(s, r.ImageKey, r.ImageWidth, r.ImageHeight, r.ImageFit),
	}
}

func intPtr(v *int32) *int {
	if v == nil {
		return nil
	}
	i := int(*v)
	return &i
}
