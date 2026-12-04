-- Reverse 000009_seed_south_pearl_market. Roll this back before cove-directory
-- 000007_seed_south_pearl_market.

DELETE FROM catalog.availability
WHERE  place_id = 'f2000001-cafe-0000-0000-000000000005'
  AND  item_id IN (
           'f3000001-1234-0000-0000-000000000005',
           'f3000001-1234-0000-0000-000000000006',
           'f3000001-1234-0000-0000-000000000007'
       );

DELETE FROM catalog.items
WHERE  id IN (
           'f3000001-1234-0000-0000-000000000005',
           'f3000001-1234-0000-0000-000000000006',
           'f3000001-1234-0000-0000-000000000007'
       );

DELETE FROM catalog.entity_signals
WHERE  id = 'f6000001-5160-0000-0000-000000000001';

DELETE FROM catalog.signals
WHERE  id = 'f5000001-5160-0000-0000-000000000001';
