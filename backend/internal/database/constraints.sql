-- SafeStep database constraints
-- Composite foreign keys added via guarded DO blocks so the file is
-- safe to run repeatedly (idempotent). Each block checks pg_constraint
-- by constraint name and relation before issuing ALTER TABLE ADD CONSTRAINT.
-- When a constraint must change (for example reports about cats), the old one
-- is dropped and replaced, so the file works on both fresh and upgraded
-- databases and on every later make migrate.

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'fk_contents_parent_neighborhood'
          AND conrelid = 'contents'::regclass
    ) THEN
        EXECUTE 'ALTER TABLE contents
            ADD CONSTRAINT fk_contents_parent_neighborhood
            FOREIGN KEY (parent_id, neighborhood_id)
            REFERENCES contents(id, neighborhood_id)';
    END IF;
END $$;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'fk_contents_root_neighborhood'
          AND conrelid = 'contents'::regclass
    ) THEN
        EXECUTE 'ALTER TABLE contents
            ADD CONSTRAINT fk_contents_root_neighborhood
            FOREIGN KEY (root_id, neighborhood_id)
            REFERENCES contents(id, neighborhood_id)';
    END IF;
END $$;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'fk_safety_note_values_option_dimension'
          AND conrelid = 'safety_note_values'::regclass
    ) THEN
        EXECUTE 'ALTER TABLE safety_note_values
            ADD CONSTRAINT fk_safety_note_values_option_dimension
            FOREIGN KEY (option_id, dimension_id)
            REFERENCES safety_options(id, dimension_id)';
    END IF;
END $$;

-- Partial unique indexes for administration and moderation models.
-- These are idempotent (IF NOT EXISTS) and safe to run repeatedly.

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_single_owner
    ON users (is_owner) WHERE is_owner;

CREATE UNIQUE INDEX IF NOT EXISTS idx_admin_grants_active_unique
    ON admin_grants (admin_id, permission_id, (coalesce(city_id, 0)))
    WHERE revoked_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_admin_applications_pending_unique
    ON admin_applications (user_id) WHERE status = 'pending';

CREATE UNIQUE INDEX IF NOT EXISTS idx_reports_open_unique
    ON reports (reporter_id, content_id) WHERE status = 'open';

-- A report is about one content item or one person. Databases from before
-- reports about people still have content_id NOT NULL.
ALTER TABLE reports ALTER COLUMN content_id DROP NOT NULL;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'chk_reports_one_target'
          AND conrelid = 'reports'::regclass
    ) THEN
        EXECUTE 'ALTER TABLE reports
            ADD CONSTRAINT chk_reports_one_target
            CHECK (num_nonnulls(content_id, target_user_id) = 1)';
    END IF;
END $$;

CREATE UNIQUE INDEX IF NOT EXISTS idx_reports_open_user_unique
    ON reports (reporter_id, target_user_id) WHERE status = 'open';

-- Reports about cats replaced the old one-target check. Drop it if an older
-- database still has it, then require exactly one of content_id, target_user_id
-- and cat_id. Works on fresh databases (old check absent) and repeated runs.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'chk_reports_one_target'
          AND conrelid = 'reports'::regclass
    ) THEN
        EXECUTE 'ALTER TABLE reports DROP CONSTRAINT chk_reports_one_target';
    END IF;
END $$;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'chk_reports_one_thing'
          AND conrelid = 'reports'::regclass
    ) THEN
        EXECUTE 'ALTER TABLE reports
            ADD CONSTRAINT chk_reports_one_thing
            CHECK (num_nonnulls(content_id, target_user_id, cat_id) = 1)';
    END IF;
END $$;

-- One open report per reporter and cat, like the content and user ones.
CREATE UNIQUE INDEX IF NOT EXISTS idx_reports_open_cat_unique
    ON reports (reporter_id, cat_id) WHERE status = 'open';

-- Donation rules. Days is null exactly for gifts; non-gift days are 7, 30 or 90.
-- The three delete columns are either all null or all set. A gift has no cat_id.
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'chk_donations_days_match_kind'
          AND conrelid = 'donations'::regclass
    ) THEN
        EXECUTE 'ALTER TABLE donations
            ADD CONSTRAINT chk_donations_days_match_kind
            CHECK ((kind = ''gift'' AND days IS NULL)
               OR (kind <> ''gift'' AND days IS NOT NULL AND days IN (7, 30, 90)))';
    END IF;
END $$;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'chk_donations_gift_has_no_cat'
          AND conrelid = 'donations'::regclass
    ) THEN
        EXECUTE 'ALTER TABLE donations
            ADD CONSTRAINT chk_donations_gift_has_no_cat
            CHECK (kind <> ''gift'' OR cat_id IS NULL)';
    END IF;
END $$;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'chk_donations_delete_columns_all_or_none'
          AND conrelid = 'donations'::regclass
    ) THEN
        EXECUTE 'ALTER TABLE donations
            ADD CONSTRAINT chk_donations_delete_columns_all_or_none
            CHECK ((deleted_at IS NULL AND deleted_by_id IS NULL AND delete_reason IS NULL)
               OR (deleted_at IS NOT NULL AND deleted_by_id IS NOT NULL AND delete_reason IS NOT NULL))';
    END IF;
END $$;
