-- +goose Up
ALTER TABLE notifications
    ADD COLUMN message TEXT,
    ADD COLUMN parent_id TEXT,
    ADD COLUMN parent_type TEXT,
    ADD COLUMN parent_name TEXT NOT NULL DEFAULT '',
    ADD COLUMN due_date TIMESTAMPTZ,
    ADD CONSTRAINT notifications_parent_reference_check
        CHECK ((parent_id IS NULL) = (parent_type IS NULL));

-- +goose Down
ALTER TABLE notifications
    DROP CONSTRAINT notifications_parent_reference_check,
    DROP COLUMN due_date,
    DROP COLUMN parent_name,
    DROP COLUMN parent_type,
    DROP COLUMN parent_id,
    DROP COLUMN message;
