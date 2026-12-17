-- Remove the online place type and Onyx Coffee Lab's online store
-- (danicajiao/cove#595).
--
-- The online store was the last placeholder place from the early demo data:
-- type 'online', no address and no map point. Every place on Cove is now a
-- physical place with a location. How online stores could be listed is a
-- design question for later (docs/DECISIONS.md), not a place type.
--
-- Deleting the place cascades to its catalog.availability rows (Onyx's 4
-- coffees), and to any follows, vendors, categories, media, confirmations and
-- upheld reports. On staging and prod it has only the availability rows.

SET lock_timeout = '5s';
SET statement_timeout = '60s';

DELETE FROM directory.places WHERE type = 'online';

-- directory.places is small (a few dozen rows), so checking the new
-- constraint and the NOT NULL while holding the lock is quick.
-- The check is replaced right away with a narrower one.
-- squawk-ignore ban-drop-constraint
ALTER TABLE directory.places DROP CONSTRAINT places_type_check;
-- squawk-ignore constraint-missing-not-valid
ALTER TABLE directory.places ADD CONSTRAINT places_type_check CHECK (type IN ('cafe', 'restaurant', 'bar', 'bakery', 'dessert_shop', 'shop', 'gallery', 'studio', 'market', 'venue', 'taproom'));

-- squawk-ignore adding-not-nullable-field
ALTER TABLE directory.places ALTER COLUMN location SET NOT NULL;
