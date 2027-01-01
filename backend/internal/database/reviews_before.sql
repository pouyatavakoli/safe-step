-- Makes room for the new models in a database from before reviews. AutoMigrate
-- keeps a check that exists and cannot add a required column to a table with
-- rows, so both are dealt with here.

-- AutoMigrate adds the new check, which allows only reviews and comments.
ALTER TABLE contents DROP CONSTRAINT IF EXISTS chk_contents_kind;
UPDATE contents SET kind = 'review' WHERE kind IN ('post', 'tip', 'note', 'photo');

-- The scores are only a cache. Service.RecalculateMissing fills it again.
DELETE FROM neighborhood_scores;
ALTER TABLE neighborhood_scores
    DROP COLUMN IF EXISTS day,
    DROP COLUMN IF EXISTS night,
    DROP COLUMN IF EXISTS theft_safety,
    DROP COLUMN IF EXISTS solo_comfort,
    DROP COLUMN IF EXISTS rating_count;
