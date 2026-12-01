-- +goose Up
ALTER TABLE users
    ADD COLUMN last_active_at TIMESTAMPTZ;

UPDATE users
    SET last_active_at = created_at;

ALTER TABLE users
    ALTER COLUMN last_active_at SET DEFAULT CURRENT_TIMESTAMP,
    ALTER COLUMN last_active_at SET NOT NULL;

-- +goose Down
ALTER TABLE users
    DROP COLUMN last_active_at;
