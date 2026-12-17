-- How the app shows an image in a slot of another shape (danicajiao/cove#598).
--
-- cover: fill the slot, cropping the image's edges. Right for photos.
-- contain: show the whole image, with fills/image around it. Right for
-- product cutouts on a transparent background, whose padding shows the same
-- colour, so cropping them would only cut off the product.
--
-- Existing rows are photos, so they default to cover. The seed images set
-- contain on their cutouts.

SET lock_timeout = '5s';
SET statement_timeout = '60s';

ALTER TABLE catalog.media
    ADD COLUMN fit text NOT NULL DEFAULT 'cover';

-- catalog.media is small (a few hundred rows at most), so validating the
-- constraint while holding the lock is quick.
-- squawk-ignore constraint-missing-not-valid
ALTER TABLE catalog.media
    ADD CONSTRAINT media_fit_check CHECK (fit IN ('cover', 'contain'));
