-- Every item has a maker (danicajiao/cove#522).
--
-- Brand-only items point at the business with the brand's name; items with no
-- maker and no brand point at Other, the fallback business the app shows as
-- "Other". Then business_id becomes NOT NULL.
--
-- catalog.items.brand stays until 000013_drop_item_brand, because the cove-catalog
-- running before this release still selects it.
--
-- Stops, changing nothing, if an item's brand matches no business or differs
-- from its maker's name: add that business in cove-directory first, so no brand
-- is lost when 000013 drops the column.
--
-- Run order: after cove-directory 000013_business_types (adds the brands as
-- businesses); before deploying the cove-catalog that no longer reads brand.

UPDATE catalog.items i
SET    business_id = b.id
FROM   directory.businesses b
WHERE  i.business_id IS NULL
  AND  i.brand IS NOT NULL
  AND  b.name = i.brand
  AND  b.id <> 'f1000001-c0ff-0000-0000-000000000000';

DO $$
DECLARE
    unmatched text;
BEGIN
    SELECT string_agg(DISTINCT i.brand, ', ') INTO unmatched
    FROM   catalog.items i
    LEFT JOIN directory.businesses b ON b.id = i.business_id
    WHERE  i.brand IS NOT NULL
      AND  (i.business_id IS NULL OR b.name IS DISTINCT FROM i.brand);
    IF unmatched IS NOT NULL THEN
        RAISE EXCEPTION 'items carry brands that are not their maker: %; add them as businesses in cove-directory, then rerun', unmatched;
    END IF;
END
$$;

UPDATE catalog.items
SET    business_id = 'f1000001-c0ff-0000-0000-000000000000'
WHERE  business_id IS NULL;

ALTER TABLE catalog.items ALTER COLUMN business_id SET NOT NULL;

COMMENT ON COLUMN catalog.items.business_id IS
    'The maker. Other (f1000001-c0ff-0000-0000-000000000000) when the maker is unknown.';
