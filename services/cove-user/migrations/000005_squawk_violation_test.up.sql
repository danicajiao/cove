SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Test only: nothing reads username any more.
-- squawk-ignore ban-drop-column
ALTER TABLE profile.users DROP COLUMN username;
