-- +goose Up
ALTER TABLE chat_members
    ADD COLUMN last_read_message_id TEXT REFERENCES messages(message_id) ON DELETE SET NULL,
    ADD COLUMN last_read_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE chat_members
    DROP COLUMN last_read_message_id,
    DROP COLUMN last_read_at;
