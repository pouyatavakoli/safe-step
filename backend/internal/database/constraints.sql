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
