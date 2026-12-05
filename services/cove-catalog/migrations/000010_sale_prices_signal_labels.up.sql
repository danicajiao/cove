-- Sale prices on items and short labels on signals, for the Home screen
-- cards (danicajiao/cove#500).
--
--   catalog.items.sale_price_cents  the price while on sale; NULL when not
--   catalog.signals.short_name      the label on signal chips; NULL when the
--                                   name is already short enough
--
-- Clients show short_name, falling back to name.

ALTER TABLE catalog.items
    ADD COLUMN sale_price_cents integer,
    ADD CONSTRAINT items_sale_price_below_price CHECK (
        sale_price_cents IS NULL
        OR (price_cents IS NOT NULL AND sale_price_cents >= 0 AND sale_price_cents < price_cents)
    );

COMMENT ON COLUMN catalog.items.sale_price_cents IS
    'The price while the item is on sale, below price_cents. NULL when it is not on sale.';

ALTER TABLE catalog.signals ADD COLUMN short_name text;

COMMENT ON COLUMN catalog.signals.short_name IS
    'The label on signal chips. NULL when name is already short; clients fall back to name.';

-- The labels Figma uses on chips where they differ from the full name.
UPDATE catalog.signals SET short_name = 'B Corp'           WHERE code = 'b_corp';
UPDATE catalog.signals SET short_name = 'Fair Trade Goods' WHERE code = 'fair_trade';
