package entity

// PlaceSummary is a place in a list or on a card (the Place Card).
type PlaceSummary struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Type        string         `json:"type"`
	Kind        *string        `json:"kind,omitempty"`
	City        *string        `json:"city,omitempty"`
	State       *string        `json:"state,omitempty"`
	Description *string        `json:"description,omitempty"`
	Image       *ImageVariants `json:"image,omitempty"`
	// OperatedBy is always sent: null when the operator has no page
	// (inactive, or Other).
	OperatedBy *BusinessRef `json:"operated_by"`
	// Signals are the operator's; a place has none of its own. Empty when
	// OperatedBy is null.
	Signals []Signal `json:"signals"`
}

// PlaceColumns selects a PlaceSummary's columns, in PlaceRow.Dest's order. It
// needs the place aliased pl and the joins in PlaceJoins.
const PlaceColumns = `pl.id::text, pl.name, pl.type, pl.kind, pl.city, pl.state, pl.description,
    op.id::text, op.name,
    place_img.media_key, place_img.width, place_img.height, place_img.fit`

// PlaceJoins joins a place (aliased pl) to its operator (op), only when the
// operator has a page, and to its primary photo (place_img), for
// PlaceColumns.
const PlaceJoins = `LEFT JOIN directory.businesses op
       ON op.id = pl.operated_by AND op.is_active AND op.id <> '` + OtherBusinessID + `'
LEFT JOIN LATERAL (
    SELECT media_key, width, height, fit
    FROM   catalog.media
    WHERE  place_id = pl.id AND role = 'primary'
    ORDER  BY sort_order, created_at
    LIMIT  1
) place_img ON TRUE`

// PlaceListed is the condition for a place to appear in a list or have a
// page: it is active.
const PlaceListed = `pl.is_active`

// PlaceRow is the unsigned data behind a PlaceSummary, as PlaceColumns
// selects it. OperatorID is "" when the operator has no page.
type PlaceRow struct {
	ID           string
	Name         string
	Type         string
	Kind         *string
	City         *string
	State        *string
	Description  *string
	OperatorID   string
	OperatorName string
	ImageKey     *string
	ImageWidth   int
	ImageHeight  int
	// ImageFit is the photo's catalog.media.fit; nil without a photo.
	ImageFit *string
}

// PlaceScan receives the columns of PlaceColumns. Pass Dest() to rows.Scan,
// followed by any other columns, then call Row.
type PlaceScan struct {
	row           PlaceRow
	opID, opName  *string
	width, height *int32
}

// Dest returns the scan targets for PlaceColumns, in order.
func (s *PlaceScan) Dest() []any {
	return []any{
		&s.row.ID, &s.row.Name, &s.row.Type, &s.row.Kind, &s.row.City, &s.row.State, &s.row.Description,
		&s.opID, &s.opName,
		&s.row.ImageKey, &s.width, &s.height, &s.row.ImageFit,
	}
}

// Row returns the scanned row.
func (s *PlaceScan) Row() PlaceRow {
	r := s.row
	if s.opID != nil {
		r.OperatorID = *s.opID
	}
	if s.opName != nil {
		r.OperatorName = *s.opName
	}
	if s.width != nil {
		r.ImageWidth = int(*s.width)
	}
	if s.height != nil {
		r.ImageHeight = int(*s.height)
	}
	return r
}

// Operator returns the ID of the operator whose signals the summary shows,
// or "" when it has no page.
func (r PlaceRow) Operator() string {
	if businessRef(r.OperatorID, r.OperatorName, true) == nil {
		return ""
	}
	return r.OperatorID
}

// Summary returns the PlaceSummary for the row, signing its photo.
// signals holds active signals by business ID; the summary takes its
// operator's.
func (r PlaceRow) Summary(s Signer, signals map[string][]Signal) PlaceSummary {
	sum := PlaceSummary{
		ID:          r.ID,
		Name:        r.Name,
		Type:        r.Type,
		Kind:        r.Kind,
		City:        r.City,
		State:       r.State,
		Description: r.Description,
		Image:       SignListVariants(s, r.ImageKey, r.ImageWidth, r.ImageHeight, r.ImageFit),
		OperatedBy:  businessRef(r.OperatorID, r.OperatorName, true),
		Signals:     []Signal{},
	}
	if sum.OperatedBy != nil && signals[r.OperatorID] != nil {
		sum.Signals = signals[r.OperatorID]
	}
	return sum
}
