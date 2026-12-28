-- SafeStep database constraints
-- Composite foreign keys added via guarded DO blocks so the file is
-- safe to run repeatedly (idempotent). Each block checks pg_constraint
-- by constraint name and relation before issuing ALTER TABLE ADD CONSTRAINT.
-- Existing constraints are never dropped or recreated.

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
