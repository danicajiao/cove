-- Rename producers to businesses and require every place to have an operator.
--
-- Prod has real data, so this renames in place instead of recreating tables.
-- Foreign keys from catalog and profile follow the renamed table (they point at
-- the table, not its name), but cove-catalog and cove-user queries that name
-- directory.producers must ship in the same deploy.
--
-- directory.memberships, named in the plan, doesn't exist yet. It's created
-- with business_id when Listings and ownership is built.
--
-- Run order: after 000004_seed_places; before the matching cove-catalog and
-- cove-user migrations.

-- ── producers → businesses ──────────────────────────────────────────────────
ALTER TABLE directory.producers RENAME TO businesses;

ALTER TABLE directory.businesses RENAME CONSTRAINT producers_pkey     TO businesses_pkey;
ALTER TABLE directory.businesses RENAME CONSTRAINT producers_slug_key TO businesses_slug_key;

ALTER INDEX directory.producers_slug_idx        RENAME TO businesses_slug_idx;
ALTER INDEX directory.producers_location_idx    RENAME TO businesses_location_idx;
ALTER INDEX directory.producers_trust_score_idx RENAME TO businesses_trust_score_idx;
ALTER INDEX directory.producers_is_active_idx   RENAME TO businesses_is_active_idx;

-- ── The fallback business for unknown makers ───────────────────────────────
-- "Other" has no page (GET /businesses/{id} returns 404 for it, and place pages
-- never show it as an operator) and stays out of
-- business listings and trust scoring. It must stay active: discovery hides
-- items whose maker is inactive. Inserted before the operator backfill below so
-- it keeps the slug "other" even if a place uses that slug.
--
-- Services identify Other by its fixed ID, so a different business already
-- holding the slug "other" stops the migration instead of being skipped.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM directory.businesses
        WHERE  slug = 'other' AND id <> 'f1000001-c0ff-0000-0000-000000000000'
    ) THEN
        RAISE EXCEPTION 'directory.businesses already has slug ''other'' on a business other than the fallback (f1000001-c0ff-0000-0000-000000000000); rename it, then rerun';
    END IF;
END
$$;

INSERT INTO directory.businesses (id, name, slug)
VALUES ('f1000001-c0ff-0000-0000-000000000000', 'Other', 'other')
ON CONFLICT (id) DO NOTHING;

-- ── places.run_by_producer_id → operated_by ────────────────────────────────
ALTER TABLE directory.places RENAME COLUMN run_by_producer_id TO operated_by;
ALTER TABLE directory.places RENAME CONSTRAINT places_run_by_producer_id_fkey TO places_operated_by_fkey;
ALTER INDEX directory.places_run_by_producer_id_idx RENAME TO places_operated_by_idx;

-- Every place gets an operator. A place without one gets a business of its own,
-- named after the place and in the same city. The business takes the place's
-- slug unless another business already has it.
DO $$
DECLARE
    pl              record;
    new_business_id uuid;
BEGIN
    FOR pl IN
        SELECT id, name, slug, city, state, zip, address, location, website_url, is_active
        FROM   directory.places
        WHERE  operated_by IS NULL
        ORDER  BY created_at, id
    LOOP
        INSERT INTO directory.businesses
            (name, slug, city, state, zip, address, location, website_url, is_active)
        VALUES (
            pl.name,
            CASE WHEN NOT EXISTS (SELECT 1 FROM directory.businesses b WHERE b.slug = pl.slug)
                 THEN pl.slug
            END,
            pl.city, pl.state, pl.zip, pl.address, pl.location, pl.website_url, pl.is_active
        )
        RETURNING id INTO new_business_id;

        UPDATE directory.places
        SET    operated_by = new_business_id, updated_at = now()
        WHERE  id = pl.id;
    END LOOP;
END
$$;

ALTER TABLE directory.places ALTER COLUMN operated_by SET NOT NULL;

-- ── A place's trust is its operator's ───────────────────────────────────────
-- Drops places_trust_score_idx with it.
ALTER TABLE directory.places DROP COLUMN trust_score;

-- ── Grants ──────────────────────────────────────────────────────────────────
-- Privileges follow a renamed table; these restate them under the new name.
GRANT SELECT, INSERT, UPDATE, DELETE ON directory.businesses TO cove_directory;

-- cove_catalog references businesses (item makers, signals, media) and
-- cove_user references them for follows.
GRANT SELECT, REFERENCES ON directory.businesses TO cove_catalog, cove_user;
