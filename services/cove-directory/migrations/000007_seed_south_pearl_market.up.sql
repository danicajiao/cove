-- Seed South Pearl Street Market (#465): the first market, run by Jarman and
-- Co, with Mango Tree Coffee and Bonfire Burritos as vendors. This is the worked
-- example in docs/DATA_MODEL.md ("Markets and vendors").
--
-- Fixed UUIDs follow the earlier seeds so other seeds and tests can refer to
-- them:
--   businesses  f1000001-c0ff-0000-0000-000000000005  Jarman and Co
--               f1000001-c0ff-0000-0000-000000000006  Mango Tree Coffee
--               f1000001-c0ff-0000-0000-000000000007  Bonfire Burritos
--   places      f2000001-cafe-0000-0000-000000000005  South Pearl Street Market
--
-- Not stored, for lack of a column:
--   - Jarman and Co's business type ("Events"). Businesses have no type column;
--     whether they get one is an open product decision.
--   - The market's hours and season (Sundays 9am to 1pm, May to November).
--     Places have no hours column, so they are in the description.
--
-- Mango Tree Coffee and Bonfire Burritos get no places of their own here: only
-- the market is seeded. Their cafés and restaurants can come in a later seed
-- under the next f2000001-cafe-… IDs.
--
-- Run order: after 000006_place_vendors, and before cove-catalog
-- 000009_seed_south_pearl_market (its items, availability and signal reference
-- these businesses and the market).

-- ── Businesses ──────────────────────────────────────────────────────────────
INSERT INTO directory.businesses (id, name, slug, description, tier, city, state, website_url)
VALUES (
    'f1000001-c0ff-0000-0000-000000000005',
    'Jarman and Co',
    'jarman-and-co',
    $d$Denver events company that organizes South Pearl Street Market, a Sunday farmers market in Platt Park.$d$,
    'verified_business',
    'Denver',
    'CO',
    'https://jarmanandcoevents.com'
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO directory.businesses (id, name, slug, description, tier, city, state)
VALUES (
    'f1000001-c0ff-0000-0000-000000000006',
    'Mango Tree Coffee',
    'mango-tree-coffee',
    $d$Coffee roaster selling whole bean coffee and cold brew at South Pearl Street Market on Sundays.$d$,
    'verified_business',
    'Englewood',
    'CO'
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO directory.businesses (id, name, slug, description, tier, city, state)
VALUES (
    'f1000001-c0ff-0000-0000-000000000007',
    'Bonfire Burritos',
    'bonfire-burritos',
    $d$Burrito maker selling at South Pearl Street Market on Sundays.$d$,
    'verified_business',
    'Denver',
    'CO'
)
ON CONFLICT (id) DO NOTHING;

-- ── The market ──────────────────────────────────────────────────────────────
-- The market fills the 1400 and 1500 blocks of S Pearl St. Its point is the
-- middle of that stretch, at E Florida Ave and S Pearl St.
INSERT INTO directory.places
    (id, operated_by, name, description, slug, type, city, state, zip, address, location, website_url)
VALUES (
    'f2000001-cafe-0000-0000-000000000005',
    'f1000001-c0ff-0000-0000-000000000005',
    'South Pearl Street Market',
    $d$Farmers market on Sundays from 9am to 1pm, May to November, selling food grown, raised or made in Colorado.$d$,
    'south-pearl-street-market',
    'market',
    'Denver',
    'CO',
    '80210',
    '1400 and 1500 blocks of S Pearl St, between E Iowa Ave and E Arkansas Ave',
    ST_Point(-104.9806, 39.6892)::geography,
    'https://southpearlstreet.com'
)
ON CONFLICT (id) DO NOTHING;

-- ── Vendors ─────────────────────────────────────────────────────────────────
INSERT INTO directory.place_vendors (business_id, place_id, schedule)
VALUES
    ('f1000001-c0ff-0000-0000-000000000006', 'f2000001-cafe-0000-0000-000000000005', 'Sundays'),
    ('f1000001-c0ff-0000-0000-000000000007', 'f2000001-cafe-0000-0000-000000000005', 'Sundays')
ON CONFLICT (business_id, place_id) DO NOTHING;
