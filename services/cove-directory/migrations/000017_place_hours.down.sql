SET lock_timeout = '5s';
SET statement_timeout = '60s';

ALTER TABLE directory.places
    DROP CONSTRAINT places_season_check,
    DROP COLUMN season_from_month,
    DROP COLUMN season_to_month;

DROP TABLE directory.place_hours;
