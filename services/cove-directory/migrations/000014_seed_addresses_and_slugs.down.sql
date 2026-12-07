-- Reverse 000014_seed_addresses_and_slugs: restore the slugs, addresses,
-- descriptions and points that 000004, 000007 and 000010 seeded. Only the
-- fields the up migration changed are listed.

UPDATE directory.places AS p
SET    slug       = v.slug,
       address    = coalesce(v.address, p.address),
       city       = coalesce(v.city, p.city),
       zip        = coalesce(v.zip, p.zip),
       location   = CASE WHEN v.lon IS NULL THEN p.location
                         ELSE ST_Point(v.lon, v.lat)::geography END,
       updated_at = now()
FROM (VALUES
    ('f2000001-cafe-0000-0000-000000000002'::uuid, 'onyx-coffee-lab-online',
        NULL, NULL, NULL, NULL::float8, NULL::float8),
    ('f2000001-cafe-0000-0000-000000000005', 'south-pearl-street-market',
        NULL, NULL, NULL, -104.9806, 39.6892),
    ('f2000001-cafe-0000-0000-000000000006', 'mango-tree-coffee-englewood',
        NULL, NULL, NULL, -104.9877, 39.6527),
    ('f2000001-cafe-0000-0000-000000000007', 'mango-tree-coffee-littleton',
        NULL, NULL, NULL, -105.0160, 39.6140),
    ('f2000001-cafe-0000-0000-000000000008', 'bonfire-burritos-wheat-ridge',
        NULL, 'Wheat Ridge', '80033', -105.1428, 39.7716),
    ('f2000001-cafe-0000-0000-000000000009', 'bonfire-burritos-golden',
        NULL, NULL, NULL, -105.2152, 39.7476),
    ('f2000001-cafe-0000-0000-000000000010', 'garage-sale-vintage-larimer-square',
        '1430 Larimer St', NULL, NULL, -104.9993, 39.7477),
    ('f2000001-cafe-0000-0000-000000000011', 'garage-sale-vintage-broadway-nashville',
        '5040 Broadway Pl, Suite 108-A', NULL, NULL, -86.7778, 36.1606),
    ('f2000001-cafe-0000-0000-000000000012', 'garage-sale-bar-nashville',
        '5040 Broadway Pl, Suite 108-B', NULL, '37203', -86.7777, 36.1605),
    ('f2000001-cafe-0000-0000-000000000013', 'denver-plant-club',
        NULL, NULL, NULL, -104.9874, 39.6830),
    ('f2000001-cafe-0000-0000-000000000014', 'onyx-coffee-lab-rogers',
        '101 E Walnut Ave', NULL, NULL, -94.1176, 36.3326),
    ('f2000001-cafe-0000-0000-000000000015', 'onyx-coffee-lab-fayetteville',
        NULL, NULL, NULL, -94.1700, 36.0898),
    ('f2000001-cafe-0000-0000-000000000016', 'patagonia-denver',
        NULL, NULL, NULL, -104.9858, 39.7598)
) AS v (id, slug, address, city, zip, lon, lat)
WHERE  p.id = v.id;

UPDATE directory.places
SET    description = $d$Vintage racks from vendors around the country, with a cocktail bar.$d$
WHERE  id = 'f2000001-cafe-0000-0000-000000000012';

UPDATE directory.businesses AS b
SET    address    = coalesce(v.address, b.address),
       location   = ST_Point(v.lon, v.lat)::geography,
       updated_at = now()
FROM (VALUES
    ('f1000001-c0ff-0000-0000-000000000002'::uuid, '101 E Walnut Ave', -94.1176, 36.3326),
    ('f1000001-c0ff-0000-0000-000000000006',       NULL,             -104.9877, 39.6527),
    ('f1000001-c0ff-0000-0000-000000000007',       NULL,             -105.2152, 39.7476),
    ('f1000001-c0ff-0000-0000-000000000008',       NULL,             -119.2950, 34.2780),
    ('f1000001-c0ff-0000-0000-000000000009',       '1430 Larimer St', -104.9993, 39.7477),
    ('f1000001-c0ff-0000-0000-000000000010',       NULL,             -104.9874, 39.6830)
) AS v (id, address, lon, lat)
WHERE  b.id = v.id;
