-- City header photos, and six more cities: Atlanta, Miami, Dallas, San
-- Francisco, New York and Seattle join Denver.
--
-- Each photo is an Unsplash+ image, recorded in media/city-images.csv. The
-- Garage objects are uploaded by hand before this runs, like the category
-- images (docs/MEDIA_ARCHITECTURE.md, "Seed images uploaded by hand"): 1560px
-- wide at the photo's own ratio, metadata stripped. imgproxy sizes them for
-- the app (lg fits within 1600×1600 without cropping), and the app crops them
-- to its header.
--
-- Centers are city halls. A radius covers the metro's inner suburbs; where
-- two radii overlap, the nearest center wins.
--
-- Run order: after 000011_remove_demo_businesses.

UPDATE directory.cities
SET    image_key    = 'images/cities/denver-co.jpg',
       image_width  = 1560,
       image_height = 878,
       updated_at   = now()
WHERE  id = 'c1700001-0000-4000-8000-000000000001';

INSERT INTO directory.cities (id, name, state, location, radius_m, image_key, image_width, image_height)
VALUES
    ('c1700001-0000-4000-8000-000000000002', 'Atlanta',       'GA', ST_Point(-84.3903, 33.7490)::geography,  40000,
     'images/cities/atlanta-ga.jpg',       1560,  878),
    ('c1700001-0000-4000-8000-000000000003', 'Miami',         'FL', ST_Point(-80.1937, 25.7743)::geography,  30000,
     'images/cities/miami-fl.jpg',         1560, 1040),
    ('c1700001-0000-4000-8000-000000000004', 'Dallas',        'TX', ST_Point(-96.7970, 32.7767)::geography,  40000,
     'images/cities/dallas-tx.jpg',        1560, 1040),
    ('c1700001-0000-4000-8000-000000000005', 'San Francisco', 'CA', ST_Point(-122.4193, 37.7793)::geography, 25000,
     'images/cities/san-francisco-ca.jpg', 1560, 1040),
    ('c1700001-0000-4000-8000-000000000006', 'New York',      'NY', ST_Point(-74.0060, 40.7128)::geography,  40000,
     'images/cities/new-york-ny.jpg',      1560, 1039),
    ('c1700001-0000-4000-8000-000000000007', 'Seattle',       'WA', ST_Point(-122.3294, 47.6036)::geography, 30000,
     'images/cities/seattle-wa.jpg',       1560,  875);
