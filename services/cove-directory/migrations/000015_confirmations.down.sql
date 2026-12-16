-- Reverse 000015_confirmations. Drops every confirmation, upheld report and
-- claim date.

DROP VIEW  directory.independent_confirmations;
DROP TABLE directory.confirmations;
DROP TABLE directory.upheld_reports;

ALTER TABLE directory.places     DROP COLUMN claimed_at;
ALTER TABLE directory.businesses DROP COLUMN claimed_at;
