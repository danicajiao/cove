-- Reverse 000013_drop_item_brand: put the column back and fill it from the
-- brands that became businesses in cove-directory 000013_business_types, so
-- reversing 000012_items_require_maker can return those items to brand-only.

ALTER TABLE catalog.items ADD COLUMN brand text;

COMMENT ON COLUMN catalog.items.brand IS
    'Plain brand name for items whose brand isn''t a business.';

UPDATE catalog.items i
SET    brand = b.name
FROM   directory.businesses b
WHERE  b.id = i.business_id
  AND  b.id IN (
    'f1000001-c0ff-0000-0000-000000000011',
    'f1000001-c0ff-0000-0000-000000000012',
    'f1000001-c0ff-0000-0000-000000000013',
    'f1000001-c0ff-0000-0000-000000000014',
    'f1000001-c0ff-0000-0000-000000000015'
);
