-- Read businesses instead of producers, and attach a place's signals to its
-- operator.
--
--   catalog.items.producer_id          → business_id
--   catalog.entity_signals.producer_id → business_id
--   catalog.media.producer_id          → business_id
--   catalog.availability.listing_source 'producer_listed' → 'business_listed'
--   catalog.entity_signals.place_id    → moved onto the place's operator, then dropped
--
-- Renames in place: prod has real data. Constraint and index names are looked
-- up rather than assumed, so a database built from the pre-consolidation
-- migrations migrates too.
--
-- Run order: after cove-directory 000005_businesses (needs
-- directory.places.operated_by); before the matching cove-user migration.

-- ── Rename a constraint or index only when it exists ───────────────────────
CREATE FUNCTION catalog.rename_constraint_if_exists(tbl regclass, old_name text, new_name text)
RETURNS void AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = tbl AND conname = old_name) THEN
        EXECUTE format('ALTER TABLE %s RENAME CONSTRAINT %I TO %I', tbl, old_name, new_name);
    END IF;
END;
$$ LANGUAGE plpgsql;

-- Drops every CHECK on a table whose definition mentions the given text.
CREATE FUNCTION catalog.drop_checks_matching(tbl regclass, pattern text)
RETURNS void AS $$
DECLARE
    c record;
BEGIN
    FOR c IN
        SELECT conname FROM pg_constraint
        WHERE  conrelid = tbl AND contype = 'c'
          AND  pg_get_constraintdef(oid) LIKE '%' || pattern || '%'
    LOOP
        EXECUTE format('ALTER TABLE %s DROP CONSTRAINT %I', tbl, c.conname);
    END LOOP;
END;
$$ LANGUAGE plpgsql;

-- ── items.producer_id → business_id ────────────────────────────────────────
ALTER TABLE catalog.items RENAME COLUMN producer_id TO business_id;
SELECT catalog.rename_constraint_if_exists('catalog.items', 'items_producer_id_fkey', 'items_business_id_fkey');
ALTER INDEX IF EXISTS catalog.items_producer_id_idx RENAME TO items_business_id_idx;

COMMENT ON COLUMN catalog.items.business_id IS
    'The maker. NULL for brand-only and secondhand items.';

-- ── media.producer_id → business_id ────────────────────────────────────────
ALTER TABLE catalog.media RENAME COLUMN producer_id TO business_id;
SELECT catalog.rename_constraint_if_exists('catalog.media', 'media_producer_id_fkey', 'media_business_id_fkey');
ALTER INDEX IF EXISTS catalog.media_producer_id_idx RENAME TO media_business_id_idx;

-- ── availability.listing_source: producer_listed → business_listed ─────────
SELECT catalog.drop_checks_matching('catalog.availability', 'listing_source');

UPDATE catalog.availability
SET    listing_source = 'business_listed'
WHERE  listing_source = 'producer_listed';

ALTER TABLE catalog.availability
    ADD CONSTRAINT availability_listing_source_check
    CHECK (listing_source IN ('business_listed', 'place_listed'));

-- ── entity_signals.producer_id → business_id ───────────────────────────────
ALTER TABLE catalog.entity_signals RENAME COLUMN producer_id TO business_id;
SELECT catalog.rename_constraint_if_exists('catalog.entity_signals', 'entity_signals_producer_id_fkey', 'entity_signals_business_id_fkey');
ALTER INDEX IF EXISTS catalog.entity_signals_producer_id_idx RENAME TO entity_signals_business_id_idx;

-- ── Place signals move onto the place's operator ───────────────────────────
-- A place's signals are its operator's. For each operator and signal, the
-- strongest place copy is picked: verified, then community_vouched, then
-- pending, then the most recently verified, then the oldest. It moves to the
-- operator unless the operator already has that signal at the same status or
-- stronger. If the place copy is stronger, it replaces the operator's rows, so
-- the operator never ends up with a weaker signal than one of its places had.
CREATE TEMP TABLE place_signal_moves AS
SELECT DISTINCT ON (pl.operated_by, es.signal_id)
       es.id, pl.operated_by, es.signal_id,
       CASE es.status
                  WHEN 'verified'          THEN 0
                  WHEN 'community_vouched' THEN 1
                  ELSE 2
              END AS strength
FROM   catalog.entity_signals es
JOIN   directory.places       pl ON pl.id = es.place_id
WHERE  es.place_id IS NOT NULL
ORDER  BY pl.operated_by, es.signal_id,
          CASE es.status
                  WHEN 'verified'          THEN 0
                  WHEN 'community_vouched' THEN 1
                  ELSE 2
              END,
          es.verified_at DESC NULLS LAST,
          es.created_at,
          es.id;

-- The place copy is stronger than everything the operator has: drop the
-- operator's rows so the place copy can take their place.
DELETE FROM catalog.entity_signals own
USING  place_signal_moves m
WHERE  own.business_id = m.operated_by
  AND  own.signal_id   = m.signal_id
  AND  m.strength < (
           SELECT min(CASE o2.status
                  WHEN 'verified'          THEN 0
                  WHEN 'community_vouched' THEN 1
                  ELSE 2
              END)
           FROM   catalog.entity_signals o2
           WHERE  o2.business_id = m.operated_by
             AND  o2.signal_id   = m.signal_id
       );

UPDATE catalog.entity_signals es
SET    business_id = m.operated_by,
       place_id    = NULL
FROM   place_signal_moves m
WHERE  es.id = m.id
  AND  NOT EXISTS (
           SELECT 1 FROM catalog.entity_signals own
           WHERE  own.business_id = m.operated_by
             AND  own.signal_id   = m.signal_id
       );

DROP TABLE place_signal_moves;

-- What's left on a place is a copy no stronger than one its operator has.
DELETE FROM catalog.entity_signals WHERE place_id IS NOT NULL;

-- ── Drop entity_signals.place_id ────────────────────────────────────────────
SELECT catalog.drop_checks_matching('catalog.entity_signals', 'num_nonnulls');

-- Drops entity_signals_place_id_idx and the place_id foreign key with it.
ALTER TABLE catalog.entity_signals DROP COLUMN place_id;

ALTER TABLE catalog.entity_signals
    ADD CONSTRAINT entity_signals_one_entity_check
    CHECK (num_nonnulls(business_id, item_id) = 1);

-- ── Cleanup ─────────────────────────────────────────────────────────────────
DROP FUNCTION catalog.rename_constraint_if_exists(regclass, text, text);
DROP FUNCTION catalog.drop_checks_matching(regclass, text);
