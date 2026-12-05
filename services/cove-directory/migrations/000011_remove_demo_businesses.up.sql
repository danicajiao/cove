-- Remove the demo businesses the Figma seed replaces (danicajiao/cove#503):
-- Ritual Coffee Roasters, iets franz… and HOMESHAKE, with their online
-- stores. Onyx Coffee Lab stays, with its online store.
--
-- Their signals and media, availability at their stores, and follows of them
-- or their stores cascade with them. Their items don't: catalog.items has no
-- ON DELETE on business_id, so cove-catalog 000011_seed_figma_catalog deletes
-- them first.
--
-- Run order: after cove-catalog 000011_seed_figma_catalog.

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM catalog.items
        WHERE  business_id IN (
                   'f1000001-c0ff-0000-0000-000000000001',
                   'f1000001-c0ff-0000-0000-000000000003',
                   'f1000001-c0ff-0000-0000-000000000004'
               )
    ) THEN
        RAISE EXCEPTION 'Ritual Coffee Roasters, iets franz… or HOMESHAKE still make items; run cove-catalog 000011_seed_figma_catalog first';
    END IF;
END
$$;

DELETE FROM directory.places
WHERE  id IN (
           'f2000001-cafe-0000-0000-000000000001',
           'f2000001-cafe-0000-0000-000000000003',
           'f2000001-cafe-0000-0000-000000000004'
       );

DELETE FROM directory.businesses
WHERE  id IN (
           'f1000001-c0ff-0000-0000-000000000001',
           'f1000001-c0ff-0000-0000-000000000003',
           'f1000001-c0ff-0000-0000-000000000004'
       );
