package entity

// BusinessSummary is a business in a list or on a card (the Business Card).
type BusinessSummary struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Type is organization or individual: who can start the page.
	Type        string         `json:"type"`
	Kind        *string        `json:"kind,omitempty"`
	Tier        string         `json:"tier"`
	City        *string        `json:"city,omitempty"`
	State       *string        `json:"state,omitempty"`
	Description *string        `json:"description,omitempty"`
	Logo        *ImageVariants `json:"logo,omitempty"`
	Cover       *ImageVariants `json:"cover,omitempty"`
	Signals     []Signal       `json:"signals"`
}

// BusinessColumns selects a BusinessSummary's columns, in BusinessRow.Dest's
// order. It needs the business aliased b and the joins in BusinessJoins.
const BusinessColumns = `b.id::text, b.name, b.type, b.kind, b.tier, b.city, b.state, b.description, b.is_active,
    biz_logo.media_key, biz_logo.width, biz_logo.height, biz_logo.fit,
    biz_cover.media_key, biz_cover.width, biz_cover.height, biz_cover.fit`

// BusinessJoins joins a business (aliased b) to its logo (biz_logo) and cover
// (biz_cover), for BusinessColumns.
const BusinessJoins = `LEFT JOIN LATERAL (
    SELECT media_key, width, height, fit
    FROM   catalog.media
    WHERE  business_id = b.id AND role = 'logo'
    ORDER  BY sort_order, created_at
    LIMIT  1
) biz_logo ON TRUE
LEFT JOIN LATERAL (
    SELECT media_key, width, height, fit
    FROM   catalog.media
    WHERE  business_id = b.id AND role = 'cover'
    ORDER  BY sort_order, created_at
    LIMIT  1
) biz_cover ON TRUE`

// BusinessListed is the condition for a business to have a page or appear in
// a list: it is active and isn't the fallback business Other.
const BusinessListed = `b.is_active AND b.id <> '` + OtherBusinessID + `'`

// BusinessRow is the unsigned data behind a BusinessSummary, as
// BusinessColumns selects it.
type BusinessRow struct {
	ID          string
	Name        string
	Type        string
	Kind        *string
	Tier        string
	City        *string
	State       *string
	Description *string
	// Active is false for an inactive business, which has no page.
	Active                bool
	LogoKey               *string
	LogoWidth, LogoHeight int
	CoverKey              *string
	CoverWidth            int
	CoverHeight           int
	// LogoFit and CoverFit are catalog.media.fit; nil without the image.
	LogoFit, CoverFit *string
}

// Listed reports whether the business has a page: it is active and isn't
// Other. Only a listed business is returned as a BusinessSummary.
func (r BusinessRow) Listed() bool {
	return businessRef(r.ID, r.Name, r.Active) != nil
}

// BusinessScan receives the columns of BusinessColumns. Pass Dest() to
// rows.Scan, followed by any other columns, then call Row.
type BusinessScan struct {
	row            BusinessRow
	lw, lh, cw, ch *int32
}

// Dest returns the scan targets for BusinessColumns, in order.
func (s *BusinessScan) Dest() []any {
	return []any{
		&s.row.ID, &s.row.Name, &s.row.Type, &s.row.Kind, &s.row.Tier,
		&s.row.City, &s.row.State, &s.row.Description, &s.row.Active,
		&s.row.LogoKey, &s.lw, &s.lh, &s.row.LogoFit,
		&s.row.CoverKey, &s.cw, &s.ch, &s.row.CoverFit,
	}
}

// Row returns the scanned row.
func (s *BusinessScan) Row() BusinessRow {
	r := s.row
	r.LogoWidth, r.LogoHeight = intOr0(s.lw), intOr0(s.lh)
	r.CoverWidth, r.CoverHeight = intOr0(s.cw), intOr0(s.ch)
	return r
}

// Summary returns the BusinessSummary for the row, signing its logo and
// cover. signals holds active signals by business ID; the summary takes its
// own.
func (r BusinessRow) Summary(s Signer, signals map[string][]Signal) BusinessSummary {
	sum := BusinessSummary{
		ID:          r.ID,
		Name:        r.Name,
		Type:        r.Type,
		Kind:        r.Kind,
		Tier:        r.Tier,
		City:        r.City,
		State:       r.State,
		Description: r.Description,
		Logo:        SignListVariants(s, r.LogoKey, r.LogoWidth, r.LogoHeight, r.LogoFit),
		Cover:       SignListVariants(s, r.CoverKey, r.CoverWidth, r.CoverHeight, r.CoverFit),
		Signals:     []Signal{},
	}
	if signals[r.ID] != nil {
		sum.Signals = signals[r.ID]
	}
	return sum
}

func intOr0(v *int32) int {
	if v == nil {
		return 0
	}
	return int(*v)
}
