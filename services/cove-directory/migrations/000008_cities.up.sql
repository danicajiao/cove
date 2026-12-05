-- Cities, for the Home header: the city nearest the user, its photo and the
-- "{CITY, ST •}" badge (danicajiao/cove#502).
--
-- A city covers the points within radius_m of its center; outside every
-- city, /cities/nearest returns 404 and the app shows a gradient. The badge
-- text comes from reverse geocoding on the device, not from this table.
-- A covered city without an image is still returned; the app shows a
-- gradient then.
-- Images are Garage keys signed like other media.
--
-- Run order: after 000007_seed_south_pearl_market.

CREATE TABLE directory.cities (
    id           uuid                  PRIMARY KEY DEFAULT gen_random_uuid(),
    name         text                  NOT NULL,
    -- Two-letter state or province code, as on places and businesses.
    state        text                  NOT NULL CHECK (state ~ '^[A-Z]{2}$'),
    -- The city center: the nearest city is the one whose center is closest.
    location     geography(Point,4326) NOT NULL,
    -- How far from the center the city's photo is shown, in metres. Per city
    -- because a metro reaches further than a small town.
    radius_m     integer               NOT NULL CHECK (radius_m > 0),
    -- The header photo. All three are set together, or none.
    image_key    text,
    image_width  integer,
    image_height integer,
    is_active    boolean               NOT NULL DEFAULT true,
    created_at   timestamptz           NOT NULL DEFAULT now(),
    updated_at   timestamptz           NOT NULL DEFAULT now(),
    UNIQUE (name, state),
    CONSTRAINT cities_image_complete CHECK (
        (image_key IS NULL AND image_width IS NULL AND image_height IS NULL)
        -- IS TRUE: a NULL width or height makes "> 0" NULL, which a CHECK lets pass.
        OR (image_key IS NOT NULL AND (image_width > 0 AND image_height > 0) IS TRUE)
    )
);

CREATE INDEX ON directory.cities USING GIST (location);

GRANT SELECT, INSERT, UPDATE, DELETE ON directory.cities TO cove_directory;

-- Denver's center (the City and County Building), covering the metro
-- suburbs within 40 km. No image yet.
INSERT INTO directory.cities (id, name, state, location, radius_m)
VALUES ('c1700001-0000-4000-8000-000000000001', 'Denver', 'CO', ST_Point(-104.9903, 39.7392)::geography, 40000);
