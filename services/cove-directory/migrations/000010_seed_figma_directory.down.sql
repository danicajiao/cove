-- Reverse 000010_seed_figma_directory. Roll back cove-catalog
-- 000011_seed_figma_catalog first: its items, availability and signals
-- reference these businesses and places.
--
-- Follows of the new businesses and places cascade with them.

DELETE FROM directory.places
WHERE  id IN (
           'f2000001-cafe-0000-0000-000000000006',
           'f2000001-cafe-0000-0000-000000000007',
           'f2000001-cafe-0000-0000-000000000008',
           'f2000001-cafe-0000-0000-000000000009',
           'f2000001-cafe-0000-0000-000000000010',
           'f2000001-cafe-0000-0000-000000000011',
           'f2000001-cafe-0000-0000-000000000012',
           'f2000001-cafe-0000-0000-000000000013',
           'f2000001-cafe-0000-0000-000000000014',
           'f2000001-cafe-0000-0000-000000000015',
           'f2000001-cafe-0000-0000-000000000016'
       );

DELETE FROM directory.businesses
WHERE  id IN (
           'f1000001-c0ff-0000-0000-000000000008',
           'f1000001-c0ff-0000-0000-000000000009',
           'f1000001-c0ff-0000-0000-000000000010'
       );

-- ── Existing businesses back to their earlier seeds ─────────────────────────
-- Values from 000003_seed_producers, 000007_seed_south_pearl_market and
-- 000009_kinds.
UPDATE directory.businesses
SET    description = $d$Specialty coffee roaster in Springdale, Arkansas, built on direct relationships with farms, organic practices, and ethical trading.$d$,
       kind        = NULL,
       city        = 'Springdale',
       state       = 'AR',
       zip         = NULL,
       address     = NULL,
       location    = ST_Point(-94.1288, 36.1867)::geography,
       updated_at  = now()
WHERE  id = 'f1000001-c0ff-0000-0000-000000000002';

UPDATE directory.businesses
SET    description = $d$Coffee roaster selling whole bean coffee and cold brew at South Pearl Street Market on Sundays.$d$,
       kind        = NULL,
       city        = 'Englewood',
       state       = 'CO',
       zip         = NULL,
       address     = NULL,
       location    = NULL,
       website_url = NULL,
       updated_at  = now()
WHERE  id = 'f1000001-c0ff-0000-0000-000000000006';

UPDATE directory.businesses
SET    description = $d$Burrito maker selling at South Pearl Street Market on Sundays.$d$,
       kind        = NULL,
       city        = 'Denver',
       state       = 'CO',
       zip         = NULL,
       address     = NULL,
       location    = NULL,
       updated_at  = now()
WHERE  id = 'f1000001-c0ff-0000-0000-000000000007';

UPDATE directory.businesses
SET    description = $d$Denver events company that organizes South Pearl Street Market, a Sunday farmers market in Platt Park.$d$,
       updated_at  = now()
WHERE  id = 'f1000001-c0ff-0000-0000-000000000005';
