-- cove-catalog reads profile.users for item verification (danicajiao/cove#473):
-- GET /items/{id} returns whether the caller has confirmed the item, which
-- maps the caller's X-Cove-Uid to their profile ID, the same as cove-directory
-- does (000005_directory_reads_users).
--
-- Grants only. Services connect as the app user today, so this matters once
-- role separation is enforced. Safe to run in any order with the deploy.

GRANT USAGE  ON SCHEMA profile TO cove_catalog;
GRANT SELECT ON profile.users  TO cove_catalog;
