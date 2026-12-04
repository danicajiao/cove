-- Rename producer follows to business follows (#463).
--
-- cove-directory 000005 renamed directory.producers to directory.businesses.
-- The follows foreign key already points at the renamed table (it references
-- the table, not its name); this renames the column and the constraints that
-- still say "producer". Existing follows are kept: nothing is copied or dropped.
--
-- Run order: after cove-directory 000005_businesses. Ships in the same deploy
-- as the cove-user handlers that read and write business_id.

ALTER TABLE profile.follows RENAME COLUMN producer_id TO business_id;

ALTER TABLE profile.follows
    RENAME CONSTRAINT follows_producer_id_fkey TO follows_business_id_fkey;

-- The exclusive arc: a follow targets exactly one business or one place.
-- Renaming the column already rewrote the expression to
-- num_nonnulls(business_id, place_id) = 1; this gives the constraint a name
-- that says what it checks.
ALTER TABLE profile.follows RENAME CONSTRAINT follows_check TO follows_one_target_check;
