package entity

// SignalsByBusinessQuery selects the active signals of the businesses whose
// IDs are in $1 (a uuid[]), each business's by weight, highest first, then
// name. Read each row with SignalScan. Every Summary's signals come from it:
// a business's own, and a place's operator's.
const SignalsByBusinessQuery = `
SELECT es.business_id::text, s.code, s.name, s.short_name, s.description, s.weight,
       es.status, es.verified_at, es.cert_number
FROM   catalog.entity_signals es
JOIN   catalog.signals s ON s.id = es.signal_id
WHERE  es.business_id = ANY($1::uuid[]) AND s.is_active
ORDER  BY es.business_id, s.weight DESC, s.name`

// SignalScan receives a row of SignalsByBusinessQuery.
type SignalScan struct {
	BusinessID string
	Signal     Signal
}

// Dest returns the scan targets for SignalsByBusinessQuery, in order.
func (s *SignalScan) Dest() []any {
	return []any{
		&s.BusinessID, &s.Signal.Code, &s.Signal.Name, &s.Signal.ShortName, &s.Signal.Description,
		&s.Signal.Weight, &s.Signal.Status, &s.Signal.VerifiedAt, &s.Signal.CertNumber,
	}
}
