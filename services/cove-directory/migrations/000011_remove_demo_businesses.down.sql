-- Reverse 000011_remove_demo_businesses: restore the three demo businesses and
-- their online stores as 000003_seed_producers and 000004_seed_places seeded
-- them. Follows that pointed at them are gone for good.
--
-- Roll this back before cove-catalog 000011_seed_figma_catalog, whose down
-- migration restores their items.

INSERT INTO directory.businesses (id, name, slug, description, tier, city, state, location, website_url)
VALUES
    (
        'f1000001-c0ff-0000-0000-000000000001',
        'Ritual Coffee Roasters',
        'ritual-coffee-roasters',
        $d$A fully independent, woman-owned coffee sourcing and roasting company. Pioneer of specialty coffee on Valencia Street in San Francisco since 2005.$d$,
        'verified_business',
        'San Francisco',
        'CA',
        ST_Point(-122.4213, 37.7582)::geography,
        'https://ritualcoffee.com'
    ),
    (
        'f1000001-c0ff-0000-0000-000000000003',
        'iets franz…',
        'iets-franz',
        $d$Modern athleisure label crafting elevated sportswear basics, fresh silhouettes, and technical fabrications.$d$,
        'verified_business',
        NULL,
        NULL,
        NULL,
        'https://www.urbanoutfitters.com/brands/iets-franz'
    ),
    (
        'f1000001-c0ff-0000-0000-000000000004',
        'HOMESHAKE',
        'homeshake',
        $d$Peter Sagar, known as HOMESHAKE, is a Montreal-based musician making dreamy, lo-fi R&B.$d$,
        'individual_lister',
        NULL,
        NULL,
        NULL,
        'https://homeshake.bandcamp.com'
    )
ON CONFLICT (id) DO NOTHING;

INSERT INTO directory.places (id, operated_by, name, slug, type, website_url)
VALUES
    (
        'f2000001-cafe-0000-0000-000000000001',
        'f1000001-c0ff-0000-0000-000000000001',
        'Ritual Coffee Roasters',
        'ritual-coffee-roasters-online',
        'online',
        'https://ritualcoffee.com'
    ),
    (
        'f2000001-cafe-0000-0000-000000000003',
        'f1000001-c0ff-0000-0000-000000000003',
        'iets franz…',
        'iets-franz-online',
        'online',
        'https://www.urbanoutfitters.com/brands/iets-franz'
    ),
    (
        'f2000001-cafe-0000-0000-000000000004',
        'f1000001-c0ff-0000-0000-000000000004',
        'HOMESHAKE Bandcamp',
        'homeshake-bandcamp',
        'online',
        'https://homeshake.bandcamp.com'
    )
ON CONFLICT (id) DO NOTHING;
