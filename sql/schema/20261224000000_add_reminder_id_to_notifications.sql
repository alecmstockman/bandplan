-- +goose Up
ALTER TABLE notifications
    ADD COLUMN reminder_id TEXT,
    ADD CONSTRAINT notifications_reminder_id_unique UNIQUE (reminder_id);

-- +goose Down
ALTER TABLE notifications
    DROP COLUMN reminder_id;
