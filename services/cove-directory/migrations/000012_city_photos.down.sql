-- Reverse 000012_city_photos: remove the six added cities and Denver's photo,
-- so the app shows its fallback there. The Garage objects are left in place.

DELETE FROM directory.cities
WHERE  id IN (
    'c1700001-0000-4000-8000-000000000002',
    'c1700001-0000-4000-8000-000000000003',
    'c1700001-0000-4000-8000-000000000004',
    'c1700001-0000-4000-8000-000000000005',
    'c1700001-0000-4000-8000-000000000006',
    'c1700001-0000-4000-8000-000000000007'
);

UPDATE directory.cities
SET    image_key    = NULL,
       image_width  = NULL,
       image_height = NULL,
       updated_at   = now()
WHERE  id = 'c1700001-0000-4000-8000-000000000001';
