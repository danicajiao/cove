-- Reverse 000011_seed_figma_catalog. Roll back cove-directory
-- 000011_remove_demo_businesses first (it restores the demo businesses these
-- items need), and this before cove-directory 000010_seed_figma_directory.
--
-- Favorites of the new items cascade with them. Favorites and activity that
-- pointed at the demo items are gone for good.

-- ── New items, their availability and activity ──────────────────────────────
DELETE FROM catalog.availability
WHERE  item_id BETWEEN 'f3000001-1234-0000-0000-000000000008' AND 'f3000001-1234-0000-0000-000000000032'
   OR  place_id BETWEEN 'f2000001-cafe-0000-0000-000000000006' AND 'f2000001-cafe-0000-0000-000000000016';

DELETE FROM profile.activity
WHERE  item_id BETWEEN 'f3000001-1234-0000-0000-000000000008' AND 'f3000001-1234-0000-0000-000000000032';

DELETE FROM catalog.items
WHERE  id BETWEEN 'f3000001-1234-0000-0000-000000000008' AND 'f3000001-1234-0000-0000-000000000032';

-- ── Existing items back to 000009_seed_south_pearl_market ───────────────────
UPDATE catalog.items
SET    name = 'Mafafas beans', price_cents = 1800, sale_price_cents = NULL
WHERE  id = 'f3000001-1234-0000-0000-000000000005';

UPDATE catalog.items
SET    price_cents = 500
WHERE  id = 'f3000001-1234-0000-0000-000000000006';

-- ── Signals ─────────────────────────────────────────────────────────────────
DELETE FROM catalog.entity_signals
WHERE  id BETWEEN 'f6000001-5160-0000-0000-000000000002' AND 'f6000001-5160-0000-0000-000000000011';

DELETE FROM catalog.signals
WHERE  id BETWEEN 'f5000001-5160-0000-0000-000000000002' AND 'f5000001-5160-0000-0000-000000000007';

-- ── The demo items, as 000005, 000006 and 000007 seeded them ────────────────
-- With the column and listing-source names from 000008_businesses.

INSERT INTO catalog.items (id, business_id, category_id, name, description, price_cents, attributes, details)
SELECT
    'f3000001-1234-0000-0000-000000000001',
    'f1000001-c0ff-0000-0000-000000000001',
    id,
    'Colombia Familia Montano',
    $d$Carefully roasted by Ritual Coffee Roasters. Grown by Familia Montano in the Huila Department of Colombia using a Fully Washed process. Tasting notes: bing cherries, sugarcane, milk chocolate, and citrus.$d$,
    2300,
    $j${"roastery": "Ritual Coffee Roasters", "process": "Fully Washed", "origin_country": "Colombia", "producer": "Familia Montano", "region": "Palermo, Huila"}$j$::jsonb,
    $j${"about": "Both internationally renowned and a local favorite, Ritual Coffee is a fully independent, woman-owned coffee sourcing and roasting company. Pioneer of the specialty coffee movement on Valencia Street in San Francisco since 2005.", "origin": [{"title": "Country", "content": "Colombia"}, {"title": "Variety", "content": "Colombia, Castillo"}, {"title": "Producer", "content": "Familia Montano"}, {"title": "Region", "content": "Palermo, Huila"}, {"title": "Process", "content": "Fully Washed"}]}$j$::jsonb
FROM catalog.categories WHERE path = 'food.coffee.whole_bean'
ON CONFLICT (id) DO NOTHING;

INSERT INTO catalog.items (id, business_id, category_id, name, description, price_cents, attributes, details)
SELECT
    'f3000001-1234-0000-0000-000000000002',
    'f1000001-c0ff-0000-0000-000000000002',
    id,
    'Southern Weather Blend',
    $d$Blended and roasted by Onyx Coffee Lab. Features coffees from Colombia and Ethiopia with notes of milk chocolate, plum, candied walnuts, and juicy citrus acidity.$d$,
    2300,
    $j${"roastery": "Onyx Coffee Lab", "process": "Fully Washed", "origin_country": "Colombia, Ethiopia", "altitude_m": 1850}$j$::jsonb,
    $j${"about": "Onyx Coffee Lab is built on direct relationships with farms. Set on the East side of Springdale, Arkansas, it is a passion project from owners Jon and Andrea, committed to organic practices and ethical trading.", "origin": [{"title": "Country", "content": "Colombia, Ethiopia"}, {"title": "Process", "content": "Fully Washed"}, {"title": "Altitude", "content": "1850m"}, {"title": "Producer", "content": "Various Small Holder Producers"}]}$j$::jsonb
FROM catalog.categories WHERE path = 'food.coffee.whole_bean'
ON CONFLICT (id) DO NOTHING;

INSERT INTO catalog.items (id, business_id, category_id, name, description, price_cents, attributes, details)
SELECT
    'f3000001-1234-0000-0000-000000000003',
    'f1000001-c0ff-0000-0000-000000000003',
    id,
    'Balloon Cargo Pant',
    $d$Light and easy Y2K tech pants in a baggy parachute fit. Slouchy at the low drawcord waist and loose through the leg with a gathered drawcord at the hem. 100% Cotton.$d$,
    7500,
    $j${"brand": "iets franz…", "material": "100% Cotton", "fit": "Baggy", "rise": "Low"}$j$::jsonb,
    $j${"about": "Crafting modern athleisure pieces, iets franz… is the go-to for elevated sportswear basics, fresh silhouettes, and technical fabrications.", "specifications": [{"title": "Features", "content": ["Baggy parachute pants", "Low-rise waist"]}, {"title": "Content + Care", "content": ["100% Cotton", "Machine wash", "Imported"]}, {"title": "Size + Fit", "content": ["Rise: 11.5\"", "Inseam: 30\"", "Leg opening: 10\""]}]}$j$::jsonb
FROM catalog.categories WHERE path = 'apparel.unisex.bottoms'
ON CONFLICT (id) DO NOTHING;

INSERT INTO catalog.items (id, business_id, category_id, name, description, price_cents, attributes, details)
SELECT
    'f3000001-1234-0000-0000-000000000004',
    'f1000001-c0ff-0000-0000-000000000004',
    id,
    'Under The Weather',
    $d$HOMESHAKE fifth studio album, written in 2019 during a long period of introspection in Montreal. Includes high-quality download in MP3, FLAC, and more.$d$,
    900,
    $j${"artist": "HOMESHAKE", "album": "Under The Weather", "format": "cassette"}$j$::jsonb,
    $j${"about": "Peter Sagar wrote the majority of Under the Weather in 2019, when he was going through a long, unrelenting period of sadness. The album captures that quiet and restraint.", "tracklist": [{"title": "Wake Up!", "durationSec": 22}, {"title": "Feel Better", "durationSec": 254}, {"title": "Vacuum", "durationSec": 182}]}$j$::jsonb
FROM catalog.categories WHERE path = 'music.recorded.cassette'
ON CONFLICT (id) DO NOTHING;

INSERT INTO catalog.media (id, item_id, media_key, role, sort_order, width, height)
VALUES (
    'f4000001-abcd-0000-0000-000000000001',
    'f3000001-1234-0000-0000-000000000001',
    'images/198bd677d60fe63e71f2364a5b2f8b7f9dc390ab1a835179d37cc2b24a6f5680.webp',
    'primary', 0, 0, 0
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO catalog.media (id, item_id, media_key, role, sort_order, width, height)
VALUES (
    'f4000001-abcd-0000-0000-000000000002',
    'f3000001-1234-0000-0000-000000000002',
    'images/782551befe683f93faab8047495213e78a8d8f5f74a1cf57e727fb09beed34e3.webp',
    'primary', 0, 0, 0
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO catalog.media (id, item_id, media_key, role, sort_order, width, height)
VALUES (
    'f4000001-abcd-0000-0000-000000000003',
    'f3000001-1234-0000-0000-000000000003',
    'images/c700ae97872641c582c4dfdfa3769a0645cbfe4db33203b7e584a8e822a0d6a0.webp',
    'primary', 0, 0, 0
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO catalog.media (id, item_id, media_key, role, sort_order, width, height)
VALUES (
    'f4000001-abcd-0000-0000-000000000004',
    'f3000001-1234-0000-0000-000000000004',
    'images/4b57be3e93a3aadd9df795b69490ef787647c9158b2dfbfdebd2a94c45680924.webp',
    'primary', 0, 0, 0
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO catalog.availability (item_id, place_id, listing_source, listing_url, is_active)
VALUES (
    'f3000001-1234-0000-0000-000000000001',
    'f2000001-cafe-0000-0000-000000000001',
    'business_listed',
    'https://ritualcoffee.com/coffee/colombia-familia-montano',
    true
)
ON CONFLICT (item_id, place_id) DO NOTHING;

INSERT INTO catalog.availability (item_id, place_id, listing_source, listing_url, is_active)
VALUES (
    'f3000001-1234-0000-0000-000000000002',
    'f2000001-cafe-0000-0000-000000000002',
    'business_listed',
    'https://onyxcoffeelab.com/products/southern-weather-blend',
    true
)
ON CONFLICT (item_id, place_id) DO NOTHING;

INSERT INTO catalog.availability (item_id, place_id, listing_source, listing_url, is_active)
VALUES (
    'f3000001-1234-0000-0000-000000000003',
    'f2000001-cafe-0000-0000-000000000003',
    'business_listed',
    'https://www.urbanoutfitters.com/shop/iets-franz-balloon-cargo-pant',
    true
)
ON CONFLICT (item_id, place_id) DO NOTHING;

INSERT INTO catalog.availability (item_id, place_id, listing_source, listing_url, is_active)
VALUES (
    'f3000001-1234-0000-0000-000000000004',
    'f2000001-cafe-0000-0000-000000000004',
    'business_listed',
    'https://homeshake.bandcamp.com/album/under-the-weather',
    true
)
ON CONFLICT (item_id, place_id) DO NOTHING;
