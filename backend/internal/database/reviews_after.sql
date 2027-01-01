-- Moves the old data into the new tables, then drops the old ones. It runs once,
-- after the default aspects exist.

-- Links to pictures on other sites.
INSERT INTO images (uploader_id, content_id, position, url, created_at)
SELECT author_id, id, 0, url, created_at FROM contents WHERE url <> '' ORDER BY id;
ALTER TABLE contents DROP COLUMN url;

-- The chosen options of a note become the first line of its text. The text of
-- deleted content is gone, and its options must not come back.
UPDATE contents c
SET body = chosen.line || CASE WHEN c.body = '' THEN '' ELSE E'\n\n' || c.body END
FROM (
    SELECT v.content_id, string_agg(o.label, ', ' ORDER BY d.sort_order, d.id) AS line
    FROM safety_note_values v
    JOIN safety_dimensions d ON d.id = v.dimension_id
    JOIN safety_options o ON o.id = v.option_id
    GROUP BY v.content_id
) chosen
WHERE chosen.content_id = c.id AND c.status <> 'deleted';

-- Every rating becomes an anonymous review, because ratings were never public.
-- Nobody had more than one in a place, so person and place find it again.
INSERT INTO contents (kind, author_id, neighborhood_id, depth, title, body, is_anonymous,
    status, upvotes, downvotes, score, created_at, updated_at)
SELECT 'review', user_id, neighborhood_id, 0, '', '', true, 'visible', 0, 0, 0, updated_at, updated_at
FROM ratings
ORDER BY updated_at, user_id, neighborhood_id;

INSERT INTO review_aspects (content_id, aspect_id, stars)
SELECT c.id, a.id, rated.stars
FROM ratings r
JOIN contents c ON c.author_id = r.user_id AND c.neighborhood_id = r.neighborhood_id AND c.is_anonymous
CROSS JOIN LATERAL (VALUES
    ('day', r.day_safety),
    ('night', r.night_safety),
    ('theft', 6 - r.theft_risk), -- 5 was the highest risk, and is now the safest
    ('solo', r.solo_comfort)
) AS rated (key, stars)
JOIN aspects a ON a.key = rated.key;

DROP TABLE safety_note_values, safety_options, safety_dimensions, ratings;

-- The values that an admin chose stay. Only the words change.
DELETE FROM scoring_settings WHERE key = 'min_confirmations';
UPDATE scoring_settings SET description = 'Days until a review counts half as much' WHERE key = 'half_life_days';
UPDATE scoring_settings SET description = 'Reviews needed before a score counts as enough' WHERE key = 'min_ratings';
UPDATE permissions SET description = 'Manage the aspects that reviews rate' WHERE key = 'safety.manage';
