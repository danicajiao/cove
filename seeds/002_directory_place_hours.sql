-- Hours for the seeded places, from the place views in Figma (Views page),
-- for the Hours row in More details (danicajiao/cove#492).
--
-- Days are ISO (1 = Monday, 7 = Sunday). A day with no row is closed.
-- Garage Sale Vintage Nashville has none, so it shows "Not added yet", as
-- in Figma. Denver Plant Club's Figma row gives only the days (Wed to Sun);
-- 10am to 6pm is a stand-in.
--
-- Idempotent: it replaces these places' hours and seasons on every run, and
-- skips a place that doesn't exist.

DELETE FROM directory.place_hours
WHERE place_id IN (
    'f2000001-cafe-0000-0000-000000000005', 'f2000001-cafe-0000-0000-000000000006',
    'f2000001-cafe-0000-0000-000000000007', 'f2000001-cafe-0000-0000-000000000008',
    'f2000001-cafe-0000-0000-000000000009', 'f2000001-cafe-0000-0000-000000000010',
    'f2000001-cafe-0000-0000-000000000011', 'f2000001-cafe-0000-0000-000000000012',
    'f2000001-cafe-0000-0000-000000000013', 'f2000001-cafe-0000-0000-000000000014',
    'f2000001-cafe-0000-0000-000000000015', 'f2000001-cafe-0000-0000-000000000016'
);

INSERT INTO directory.place_hours (place_id, day, opens, closes)
SELECT h.place_id::uuid, d.day, h.opens::time, h.closes::time
FROM (VALUES
    -- South Pearl Street Market: Sundays 9am to 1pm (May to November, below)
    ('f2000001-cafe-0000-0000-000000000005', 7, 7, '09:00', '13:00'),
    -- Mango Tree Coffee, Englewood: Mon to Sat 6am to 6pm
    ('f2000001-cafe-0000-0000-000000000006', 1, 6, '06:00', '18:00'),
    -- Mango Tree Coffee, Littleton: Mon to Sat 7am to 4pm
    ('f2000001-cafe-0000-0000-000000000007', 1, 6, '07:00', '16:00'),
    -- Bonfire Burritos, Lakewood: daily 7am to 6pm
    ('f2000001-cafe-0000-0000-000000000008', 1, 7, '07:00', '18:00'),
    -- Bonfire Burritos, Golden: daily 7am to 3pm
    ('f2000001-cafe-0000-0000-000000000009', 1, 7, '07:00', '15:00'),
    -- Garage Sale Vintage, Denver: daily 7am to 6pm
    ('f2000001-cafe-0000-0000-000000000010', 1, 7, '07:00', '18:00'),
    -- Garage Sale Bar, Nashville: daily 7am to 6pm
    ('f2000001-cafe-0000-0000-000000000012', 1, 7, '07:00', '18:00'),
    -- Denver Plant Club: Wed to Sun, 10am to 6pm (stand-in times)
    ('f2000001-cafe-0000-0000-000000000013', 3, 7, '10:00', '18:00'),
    -- Onyx Coffee Lab, Rogers: daily 7am to 6pm
    ('f2000001-cafe-0000-0000-000000000014', 1, 7, '07:00', '18:00'),
    -- Onyx Coffee Lab, Fayetteville: weekdays 6:30am, weekends 7am, to 6pm
    ('f2000001-cafe-0000-0000-000000000015', 1, 5, '06:30', '18:00'),
    ('f2000001-cafe-0000-0000-000000000015', 6, 7, '07:00', '18:00'),
    -- Patagonia, Denver: 10am to 7pm, Wednesday to 6pm
    ('f2000001-cafe-0000-0000-000000000016', 1, 2, '10:00', '19:00'),
    ('f2000001-cafe-0000-0000-000000000016', 3, 3, '10:00', '18:00'),
    ('f2000001-cafe-0000-0000-000000000016', 4, 7, '10:00', '19:00')
) AS h (place_id, first_day, last_day, opens, closes)
CROSS JOIN LATERAL generate_series(h.first_day, h.last_day) AS d (day)
JOIN directory.places p ON p.id = h.place_id::uuid;

UPDATE directory.places
SET    season_from_month = CASE WHEN id = 'f2000001-cafe-0000-0000-000000000005' THEN 5 END,
       season_to_month   = CASE WHEN id = 'f2000001-cafe-0000-0000-000000000005' THEN 11 END
WHERE  id IN (
    'f2000001-cafe-0000-0000-000000000005', 'f2000001-cafe-0000-0000-000000000006',
    'f2000001-cafe-0000-0000-000000000007', 'f2000001-cafe-0000-0000-000000000008',
    'f2000001-cafe-0000-0000-000000000009', 'f2000001-cafe-0000-0000-000000000010',
    'f2000001-cafe-0000-0000-000000000011', 'f2000001-cafe-0000-0000-000000000012',
    'f2000001-cafe-0000-0000-000000000013', 'f2000001-cafe-0000-0000-000000000014',
    'f2000001-cafe-0000-0000-000000000015', 'f2000001-cafe-0000-0000-000000000016'
);
