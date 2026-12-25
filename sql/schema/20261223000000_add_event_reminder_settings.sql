-- +goose Up
ALTER TABLE events
    ADD COLUMN reminder_time_of BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN reminder_five_min_before BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN reminder_thirty_min_before BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN reminder_hour_before BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN reminder_day_before BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down
ALTER TABLE events
    DROP COLUMN reminder_day_before,
    DROP COLUMN reminder_hour_before,
    DROP COLUMN reminder_thirty_min_before,
    DROP COLUMN reminder_five_min_before,
    DROP COLUMN reminder_time_of;
