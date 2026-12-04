-- Reverse 000007_seed_south_pearl_market. Roll back cove-catalog
-- 000009_seed_south_pearl_market first: its items, availability and signal rows
-- reference these businesses and the market.

DELETE FROM directory.place_vendors
WHERE  place_id = 'f2000001-cafe-0000-0000-000000000005'
  AND  business_id IN (
           'f1000001-c0ff-0000-0000-000000000006',
           'f1000001-c0ff-0000-0000-000000000007'
       );

DELETE FROM directory.places
WHERE  id = 'f2000001-cafe-0000-0000-000000000005';

DELETE FROM directory.businesses
WHERE  id IN (
           'f1000001-c0ff-0000-0000-000000000005',
           'f1000001-c0ff-0000-0000-000000000006',
           'f1000001-c0ff-0000-0000-000000000007'
       );
