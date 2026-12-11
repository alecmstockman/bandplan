-- +goose Up
ALTER TABLE events
    ADD COLUMN load_up_time TIMESTAMPTZ,
    ADD COLUMN door_time TIMESTAMPTZ,
    ADD COLUMN load_out_time TIMESTAMPTZ,
    ADD COLUMN call_time TIMESTAMPTZ;

-- +goose Down
ALTER TABLE events
    DROP COLUMN call_time,
    DROP COLUMN load_out_time,
    DROP COLUMN door_time,
    DROP COLUMN load_up_time;
