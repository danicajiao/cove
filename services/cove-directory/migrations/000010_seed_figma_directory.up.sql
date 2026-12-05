-- Seed the businesses and places from the Figma Directory page
-- (danicajiao/cove#503), and update the existing ones to match it.
--
-- New fixed UUIDs follow the earlier seeds:
--   businesses  f1000001-c0ff-0000-0000-000000000008  Patagonia
--               f1000001-c0ff-0000-0000-000000000009  Garage Sale
--               f1000001-c0ff-0000-0000-000000000010  Denver Plant Club
--   places      f2000001-cafe-0000-0000-000000000006  Mango Tree Coffee (Englewood)
--               f2000001-cafe-0000-0000-000000000007  Mango Tree Coffee (Littleton)
--               f2000001-cafe-0000-0000-000000000008  Bonfire Burritos (Wheat Ridge)
--               f2000001-cafe-0000-0000-000000000009  Bonfire Burritos (Golden)
--               f2000001-cafe-0000-0000-000000000010  Garage Sale Vintage (Larimer Square)
--               f2000001-cafe-0000-0000-000000000011  Garage Sale Vintage (Broadway, Nashville)
--               f2000001-cafe-0000-0000-000000000012  Garage Sale Bar (Nashville)
--               f2000001-cafe-0000-0000-000000000013  Denver Plant Club
--               f2000001-cafe-0000-0000-000000000014  Onyx Coffee Lab (Rogers)
--               f2000001-cafe-0000-0000-000000000015  Onyx Coffee Lab (Fayetteville)
--               f2000001-cafe-0000-0000-000000000016  Patagonia Denver
--
-- Place names are the ones the Place Card shows, so a business's places can
-- share a name; the slug and address tell them apart. Addresses and points are
-- each business's public locations.
--
-- Ritual Coffee Roasters, HOMESHAKE and iets franz… are removed in
-- 000011_remove_demo_businesses, after cove-catalog
-- 000011_seed_figma_catalog deletes their items.
--
-- Run order: after 000009_kinds; before cove-catalog 000011_seed_figma_catalog
-- (its items, availability and signals reference these businesses and places).

-- ── Existing businesses ─────────────────────────────────────────────────────
-- Onyx moved its headquarters from Springdale to downtown Rogers.
UPDATE directory.businesses
SET    description = $d$A Northwest Arkansas roaster that publishes what it paid for every coffee it sells.$d$,
       kind        = 'Roaster',
       city        = 'Rogers',
       state       = 'AR',
       zip         = '72756',
       address     = '101 E Walnut Ave',
       location    = ST_Point(-94.1176, 36.3326)::geography,
       updated_at  = now()
WHERE  id = 'f1000001-c0ff-0000-0000-000000000002';

UPDATE directory.businesses
SET    description = $d$A nonprofit-owned roaster whose profits all go to MANNA Worldwide.$d$,
       kind        = 'Roaster',
       city        = 'Englewood',
       state       = 'CO',
       zip         = '80113',
       address     = '3498 S Broadway',
       location    = ST_Point(-104.9877, 39.6527)::geography,
       website_url = 'https://mangotreecoffee.org',
       updated_at  = now()
WHERE  id = 'f1000001-c0ff-0000-0000-000000000006';

UPDATE directory.businesses
SET    description = $d$Breakfast burritos hand-rolled in Golden and Wheat Ridge.$d$,
       kind        = 'Burritos',
       city        = 'Golden',
       state       = 'CO',
       zip         = '80401',
       address     = '2221 Ford St',
       location    = ST_Point(-105.2152, 39.7476)::geography,
       updated_at  = now()
WHERE  id = 'f1000001-c0ff-0000-0000-000000000007';

UPDATE directory.businesses
SET    description = $d$Runs South Pearl Street Farmers Market: 170+ Colorado vendors, Sundays May to November.$d$,
       kind        = 'Events',
       updated_at  = now()
WHERE  id = 'f1000001-c0ff-0000-0000-000000000005';

-- ── New businesses ──────────────────────────────────────────────────────────
INSERT INTO directory.businesses
    (id, name, slug, description, tier, kind, city, state, zip, address, location, website_url)
VALUES
    (
        'f1000001-c0ff-0000-0000-000000000008',
        'Patagonia',
        'patagonia',
        $d$Outdoor apparel built to last, with repairs to keep it in use.$d$,
        'verified_business',
        'Outdoor Apparel',
        'Ventura', 'CA', '93001', '259 W Santa Clara St',
        ST_Point(-119.2950, 34.2780)::geography,
        'https://www.patagonia.com'
    ),
    (
        'f1000001-c0ff-0000-0000-000000000009',
        'Garage Sale',
        'garage-sale',
        $d$Vintage from 40+ vendors, with a full bar and vinyl nights.$d$,
        'verified_business',
        'Vintage & Bar',
        'Denver', 'CO', '80202', '1430 Larimer St',
        ST_Point(-104.9993, 39.7477)::geography,
        'https://garagesalevintage.com'
    ),
    (
        'f1000001-c0ff-0000-0000-000000000010',
        'Denver Plant Club',
        'denver-plant-club',
        $d$Houseplants grown for Denver’s dry, high-altitude air.$d$,
        'verified_business',
        'Plants',
        'Denver', 'CO', '80210', '1876 S Broadway',
        ST_Point(-104.9874, 39.6830)::geography,
        NULL
    )
ON CONFLICT (id) DO NOTHING;

-- ── Places ──────────────────────────────────────────────────────────────────
-- kind overrides the type's label on the Place Card; NULL shows the type's.
INSERT INTO directory.places
    (id, operated_by, name, description, slug, type, kind, city, state, zip, address, location)
VALUES
    (
        'f2000001-cafe-0000-0000-000000000006', 'f1000001-c0ff-0000-0000-000000000006',
        'Mango Tree Coffee',
        $d$Café and roastery on South Broadway in Englewood.$d$,
        'mango-tree-coffee-englewood', 'cafe', NULL,
        'Englewood', 'CO', '80113', '3498 S Broadway',
        ST_Point(-104.9877, 39.6527)::geography
    ),
    (
        'f2000001-cafe-0000-0000-000000000007', 'f1000001-c0ff-0000-0000-000000000006',
        'Mango Tree Coffee',
        $d$Café on South Prince Street in downtown Littleton.$d$,
        'mango-tree-coffee-littleton', 'cafe', NULL,
        'Littleton', 'CO', '80120', '5624 S Prince St',
        ST_Point(-105.0160, 39.6140)::geography
    ),
    (
        'f2000001-cafe-0000-0000-000000000008', 'f1000001-c0ff-0000-0000-000000000007',
        'Bonfire Burritos',
        $d$Breakfast burritos hand-rolled to order in Wheat Ridge.$d$,
        'bonfire-burritos-wheat-ridge', 'restaurant', NULL,
        'Wheat Ridge', 'CO', '80033', '4001 Clear Creek Dr',
        ST_Point(-105.1428, 39.7716)::geography
    ),
    (
        'f2000001-cafe-0000-0000-000000000009', 'f1000001-c0ff-0000-0000-000000000007',
        'Bonfire Burritos',
        $d$Breakfast burritos hand-rolled to order in Golden.$d$,
        'bonfire-burritos-golden', 'restaurant', NULL,
        'Golden', 'CO', '80401', '2221 Ford St',
        ST_Point(-105.2152, 39.7476)::geography
    ),
    (
        'f2000001-cafe-0000-0000-000000000010', 'f1000001-c0ff-0000-0000-000000000009',
        'Garage Sale Vintage',
        $d$Vintage from 40+ local vendors, with a taco and tequila bar.$d$,
        'garage-sale-vintage-larimer-square', 'shop', 'Vintage & Bar',
        'Denver', 'CO', '80202', '1430 Larimer St',
        ST_Point(-104.9993, 39.7477)::geography
    ),
    (
        'f2000001-cafe-0000-0000-000000000011', 'f1000001-c0ff-0000-0000-000000000009',
        'Garage Sale Vintage',
        $d$Vintage from local vendors at Fifth + Broadway, with a taco and tequila bar.$d$,
        'garage-sale-vintage-broadway-nashville', 'shop', 'Vintage & Bar',
        'Nashville', 'TN', '37203', '5040 Broadway Pl, Suite 108-A',
        ST_Point(-86.7778, 36.1606)::geography
    ),
    (
        'f2000001-cafe-0000-0000-000000000012', 'f1000001-c0ff-0000-0000-000000000009',
        'Garage Sale Bar',
        $d$Vintage racks from vendors around the country, with a cocktail bar.$d$,
        'garage-sale-bar-nashville', 'bar', 'Vintage & Bar',
        'Nashville', 'TN', '37203', '5040 Broadway Pl, Suite 108-B',
        ST_Point(-86.7777, 36.1605)::geography
    ),
    (
        'f2000001-cafe-0000-0000-000000000013', 'f1000001-c0ff-0000-0000-000000000010',
        'Denver Plant Club',
        $d$Houseplants, fair-trade planters and workshops on South Broadway.$d$,
        'denver-plant-club', 'shop', NULL,
        'Denver', 'CO', '80210', '1876 S Broadway',
        ST_Point(-104.9874, 39.6830)::geography
    ),
    (
        'f2000001-cafe-0000-0000-000000000014', 'f1000001-c0ff-0000-0000-000000000002',
        'Onyx Coffee Lab',
        $d$Onyx’s headquarters café in downtown Rogers.$d$,
        'onyx-coffee-lab-rogers', 'cafe', NULL,
        'Rogers', 'AR', '72756', '101 E Walnut Ave',
        ST_Point(-94.1176, 36.3326)::geography
    ),
    (
        'f2000001-cafe-0000-0000-000000000015', 'f1000001-c0ff-0000-0000-000000000002',
        'Onyx Coffee Lab',
        $d$Café on North Gregg Avenue in Fayetteville.$d$,
        'onyx-coffee-lab-fayetteville', 'cafe', NULL,
        'Fayetteville', 'AR', '72703', '2418 N Gregg Ave',
        ST_Point(-94.1700, 36.0898)::geography
    ),
    (
        'f2000001-cafe-0000-0000-000000000016', 'f1000001-c0ff-0000-0000-000000000008',
        'Patagonia',
        $d$Patagonia’s Denver store on Walnut Street in RiNo.$d$,
        'patagonia-denver', 'shop', 'Store',
        'Denver', 'CO', '80205', '2600 Walnut St',
        ST_Point(-104.9858, 39.7598)::geography
    )
ON CONFLICT (id) DO NOTHING;
