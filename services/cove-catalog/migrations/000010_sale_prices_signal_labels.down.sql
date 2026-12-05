-- Reverse 000010_sale_prices_signal_labels. Sale prices and short labels are
-- lost.

ALTER TABLE catalog.signals DROP COLUMN short_name;

ALTER TABLE catalog.items
    DROP CONSTRAINT items_sale_price_below_price,
    DROP COLUMN sale_price_cents;
