-- Restores the producer_id column and constraint names. Existing follows are
-- kept. Runs before cove-directory's 000005 down, which renames
-- directory.businesses back to directory.producers; the foreign key follows the
-- table either way.

ALTER TABLE profile.follows RENAME CONSTRAINT follows_one_target_check TO follows_check;

ALTER TABLE profile.follows
    RENAME CONSTRAINT follows_business_id_fkey TO follows_producer_id_fkey;

ALTER TABLE profile.follows RENAME COLUMN business_id TO producer_id;
