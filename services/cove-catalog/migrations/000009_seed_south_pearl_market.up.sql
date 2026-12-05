-- Seed the catalog side of South Pearl Street Market (#465): the Colorado-grown
-- signal on Jarman and Co, the market's operator, and the three vendor items
-- available at the market.
--
-- Fixed UUIDs follow the earlier seeds so other seeds and tests can refer to
-- them:
--   signals         f5000001-5160-0000-0000-000000000001  colorado_grown
--   entity_signals  f6000001-5160-0000-0000-000000000001  colorado_grown on Jarman and Co
--   items           f3000001-1234-0000-0000-000000000005  Mafafas beans (Mango Tree Coffee)
--                   f3000001-1234-0000-0000-000000000006  Cold Brew (Mango Tree Coffee)
--                   f3000001-1234-0000-0000-000000000007  Chupacabra Burrito (Bonfire Burritos)
--
-- Business and place UUIDs are hardcoded (seeded by cove-directory
-- 000007_seed_south_pearl_market). Category UUIDs are looked up by path.
--
-- Run order: after cove-directory 000007_seed_south_pearl_market.

-- ── Signal: Colorado-grown ──────────────────────────────────────────────────
-- A market's sourcing rule, not a certification: staff check the market's
-- published rules, so it is manual_review at baseline weight.
INSERT INTO catalog.signals (id, code, name, description, verification_method, weight, has_expiry)
VALUES (
    'f5000001-5160-0000-0000-000000000001',
    'colorado_grown',
    'Colorado-grown',
    $d$A market sourcing rule: everything sold is grown, raised or made in Colorado or a bordering county. Verified against the market's published rules.$d$,
    'manual_review',
    1,
    false
)
ON CONFLICT (id) DO NOTHING;

-- On the operator: the market page shows its operator's signals.
INSERT INTO catalog.entity_signals (id, signal_id, business_id, status, verified_at, verified_via)
VALUES (
    'f6000001-5160-0000-0000-000000000001',
    'f5000001-5160-0000-0000-000000000001',
    'f1000001-c0ff-0000-0000-000000000005',
    'verified',
    now(),
    'https://southpearlstreet.com'
)
ON CONFLICT (id) DO NOTHING;

-- ── Items ───────────────────────────────────────────────────────────────────
INSERT INTO catalog.items (id, business_id, category_id, name, description, price_cents)
SELECT
    'f3000001-1234-0000-0000-000000000005',
    'f1000001-c0ff-0000-0000-000000000006',
    id,
    'Mafafas beans',
    $d$Whole bean coffee roasted by Mango Tree Coffee.$d$,
    1800
FROM catalog.categories WHERE path = 'food.coffee.whole_bean'
ON CONFLICT (id) DO NOTHING;

INSERT INTO catalog.items (id, business_id, category_id, name, description, price_cents)
SELECT
    'f3000001-1234-0000-0000-000000000006',
    'f1000001-c0ff-0000-0000-000000000006',
    id,
    'Cold Brew',
    $d$Cold brew coffee from Mango Tree Coffee.$d$,
    500
FROM catalog.categories WHERE path = 'food.coffee.cold_brew'
ON CONFLICT (id) DO NOTHING;

INSERT INTO catalog.items (id, business_id, category_id, name, description, price_cents)
SELECT
    'f3000001-1234-0000-0000-000000000007',
    'f1000001-c0ff-0000-0000-000000000007',
    id,
    'Chupacabra Burrito',
    $d$Burrito from Bonfire Burritos, made to order at the market.$d$,
    1200
FROM catalog.categories WHERE path = 'eat_drink.latin'
ON CONFLICT (id) DO NOTHING;

-- ── Availability at the market ──────────────────────────────────────────────
-- Each vendor lists the items it brings, so the rows are business_listed.
INSERT INTO catalog.availability (item_id, place_id, listing_source, is_active)
VALUES
    ('f3000001-1234-0000-0000-000000000005', 'f2000001-cafe-0000-0000-000000000005', 'business_listed', true),
    ('f3000001-1234-0000-0000-000000000006', 'f2000001-cafe-0000-0000-000000000005', 'business_listed', true),
    ('f3000001-1234-0000-0000-000000000007', 'f2000001-cafe-0000-0000-000000000005', 'business_listed', true)
ON CONFLICT (item_id, place_id) DO NOTHING;
