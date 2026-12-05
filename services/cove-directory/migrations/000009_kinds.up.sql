-- Card labels for the Home lists (danicajiao/cove#501).
--
--   directory.businesses.kind  the label on the Business Card, such as
--                              "Roaster", "Outdoor Apparel" or "Events".
--   directory.places.kind      an optional label on the Place Card that
--                              overrides the place type's label, such as
--                              "Vintage & Bar" for a shop. NULL shows the
--                              type's label.
--
-- Both are free text: the product hasn't settled on a fixed list.
--
-- Run order: after 000008_cities.

ALTER TABLE directory.businesses ADD COLUMN kind text;
ALTER TABLE directory.places     ADD COLUMN kind text;

-- Jarman and Co's type was left out of 000007 for lack of a column.
UPDATE directory.businesses SET kind = 'Events'
WHERE  id = 'f1000001-c0ff-0000-0000-000000000005';
