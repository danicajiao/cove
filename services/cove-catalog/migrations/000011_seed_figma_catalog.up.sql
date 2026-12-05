-- Seed the signals and items from the Figma Directory and Catalog pages
-- (danicajiao/cove#503), and remove the demo items they replace.
--
-- New fixed UUIDs follow the earlier seeds:
--   signals         f5000001-5160-0000-0000-000000000002 … 007
--   entity_signals  f6000001-5160-0000-0000-000000000002 … 011
--   items           f3000001-1234-0000-0000-000000000008 … 032
--
-- Business and place UUIDs are hardcoded (seeded by cove-directory
-- 000003_seed_producers, 000007_seed_south_pearl_market and
-- 000010_seed_figma_directory). Category UUIDs are looked up by path.
--
-- Items whose maker isn't known (Figma's "Other") belong to the fallback
-- business Other. Secondhand items of a brand that isn't a business have no
-- maker and carry the brand.
--
-- Run order: after cove-directory 000010_seed_figma_directory; before
-- cove-directory 000011_remove_demo_businesses (which needs the demo items
-- gone).

-- ── Remove the demo items ───────────────────────────────────────────────────
-- Colombia Familia Montano (Ritual), Southern Weather Blend (Onyx), Balloon
-- Cargo Pant (iets franz…) and Under The Weather (HOMESHAKE). Their media,
-- signals and favorites cascade. Availability (ON DELETE RESTRICT) and
-- activity (no ON DELETE) are deleted first.
DELETE FROM profile.activity
WHERE  item_id IN (
           'f3000001-1234-0000-0000-000000000001',
           'f3000001-1234-0000-0000-000000000002',
           'f3000001-1234-0000-0000-000000000003',
           'f3000001-1234-0000-0000-000000000004'
       );

DELETE FROM catalog.availability
WHERE  item_id IN (
           'f3000001-1234-0000-0000-000000000001',
           'f3000001-1234-0000-0000-000000000002',
           'f3000001-1234-0000-0000-000000000003',
           'f3000001-1234-0000-0000-000000000004'
       );

DELETE FROM catalog.items
WHERE  id IN (
           'f3000001-1234-0000-0000-000000000001',
           'f3000001-1234-0000-0000-000000000002',
           'f3000001-1234-0000-0000-000000000003',
           'f3000001-1234-0000-0000-000000000004'
       );

-- ── Signals ─────────────────────────────────────────────────────────────────
-- Each name is already the chip label, so short_name stays NULL (clients fall
-- back to name). All are staff-checked claims, not third-party certifications.
INSERT INTO catalog.signals (id, code, name, description, verification_method, weight, has_expiry)
VALUES
    (
        'f5000001-5160-0000-0000-000000000002',
        'transparent_pricing',
        'Transparent Pricing',
        $d$Publishes what it paid the farm or importer for every coffee it sells. Verified against the business's published price reports.$d$,
        'manual_review', 2, false
    ),
    (
        'f5000001-5160-0000-0000-000000000003',
        'nonprofit_owned',
        'Nonprofit Owned',
        $d$Owned by a registered nonprofit. Verified against the owner's IRS tax-exempt status.$d$,
        'manual_review', 2, false
    ),
    (
        'f5000001-5160-0000-0000-000000000004',
        'profits_to_charity',
        'Profits to Charity',
        $d$Gives all of its profits to a named charity. Verified through staff-reviewed attestation.$d$,
        'manual_review', 1, false
    ),
    (
        'f5000001-5160-0000-0000-000000000005',
        'pasture_raised_eggs',
        'Pasture-Raised Eggs',
        $d$Cooks only with pasture-raised eggs. Verified through staff-reviewed supplier attestation.$d$,
        'manual_review', 1, false
    ),
    (
        'f5000001-5160-0000-0000-000000000006',
        'secondhand',
        'Secondhand',
        $d$Sells mostly secondhand and vintage goods, keeping them in use. Declared by the business.$d$,
        'manual_review', 1, false
    ),
    (
        'f5000001-5160-0000-0000-000000000007',
        'anti_fast_fashion',
        'Anti Fast Fashion',
        $d$Sells no new fast-fashion clothing. Verified through staff review of the business's stock.$d$,
        'manual_review', 1, false
    )
ON CONFLICT (id) DO NOTHING;

-- On each business, verified. Signals seeded without fixed IDs are looked up
-- by code.
INSERT INTO catalog.entity_signals (id, signal_id, business_id, status, verified_at)
SELECT v.id::uuid, s.id, v.business_id::uuid, 'verified', now()
FROM (VALUES
    ('f6000001-5160-0000-0000-000000000002', 'b_corp',              'f1000001-c0ff-0000-0000-000000000008'),  -- Patagonia
    ('f6000001-5160-0000-0000-000000000003', 'one_pct_planet',      'f1000001-c0ff-0000-0000-000000000008'),
    ('f6000001-5160-0000-0000-000000000004', 'b_corp',              'f1000001-c0ff-0000-0000-000000000002'),  -- Onyx Coffee Lab
    ('f6000001-5160-0000-0000-000000000005', 'transparent_pricing', 'f1000001-c0ff-0000-0000-000000000002'),
    ('f6000001-5160-0000-0000-000000000006', 'nonprofit_owned',     'f1000001-c0ff-0000-0000-000000000006'),  -- Mango Tree Coffee
    ('f6000001-5160-0000-0000-000000000007', 'profits_to_charity',  'f1000001-c0ff-0000-0000-000000000006'),
    ('f6000001-5160-0000-0000-000000000008', 'pasture_raised_eggs', 'f1000001-c0ff-0000-0000-000000000007'),  -- Bonfire Burritos
    ('f6000001-5160-0000-0000-000000000009', 'secondhand',          'f1000001-c0ff-0000-0000-000000000009'),  -- Garage Sale
    ('f6000001-5160-0000-0000-000000000010', 'anti_fast_fashion',   'f1000001-c0ff-0000-0000-000000000009'),
    ('f6000001-5160-0000-0000-000000000011', 'fair_trade',          'f1000001-c0ff-0000-0000-000000000010')   -- Denver Plant Club
) AS v(id, code, business_id)
JOIN catalog.signals s ON s.code = v.code
ON CONFLICT (id) DO NOTHING;

-- ── Existing items ──────────────────────────────────────────────────────────
UPDATE catalog.items
SET    name = 'Mafafas, Mexico', price_cents = 2000, sale_price_cents = 1800
WHERE  id = 'f3000001-1234-0000-0000-000000000005';

UPDATE catalog.items
SET    price_cents = 400
WHERE  id = 'f3000001-1234-0000-0000-000000000006';

-- ── New items ───────────────────────────────────────────────────────────────
-- Names keep Figma's curly quotes and apostrophes.
INSERT INTO catalog.items (id, business_id, brand, category_id, name, description, price_cents, sale_price_cents)
SELECT v.id::uuid, v.business_id::uuid, v.brand, c.id, v.name, v.description, v.price_cents, v.sale_price_cents
FROM (VALUES
    -- Mango Tree Coffee
    ('f3000001-1234-0000-0000-000000000008', 'f1000001-c0ff-0000-0000-000000000006', NULL, 'food.coffee.whole_bean',
     'Mango Tree Blend', $d$House blend roasted by Mango Tree Coffee in Englewood.$d$, 2000, 1800),
    ('f3000001-1234-0000-0000-000000000009', 'f1000001-c0ff-0000-0000-000000000006', NULL, 'apparel.unisex.tops',
     'Mango Tree Hoodie', $d$Pullover hoodie with the Mango Tree Coffee logo.$d$, 3900, NULL),
    -- Bonfire Burritos
    ('f3000001-1234-0000-0000-000000000010', 'f1000001-c0ff-0000-0000-000000000007', NULL, 'eat_drink.latin',
     'Green Chile Burrito', $d$Breakfast burrito smothered in Bonfire Burritos' green chile.$d$, 1100, NULL),
    ('f3000001-1234-0000-0000-000000000011', 'f1000001-c0ff-0000-0000-000000000007', NULL, 'eat_drink.latin',
     'Bonasaurus Burrito', $d$Breakfast burrito from Bonfire Burritos, hand-rolled to order.$d$, 1000, NULL),
    ('f3000001-1234-0000-0000-000000000012', 'f1000001-c0ff-0000-0000-000000000007', NULL, 'eat_drink.latin',
     'The Classic', $d$Bonfire Burritos' classic breakfast burrito with eggs, potatoes and cheese.$d$, 1200, NULL),
    -- Sold at Garage Sale: makers unknown (Other) or brands that aren't businesses
    ('f3000001-1234-0000-0000-000000000013', 'f1000001-c0ff-0000-0000-000000000000', NULL, 'apparel.womens.tops',
     'Serena Lace Trim Cami', $d$Vintage camisole with a lace trim, from a Garage Sale vendor.$d$, 3900, NULL),
    ('f3000001-1234-0000-0000-000000000014', NULL, 'Levi’s', 'apparel.unisex.bottoms',
     'Levi’s 501 Jeans', $d$Secondhand Levi's 501 straight-leg jeans, from a Garage Sale vendor.$d$, 6800, NULL),
    ('f3000001-1234-0000-0000-000000000015', NULL, 'Free People', 'apparel.womens.outerwear',
     'Fringe Out Vegan Suede Jacket', $d$Secondhand Free People fringed jacket in vegan suede, from a Garage Sale vendor.$d$, 12000, NULL),
    ('f3000001-1234-0000-0000-000000000016', NULL, 'Pink Floyd', 'apparel.womens.tops',
     '1994 Corset Tee', $d$Secondhand Pink Floyd corset tee, from a Garage Sale vendor.$d$, 4500, NULL),
    ('f3000001-1234-0000-0000-000000000017', NULL, 'Tony Lama', 'apparel.accessories.shoes',
     '1911 Canyon Western Boot', $d$Secondhand Tony Lama leather western boots, from a Garage Sale vendor.$d$, 14000, NULL),
    ('f3000001-1234-0000-0000-000000000018', 'f1000001-c0ff-0000-0000-000000000000', NULL, 'apparel.accessories.scarves',
     'Silk Scarf', $d$Vintage printed silk scarf, from a Garage Sale vendor.$d$, 2800, NULL),
    ('f3000001-1234-0000-0000-000000000019', 'f1000001-c0ff-0000-0000-000000000000', NULL, 'apparel.unisex.outerwear',
     'Wool Varsity Jacket', $d$Vintage wool varsity jacket, from a Garage Sale vendor.$d$, 9500, NULL),
    ('f3000001-1234-0000-0000-000000000020', NULL, 'Fleetwood Mac', 'music.recorded.vinyl',
     '‘Rumours’ LP', $d$Secondhand vinyl copy of Fleetwood Mac's 1977 album.$d$, 3000, NULL),
    -- Denver Plant Club
    ('f3000001-1234-0000-0000-000000000021', 'f1000001-c0ff-0000-0000-000000000010', NULL, 'plants.indoor.tropicals',
     'Monstera ‘Peru’', $d$Monstera with thick, textured leaves, grown by Denver Plant Club.$d$, 2300, NULL),
    ('f3000001-1234-0000-0000-000000000022', 'f1000001-c0ff-0000-0000-000000000010', NULL, 'plants.indoor.tropicals',
     'Schefflera ‘Trinette’', $d$Variegated umbrella plant, grown by Denver Plant Club.$d$, 1800, NULL),
    ('f3000001-1234-0000-0000-000000000023', 'f1000001-c0ff-0000-0000-000000000010', NULL, 'plants.indoor.tropicals',
     'Tradescantia ‘Tricolor’', $d$Trailing wandering dude with pink, green and white leaves, grown by Denver Plant Club.$d$, 2800, NULL),
    ('f3000001-1234-0000-0000-000000000024', 'f1000001-c0ff-0000-0000-000000000010', NULL, 'art.prints',
     'DPC Die Cut Sticker', $d$Die-cut vinyl sticker with the Denver Plant Club logo.$d$, 400, NULL),
    -- Onyx Coffee Lab
    ('f3000001-1234-0000-0000-000000000025', 'f1000001-c0ff-0000-0000-000000000002', NULL, 'food.coffee.whole_bean',
     'Monarch', $d$Dark roast blend from Onyx Coffee Lab.$d$, 2400, NULL),
    ('f3000001-1234-0000-0000-000000000026', 'f1000001-c0ff-0000-0000-000000000002', NULL, 'food.coffee.whole_bean',
     'Southern Weather', $d$Onyx Coffee Lab's year-round blend of Colombian and Ethiopian coffees, with notes of milk chocolate and citrus.$d$, 2100, NULL),
    ('f3000001-1234-0000-0000-000000000027', 'f1000001-c0ff-0000-0000-000000000002', NULL, 'food.coffee.whole_bean',
     'Geometry', $d$Light roast blend from Onyx Coffee Lab.$d$, 2300, NULL),
    ('f3000001-1234-0000-0000-000000000028', 'f1000001-c0ff-0000-0000-000000000002', NULL, 'food.coffee.whole_bean',
     'Tropical Weather', $d$Fruit-forward blend from Onyx Coffee Lab.$d$, 2200, NULL),
    -- Patagonia
    ('f3000001-1234-0000-0000-000000000029', 'f1000001-c0ff-0000-0000-000000000008', NULL, 'apparel.unisex.outerwear',
     'Better Sweater Fleece Jacket', $d$Sweater-knit fleece jacket from Patagonia, made with recycled polyester.$d$, 16900, NULL),
    ('f3000001-1234-0000-0000-000000000030', 'f1000001-c0ff-0000-0000-000000000008', NULL, 'apparel.unisex.outerwear',
     'Nano Puff Jacket', $d$Lightweight insulated jacket from Patagonia, with a recycled shell.$d$, 23900, NULL),
    ('f3000001-1234-0000-0000-000000000031', 'f1000001-c0ff-0000-0000-000000000008', NULL, 'apparel.unisex.outerwear',
     'Down Sweater', $d$Patagonia's lightweight down jacket, with Responsible Down Standard down.$d$, 27900, NULL),
    ('f3000001-1234-0000-0000-000000000032', 'f1000001-c0ff-0000-0000-000000000008', NULL, 'apparel.unisex.bottoms',
     'Baggies Shorts', $d$Quick-drying nylon shorts from Patagonia, for water and trail.$d$, 6900, NULL)
) AS v(id, business_id, brand, path, name, description, price_cents, sale_price_cents)
JOIN catalog.categories c ON c.path = v.path::ltree
ON CONFLICT (id) DO NOTHING;

-- A category path that doesn't exist would drop its item silently in the join
-- above; stop instead.
DO $$
DECLARE
    n integer;
BEGIN
    SELECT count(*) INTO n FROM catalog.items
    WHERE  id BETWEEN 'f3000001-1234-0000-0000-000000000008' AND 'f3000001-1234-0000-0000-000000000032';
    IF n <> 25 THEN
        RAISE EXCEPTION 'expected 25 Figma items, found %: check the category paths', n;
    END IF;
END
$$;

-- ── Availability ────────────────────────────────────────────────────────────
-- Each business's items are available at every place it operates: Onyx's at
-- both cafés and its online store. The South Pearl Street Market rows from
-- 000009 stay.
INSERT INTO catalog.availability (item_id, place_id, listing_source, is_active)
SELECT i.id, p.id, 'business_listed', true
FROM   catalog.items     i
JOIN   directory.places  p ON p.operated_by = i.business_id
WHERE  i.id IN (
           'f3000001-1234-0000-0000-000000000005',  -- Mafafas, Mexico
           'f3000001-1234-0000-0000-000000000006',  -- Cold Brew
           'f3000001-1234-0000-0000-000000000007',  -- Chupacabra Burrito
           'f3000001-1234-0000-0000-000000000008', 'f3000001-1234-0000-0000-000000000009',
           'f3000001-1234-0000-0000-000000000010', 'f3000001-1234-0000-0000-000000000011',
           'f3000001-1234-0000-0000-000000000012',
           'f3000001-1234-0000-0000-000000000021', 'f3000001-1234-0000-0000-000000000022',
           'f3000001-1234-0000-0000-000000000023', 'f3000001-1234-0000-0000-000000000024',
           'f3000001-1234-0000-0000-000000000025', 'f3000001-1234-0000-0000-000000000026',
           'f3000001-1234-0000-0000-000000000027', 'f3000001-1234-0000-0000-000000000028',
           'f3000001-1234-0000-0000-000000000029', 'f3000001-1234-0000-0000-000000000030',
           'f3000001-1234-0000-0000-000000000031', 'f3000001-1234-0000-0000-000000000032'
       )
ON CONFLICT (item_id, place_id) DO NOTHING;

-- Garage Sale's items are listed by the shop, not their makers, and only at
-- Larimer Square.
INSERT INTO catalog.availability (item_id, place_id, listing_source, is_active)
SELECT i.id, 'f2000001-cafe-0000-0000-000000000010', 'place_listed', true
FROM   catalog.items i
WHERE  i.id BETWEEN 'f3000001-1234-0000-0000-000000000013' AND 'f3000001-1234-0000-0000-000000000020'
ON CONFLICT (item_id, place_id) DO NOTHING;
