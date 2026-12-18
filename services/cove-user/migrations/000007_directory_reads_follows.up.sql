-- cove-directory counts each business's and place's followers for their
-- pages (danicajiao/cove#607): it reads profile.follows, which cove-user owns.
-- The pages show only the count, never who follows.
--
-- Grants only. Services connect as the app user today, so this matters once
-- role separation is enforced. Safe to run in any order with the deploy.
-- USAGE on the schema comes from 000005_directory_reads_users.

GRANT SELECT ON profile.follows TO cove_directory;
