-- Reverse 000005_businesses. Roll back the matching cove-user and cove-catalog
-- migrations first.
--
-- Not reversed:
--   - Businesses created for places that had no operator are kept, and their
--     places stay linked to them. The seed places all have an operator, so on
--     seed data none are created.
--   - places.trust_score comes back as 0 for every place. No migration ever set
--     it, so 0 is what every place had.

-- ── places.trust_score ──────────────────────────────────────────────────────
ALTER TABLE directory.places ADD COLUMN trust_score numeric NOT NULL DEFAULT 0;
CREATE INDEX places_trust_score_idx ON directory.places (trust_score DESC);

-- ── operated_by → run_by_producer_id ───────────────────────────────────────
ALTER TABLE directory.places ALTER COLUMN operated_by DROP NOT NULL;

ALTER INDEX directory.places_operated_by_idx RENAME TO places_run_by_producer_id_idx;
ALTER TABLE directory.places RENAME CONSTRAINT places_operated_by_fkey TO places_run_by_producer_id_fkey;
ALTER TABLE directory.places RENAME COLUMN operated_by TO run_by_producer_id;

-- ── The fallback business ──────────────────────────────────────────────────
-- Fails while catalog rows still reference it: roll cove-catalog back first.
DELETE FROM directory.businesses WHERE id = 'f1000001-c0ff-0000-0000-000000000000';

-- ── businesses → producers ──────────────────────────────────────────────────
ALTER INDEX directory.businesses_slug_idx        RENAME TO producers_slug_idx;
ALTER INDEX directory.businesses_location_idx    RENAME TO producers_location_idx;
ALTER INDEX directory.businesses_trust_score_idx RENAME TO producers_trust_score_idx;
ALTER INDEX directory.businesses_is_active_idx   RENAME TO producers_is_active_idx;

ALTER TABLE directory.businesses RENAME CONSTRAINT businesses_slug_key TO producers_slug_key;
ALTER TABLE directory.businesses RENAME CONSTRAINT businesses_pkey     TO producers_pkey;

ALTER TABLE directory.businesses RENAME TO producers;
