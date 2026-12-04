-- Market vendors: a business that sells at a place without running it, such as
-- a farmers market vendor ("sells at" in docs/DATA_MODEL.md).
--
-- A row lists the vendor on the place's page before any of its items are
-- listed. Item selection stays in catalog.availability: joining a market
-- selects no items.
--
-- Run order: after 000005_businesses.

CREATE TABLE directory.place_vendors (
    business_id uuid        NOT NULL REFERENCES directory.businesses(id) ON DELETE CASCADE,
    place_id    uuid        NOT NULL REFERENCES directory.places(id)     ON DELETE CASCADE,
    -- Free text, such as "Sundays, May–Nov".
    schedule    text,
    -- Free text, such as a booth number.
    note        text,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (business_id, place_id),
    -- The fallback business "Other" has no page, so it is never a vendor.
    CONSTRAINT place_vendors_not_other
        CHECK (business_id <> 'f1000001-c0ff-0000-0000-000000000000')
);

-- Both columns are indexed: the primary key leads with business_id and serves
-- "places a business sells at"; this index serves "vendors at a place".
CREATE INDEX place_vendors_place_id_idx ON directory.place_vendors (place_id);

-- ── A place's operator is never also its vendor ─────────────────────────────
-- Checked in triggers rather than the handler: cove-directory has no write
-- endpoints, so vendor rows come from SQL today and from claim and community
-- flows later. The database is the one place every writer goes through. Both
-- sides are checked: adding a vendor that runs the place, and handing a place
-- to a business that already sells there.
CREATE FUNCTION directory.check_place_vendor_not_operator() RETURNS trigger AS $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM directory.places
        WHERE  id = NEW.place_id AND operated_by = NEW.business_id
    ) THEN
        RAISE EXCEPTION 'business % operates place % and cannot also be its vendor',
            NEW.business_id, NEW.place_id;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER place_vendors_check_operator
    BEFORE INSERT OR UPDATE ON directory.place_vendors
    FOR EACH ROW EXECUTE FUNCTION directory.check_place_vendor_not_operator();

CREATE FUNCTION directory.check_place_operator_not_vendor() RETURNS trigger AS $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM directory.place_vendors
        WHERE  place_id = NEW.id AND business_id = NEW.operated_by
    ) THEN
        RAISE EXCEPTION 'business % sells at place % as a vendor; delete the vendor row before making it the operator',
            NEW.operated_by, NEW.id;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER places_check_operator_not_vendor
    BEFORE UPDATE OF operated_by ON directory.places
    FOR EACH ROW EXECUTE FUNCTION directory.check_place_operator_not_vendor();

-- ── Grants ──────────────────────────────────────────────────────────────────
GRANT SELECT, INSERT, UPDATE, DELETE ON directory.place_vendors TO cove_directory;

-- cove_catalog reads directory tables for discovery, as it does
-- place_categories. cove_user follows businesses and places, not vendor links,
-- so it gets nothing here.
GRANT SELECT ON directory.place_vendors TO cove_catalog;
