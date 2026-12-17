-- Place hours (danicajiao/cove#492), for the Hours row in a place's
-- More details.
--
-- directory.place_hours  one row per opening on a day: ISO day (1 = Monday,
--                        7 = Sunday), opens and closes. A day with no row is
--                        closed. A day can have more than one opening (closed
--                        for lunch). closes before opens means past midnight.
-- season_from_month,     the months a seasonal place (a farmers market) is
-- season_to_month        open, inclusive, such as 5 and 11 for May to
--                        November. A season can wrap the year (11 to 2).
--                        Both NULL for a place open all year.
--
-- A place with no rows has no hours yet: the app shows "Not added yet".

SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE TABLE directory.place_hours (
    place_id uuid     NOT NULL REFERENCES directory.places(id) ON DELETE CASCADE,
    day      integer  NOT NULL CHECK (day BETWEEN 1 AND 7),
    opens    time     NOT NULL,
    closes   time     NOT NULL CHECK (closes <> opens),
    PRIMARY KEY (place_id, day, opens)
);

ALTER TABLE directory.places
    ADD COLUMN season_from_month integer,
    ADD COLUMN season_to_month   integer;

-- directory.places is small (a few dozen rows), so checking the constraint
-- while holding the lock is quick.
-- squawk-ignore constraint-missing-not-valid
ALTER TABLE directory.places ADD CONSTRAINT places_season_check CHECK ((season_from_month IS NULL) = (season_to_month IS NULL) AND season_from_month BETWEEN 1 AND 12 AND season_to_month BETWEEN 1 AND 12);

GRANT SELECT, INSERT, UPDATE, DELETE ON directory.place_hours TO cove_directory;
