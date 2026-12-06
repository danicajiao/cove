-- Drop catalog.items.brand (danicajiao/cove#522). A brand is now the item's
-- maker, a business (000012_items_require_maker).
--
-- Run order: after deploying the cove-catalog that no longer reads brand. The
-- one before it selects the column, so dropping it first breaks discovery and
-- item details.

ALTER TABLE catalog.items DROP COLUMN brand;
