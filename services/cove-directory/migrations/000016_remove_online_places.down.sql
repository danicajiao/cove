SET lock_timeout = '5s';
SET statement_timeout = '60s';

ALTER TABLE directory.places ALTER COLUMN location DROP NOT NULL;

ALTER TABLE directory.places DROP CONSTRAINT places_type_check;
ALTER TABLE directory.places ADD CONSTRAINT places_type_check CHECK (type IN (
    'cafe', 'restaurant', 'bar', 'bakery', 'dessert_shop', 'shop',
    'gallery', 'studio', 'market', 'venue', 'taproom', 'online'));

-- Restore Onyx Coffee Lab's online store and its 4 coffees, when Onyx and the
-- coffees exist.
INSERT INTO directory.places (id, operated_by, name, slug, type, website_url)
SELECT 'f2000001-cafe-0000-0000-000000000002', b.id, 'Onyx Coffee Lab',
       'onyx-coffee-lab-online-0002', 'online', 'https://onyxcoffeelab.com'
FROM   directory.businesses b
WHERE  b.id = 'f1000001-c0ff-0000-0000-000000000002'
ON CONFLICT (id) DO NOTHING;

INSERT INTO catalog.availability (item_id, place_id, listing_source)
SELECT i.id, 'f2000001-cafe-0000-0000-000000000002', 'business_listed'
FROM   catalog.items i
WHERE  i.id IN ('f3000001-1234-0000-0000-000000000025', 'f3000001-1234-0000-0000-000000000026',
                'f3000001-1234-0000-0000-000000000027', 'f3000001-1234-0000-0000-000000000028')
  AND  EXISTS (SELECT 1 FROM directory.places WHERE id = 'f2000001-cafe-0000-0000-000000000002')
ON CONFLICT DO NOTHING;
