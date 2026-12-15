-- cove-directory reads profile.users for confirmations (danicajiao/cove#472):
-- it maps the caller's X-Cove-Uid to their profile ID, and copies the
-- account's created_at onto each confirmation so accounts under 7 days old
-- don't count toward a page's verification level.
--
-- Grants only. Services connect as the app user today, so this matters once
-- role separation is enforced. Safe to run in any order with the deploy.

GRANT USAGE  ON SCHEMA profile TO cove_directory;
GRANT SELECT ON profile.users  TO cove_directory;
