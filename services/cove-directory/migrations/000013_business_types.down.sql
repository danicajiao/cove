-- Reverse 000013_business_types. Run after reversing cove-catalog
-- 000012_items_require_maker, which points the brands' items back at nothing.

DELETE FROM directory.businesses
WHERE  id IN (
    'f1000001-c0ff-0000-0000-000000000011',
    'f1000001-c0ff-0000-0000-000000000012',
    'f1000001-c0ff-0000-0000-000000000013',
    'f1000001-c0ff-0000-0000-000000000014',
    'f1000001-c0ff-0000-0000-000000000015'
);

ALTER TABLE directory.businesses DROP COLUMN type;
