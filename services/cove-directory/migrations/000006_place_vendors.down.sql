-- Reverse 000006_place_vendors. Vendor rows are dropped with the table.

DROP TRIGGER IF EXISTS places_check_operator_not_vendor ON directory.places;
DROP FUNCTION IF EXISTS directory.check_place_operator_not_vendor();

DROP TABLE IF EXISTS directory.place_vendors;
DROP FUNCTION IF EXISTS directory.check_place_vendor_not_operator();
