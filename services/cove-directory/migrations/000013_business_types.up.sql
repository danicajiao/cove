-- Who can start a business's page, and the brands that were plain text on
-- items (danicajiao/cove#522).
--
-- directory.businesses holds anyone with a page: a shop, a brand, a band, an
-- events company, an artist. Their roles come from links, not from this table:
--   maker     catalog.items.business_id
--   operator  directory.places.operated_by
--   vendor    directory.place_vendors
--
-- businesses.type
--   organization  the community can start the page; the organization claims it
--                 later. A band is an organization.
--   individual    only the person can create or claim their page, and their
--                 places' addresses stay hidden unless they choose otherwise.
-- kind stays the free-text label on the Business Card.
--
-- The five brands below were plain text in catalog.items.brand on items sold
-- at Garage Sale. They become businesses so every item has a maker:
--   f1000001-c0ff-0000-0000-000000000011  Levi’s
--   f1000001-c0ff-0000-0000-000000000012  Free People
--   f1000001-c0ff-0000-0000-000000000013  Tony Lama
--   f1000001-c0ff-0000-0000-000000000014  Pink Floyd
--   f1000001-c0ff-0000-0000-000000000015  Fleetwood Mac
-- They must be active: discovery hides items whose maker is inactive. With no
-- signals they stay out of the Home list.
--
-- Run order: after 000012_city_photos; before cove-catalog
-- 000012_items_require_maker (it points the brands' items at these rows).

ALTER TABLE directory.businesses
    ADD COLUMN type text NOT NULL DEFAULT 'organization'
        CHECK (type IN ('organization', 'individual'));

COMMENT ON COLUMN directory.businesses.type IS
    'organization: the community can start the page. individual: only the person can create or claim it, and their place addresses stay hidden unless they choose otherwise.';

INSERT INTO directory.businesses (id, name, slug, description, tier, kind, city, state, website_url)
VALUES
    ('f1000001-c0ff-0000-0000-000000000011', 'Levi’s', 'levis',
     $d$The denim brand that made the first blue jeans.$d$,
     'verified_business', 'Denim', 'San Francisco', 'CA', 'https://www.levi.com'),
    ('f1000001-c0ff-0000-0000-000000000012', 'Free People', 'free-people',
     $d$Bohemian women's clothing and accessories.$d$,
     'verified_business', 'Apparel', 'Philadelphia', 'PA', 'https://www.freepeople.com'),
    ('f1000001-c0ff-0000-0000-000000000013', 'Tony Lama', 'tony-lama',
     $d$Western boots made since 1911.$d$,
     'verified_business', 'Boots', 'El Paso', 'TX', 'https://www.tonylama.com'),
    ('f1000001-c0ff-0000-0000-000000000014', 'Pink Floyd', 'pink-floyd',
     $d$The English rock band behind The Dark Side of the Moon.$d$,
     'verified_business', 'Band', NULL, NULL, 'https://www.pinkfloyd.com'),
    ('f1000001-c0ff-0000-0000-000000000015', 'Fleetwood Mac', 'fleetwood-mac',
     $d$The British-American rock band behind Rumours.$d$,
     'verified_business', 'Band', NULL, NULL, 'https://www.fleetwoodmac.com')
ON CONFLICT (id) DO NOTHING;
