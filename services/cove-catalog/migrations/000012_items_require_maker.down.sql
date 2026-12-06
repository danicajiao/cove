-- Reverse 000012_items_require_maker. Run after reversing 000013_drop_item_brand
-- (it puts the brand names back) and before reversing cove-directory
-- 000013_business_types (it deletes the brands).
--
-- Items made by the five brands go back to no maker, keeping the brand name.
-- Items moved to Other stay with Other: the app shows them the same way.

ALTER TABLE catalog.items ALTER COLUMN business_id DROP NOT NULL;

UPDATE catalog.items
SET    business_id = NULL
WHERE  business_id IN (
    'f1000001-c0ff-0000-0000-000000000011',
    'f1000001-c0ff-0000-0000-000000000012',
    'f1000001-c0ff-0000-0000-000000000013',
    'f1000001-c0ff-0000-0000-000000000014',
    'f1000001-c0ff-0000-0000-000000000015'
);

COMMENT ON COLUMN catalog.items.business_id IS
    'The maker. NULL for brand-only and secondhand items.';
