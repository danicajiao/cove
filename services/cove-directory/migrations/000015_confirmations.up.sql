-- Confirmations, claims and upheld reports for verification levels
-- (danicajiao/cove#472). See "Verification levels" in docs/DATA_MODEL.md.
--
-- A page's level is computed on read from these, never stored:
--   Business verified   the page is claimed (a place: it or its operator).
--   Community verified  3 independent confirmations in the last 6 months,
--                       all after the page's latest upheld report.
--   Community added     otherwise.
--
-- directory.confirmations       one row per person per page. Confirming again
--                               updates confirmed_at.
-- directory.independent_confirmations
--                               the confirmations that count. The one place the
--                               independence rules live; cove-catalog reads it
--                               for items.
-- directory.upheld_reports      a report against a page that Cove upheld (the
--                               place closed, a fact was wrong). No moderation
--                               tooling writes it yet: rows are added by hand.
-- claimed_at on businesses and places
--                               when the page was claimed. Set by hand until
--                               claiming ships.
--
-- No foreign keys into other schemas: cove-directory migrates before
-- cove-catalog and cove-user, so on an empty database catalog.items and
-- profile.users don't exist yet. user_id is a profile.users ID and item_id a
-- catalog.items ID, both plain uuids; cove-directory checks the item when it
-- writes a confirmation.
--
-- Run order: after 000014_seed_addresses_and_slugs. Nothing here depends on
-- another service's migration.

SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- ── Claims ──────────────────────────────────────────────────────────────────
ALTER TABLE directory.businesses ADD COLUMN claimed_at timestamptz;
ALTER TABLE directory.places     ADD COLUMN claimed_at timestamptz;

COMMENT ON COLUMN directory.businesses.claimed_at IS
    'When the business claimed its page; NULL when unclaimed. A claimed business, and every place it operates, is Business verified.';
COMMENT ON COLUMN directory.places.claimed_at IS
    'When the place was claimed; NULL when unclaimed. A place is Business verified when it or its operator is claimed.';

-- ── Confirmations ───────────────────────────────────────────────────────────
CREATE TABLE directory.confirmations (
    id                 uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    -- profile.users.id of the person who confirmed.
    user_id            uuid        NOT NULL,
    business_id        uuid        REFERENCES directory.businesses(id) ON DELETE CASCADE,
    place_id           uuid        REFERENCES directory.places(id)     ON DELETE CASCADE,
    -- catalog.items.id; checked by cove-directory when it writes the row.
    item_id            uuid,
    confirmed_at       timestamptz NOT NULL DEFAULT now(),
    -- How it was confirmed. v1 has only the "Confirm details" answer;
    -- visit-backed methods (a check-in, a photo) extend the check later.
    method             text        NOT NULL DEFAULT 'confirm_details',
    -- The person's profile.users.created_at, copied when the row is written.
    -- A view can't join profile.users (it doesn't exist when this migration
    -- runs on an empty database), so account age is settled from this.
    account_created_at timestamptz NOT NULL,
    CONSTRAINT confirmations_one_page_check
        CHECK (num_nonnulls(business_id, place_id, item_id) = 1),
    CONSTRAINT confirmations_method_check
        CHECK (method IN ('confirm_details')),
    -- One row per person per page. NULLs never collide, so each constraint
    -- only bites on rows for its own kind of page.
    CONSTRAINT confirmations_user_business_key UNIQUE (user_id, business_id),
    CONSTRAINT confirmations_user_place_key    UNIQUE (user_id, place_id),
    CONSTRAINT confirmations_user_item_key     UNIQUE (user_id, item_id)
);

CREATE INDEX confirmations_business_idx ON directory.confirmations (business_id, confirmed_at)
    WHERE business_id IS NOT NULL;
CREATE INDEX confirmations_place_idx    ON directory.confirmations (place_id, confirmed_at)
    WHERE place_id IS NOT NULL;
CREATE INDEX confirmations_item_idx     ON directory.confirmations (item_id, confirmed_at)
    WHERE item_id IS NOT NULL;

-- ── The confirmations that count ────────────────────────────────────────────
-- Independent means:
--   - one per person per page (the unique constraints above);
--   - not from an account under 7 days old when it confirmed. Confirming again
--     later, once the account is old enough, makes the row count;
--   - not from the page's creator, and not from a member of the business.
--     Neither exists yet (no provenance, no directory.memberships): add those
--     exclusions here when they do.
-- The 6-month window and upheld reports depend on the page, so readers apply
-- them.
CREATE VIEW directory.independent_confirmations AS
SELECT id, user_id, business_id, place_id, item_id, confirmed_at, method
FROM   directory.confirmations
WHERE  confirmed_at >= account_created_at + interval '7 days';

-- ── Upheld reports ──────────────────────────────────────────────────────────
-- A report Cove upheld against a page. Only confirmations made after a page's
-- latest upheld report count, so the page falls back to Community added until
-- 3 people confirm it again. Each page counts only its own confirmations and
-- reports: a report against a business resets the business page, and one
-- against a place resets that place.
CREATE TABLE directory.upheld_reports (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    business_id uuid        REFERENCES directory.businesses(id) ON DELETE CASCADE,
    place_id    uuid        REFERENCES directory.places(id)     ON DELETE CASCADE,
    -- catalog.items.id, a plain uuid like confirmations.item_id.
    item_id     uuid,
    -- What was wrong, such as "closed" or "wrong hours". Free text for now.
    reason      text,
    upheld_at   timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT upheld_reports_one_page_check
        CHECK (num_nonnulls(business_id, place_id, item_id) = 1)
);

CREATE INDEX upheld_reports_business_idx ON directory.upheld_reports (business_id, upheld_at)
    WHERE business_id IS NOT NULL;
CREATE INDEX upheld_reports_place_idx    ON directory.upheld_reports (place_id, upheld_at)
    WHERE place_id IS NOT NULL;
CREATE INDEX upheld_reports_item_idx     ON directory.upheld_reports (item_id, upheld_at)
    WHERE item_id IS NOT NULL;

-- ── Grants ──────────────────────────────────────────────────────────────────
-- Columns added to businesses and places are covered by their table grants.
GRANT SELECT, INSERT, UPDATE, DELETE ON directory.confirmations  TO cove_directory;
GRANT SELECT, INSERT, UPDATE, DELETE ON directory.upheld_reports TO cove_directory;
GRANT SELECT ON directory.independent_confirmations              TO cove_directory;

-- cove-catalog returns item verification (danicajiao/cove#473) from the same
-- rules: it reads the view, the item's upheld reports and whether the caller
-- has confirmed.
GRANT SELECT ON directory.confirmations, directory.independent_confirmations,
                directory.upheld_reports TO cove_catalog;
