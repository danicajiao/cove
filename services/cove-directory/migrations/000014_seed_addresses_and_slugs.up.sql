-- Correct the seeded addresses and give every place a slug in one format
-- (danicajiao/cove#524).
--
-- Addresses and map points were checked against Google Maps in December 2026.
-- Points are Google's pins, to 5 decimal places (about 1 m).
--
-- Place slugs: <place name>-<city>-<last 4 hex of the place's UUID>.
--   - Place name, not business name: Jarman and Co runs South Pearl Street
--     Market, and Garage Sale runs both a shop and a bar in Nashville.
--   - City as people know it, lowercased with spaces as hyphens. Online
--     places use "online".
--   - The end of the UUID, because seeded IDs all start f2000001 and
--     time-ordered UUIDs start with a timestamp.
--   - A slug is set once and doesn't follow later name or address changes.
--
-- Notable corrections:
--   0010  Garage Sale Vintage, Denver: 1430 → 1445 Larimer St, Ste A.
--   0011  Garage Sale Vintage, Nashville: "5040 Broadway Pl" → "5040 Broadway"
--         (Fifth + Broadway), pin moved about 230 m.
--   0012  Garage Sale Bar: moved from 5040 Broadway, Ste 108-B (Garage Sale's
--         downtown bar) to its East Nashville bar at 747 Douglas Ave,
--         Ste 101-B, 37207, the location the seed photo shows.
--   0008  Bonfire Burritos "Wheat Ridge": Google's postal address is
--         Lakewood, CO 80401, on the city line. The address uses Lakewood;
--         the slug keeps Wheat Ridge, the name Bonfire uses.
--   0014  Onyx Coffee Lab, Rogers: Walnut Ave → Walnut St.
--   0015  Onyx Coffee Lab, Fayetteville: pin moved about 1.1 km.
--   South Pearl Street Market keeps its block description as the address and
--   takes Google's pin for the market.
--
-- Run order: after 000013_business_types. Nothing reads place slugs back in:
-- the services and the app look places up by ID.

UPDATE directory.places AS p
SET    slug       = v.slug,
       address    = coalesce(v.address, p.address),
       city       = coalesce(v.city, p.city),
       zip        = coalesce(v.zip, p.zip),
       location   = CASE WHEN v.lon IS NULL THEN p.location
                         ELSE ST_Point(v.lon, v.lat)::geography END,
       updated_at = now()
FROM (VALUES
    ('f2000001-cafe-0000-0000-000000000002'::uuid, 'onyx-coffee-lab-online-0002',
        NULL, NULL, NULL, NULL::float8, NULL::float8),
    ('f2000001-cafe-0000-0000-000000000005', 'south-pearl-street-market-denver-0005',
        NULL, NULL, NULL, -104.98068, 39.68999),
    ('f2000001-cafe-0000-0000-000000000006', 'mango-tree-coffee-englewood-0006',
        NULL, NULL, NULL, -104.98741, 39.65326),
    ('f2000001-cafe-0000-0000-000000000007', 'mango-tree-coffee-littleton-0007',
        NULL, NULL, NULL, -105.01606, 39.61486),
    ('f2000001-cafe-0000-0000-000000000008', 'bonfire-burritos-wheat-ridge-0008',
        NULL, 'Lakewood', '80401', -105.14798, 39.76865),
    ('f2000001-cafe-0000-0000-000000000009', 'bonfire-burritos-golden-0009',
        NULL, NULL, NULL, -105.21079, 39.74788),
    ('f2000001-cafe-0000-0000-000000000010', 'garage-sale-vintage-denver-0010',
        '1445 Larimer St, Ste A', NULL, NULL, -104.99921, 39.74812),
    ('f2000001-cafe-0000-0000-000000000011', 'garage-sale-vintage-nashville-0011',
        '5040 Broadway, Ste 108-A', NULL, NULL, -86.78039, 36.16076),
    ('f2000001-cafe-0000-0000-000000000012', 'garage-sale-bar-nashville-0012',
        '747 Douglas Ave, Ste 101-B', NULL, '37207', -86.75437, 36.19378),
    ('f2000001-cafe-0000-0000-000000000013', 'denver-plant-club-denver-0013',
        NULL, NULL, NULL, -104.98716, 39.68260),
    ('f2000001-cafe-0000-0000-000000000014', 'onyx-coffee-lab-rogers-0014',
        '101 E Walnut St', NULL, NULL, -94.11590, 36.33319),
    ('f2000001-cafe-0000-0000-000000000015', 'onyx-coffee-lab-fayetteville-0015',
        NULL, NULL, NULL, -94.16013, 36.09562),
    ('f2000001-cafe-0000-0000-000000000016', 'patagonia-denver-0016',
        NULL, NULL, NULL, -104.98575, 39.75920)
) AS v (id, slug, address, city, zip, lon, lat)
WHERE  p.id = v.id;

UPDATE directory.places
SET    description = $d$East Nashville bar in Highland Yards, with live music, pool and vintage racks.$d$
WHERE  id = 'f2000001-cafe-0000-0000-000000000012';

-- Businesses carry their home address too. Jarman and Co has none.
UPDATE directory.businesses AS b
SET    address    = coalesce(v.address, b.address),
       location   = ST_Point(v.lon, v.lat)::geography,
       updated_at = now()
FROM (VALUES
    ('f1000001-c0ff-0000-0000-000000000002'::uuid, '101 E Walnut St',      -94.11590, 36.33319),  -- Onyx Coffee Lab, Rogers
    ('f1000001-c0ff-0000-0000-000000000006',       NULL,                  -104.98741, 39.65326),  -- Mango Tree Coffee, Englewood
    ('f1000001-c0ff-0000-0000-000000000007',       NULL,                  -105.21079, 39.74788),  -- Bonfire Burritos, Golden
    ('f1000001-c0ff-0000-0000-000000000008',       NULL,                  -119.30471, 34.27988),  -- Patagonia, Ventura HQ
    ('f1000001-c0ff-0000-0000-000000000009',       '1445 Larimer St, Ste A', -104.99921, 39.74812),  -- Garage Sale, Denver
    ('f1000001-c0ff-0000-0000-000000000010',       NULL,                  -104.98716, 39.68260)   -- Denver Plant Club
) AS v (id, address, lon, lat)
WHERE  b.id = v.id;
