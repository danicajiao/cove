-- cove-user reads what the shared Summaries need (danicajiao/cove#531):
-- favorites return ItemSummary and follows return BusinessSummary and
-- PlaceSummary, so it reads item, place and business images and business
-- signals. It already reads catalog.items and catalog.categories (000002).
--
-- Services connect as the app user today, so this matters once role
-- separation is enforced. Safe to run in any order with the deploy.

GRANT SELECT ON catalog.media, catalog.signals, catalog.entity_signals TO cove_user;
