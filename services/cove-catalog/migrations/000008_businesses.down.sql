-- Reverse 000008_businesses. Roll this back before cove-directory
-- 000005_businesses.
--
-- Not reversed: signals moved from a place onto its operator stay on the
-- operator, and place signals dropped as duplicates don't come back. The seeds
-- attach no signals to places, so on seed data nothing is lost.

-- Rename a constraint only when it exists (000008 up renames them only when
-- they had their default names).
CREATE FUNCTION catalog.rename_constraint_if_exists(tbl regclass, old_name text, new_name text)
RETURNS void AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = tbl AND conname = old_name) THEN
        EXECUTE format('ALTER TABLE %s RENAME CONSTRAINT %I TO %I', tbl, old_name, new_name);
    END IF;
END;
$$ LANGUAGE plpgsql;

-- ── entity_signals: restore place_id and the three-way CHECK ───────────────
ALTER TABLE catalog.entity_signals DROP CONSTRAINT entity_signals_one_entity_check;

ALTER TABLE catalog.entity_signals
    ADD COLUMN place_id uuid REFERENCES directory.places(id) ON DELETE CASCADE;
CREATE INDEX entity_signals_place_id_idx ON catalog.entity_signals (place_id);

ALTER INDEX IF EXISTS catalog.entity_signals_business_id_idx RENAME TO entity_signals_producer_id_idx;
SELECT catalog.rename_constraint_if_exists('catalog.entity_signals', 'entity_signals_business_id_fkey', 'entity_signals_producer_id_fkey');
ALTER TABLE catalog.entity_signals RENAME COLUMN business_id TO producer_id;

ALTER TABLE catalog.entity_signals
    ADD CONSTRAINT entity_signals_check
    CHECK (num_nonnulls(producer_id, place_id, item_id) = 1);

-- ── availability.listing_source: business_listed → producer_listed ─────────
ALTER TABLE catalog.availability DROP CONSTRAINT availability_listing_source_check;

UPDATE catalog.availability
SET    listing_source = 'producer_listed'
WHERE  listing_source = 'business_listed';

ALTER TABLE catalog.availability
    ADD CONSTRAINT availability_listing_source_check
    CHECK (listing_source IN ('producer_listed', 'place_listed'));

-- ── media.business_id → producer_id ────────────────────────────────────────
ALTER INDEX IF EXISTS catalog.media_business_id_idx RENAME TO media_producer_id_idx;
SELECT catalog.rename_constraint_if_exists('catalog.media', 'media_business_id_fkey', 'media_producer_id_fkey');
ALTER TABLE catalog.media RENAME COLUMN business_id TO producer_id;

-- ── items.business_id → producer_id ────────────────────────────────────────
COMMENT ON COLUMN catalog.items.business_id IS NULL;

ALTER INDEX IF EXISTS catalog.items_business_id_idx RENAME TO items_producer_id_idx;
SELECT catalog.rename_constraint_if_exists('catalog.items', 'items_business_id_fkey', 'items_producer_id_fkey');
ALTER TABLE catalog.items RENAME COLUMN business_id TO producer_id;

DROP FUNCTION catalog.rename_constraint_if_exists(regclass, text, text);
