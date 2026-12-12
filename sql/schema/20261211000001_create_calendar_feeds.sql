-- +goose Up
CREATE TABLE calendar_feeds (
    id SERIAL PRIMARY KEY,
    calendar_feed_id TEXT NOT NULL UNIQUE,
    user_id TEXT NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    band_id TEXT NOT NULL REFERENCES bands(band_id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    include_shows BOOLEAN NOT NULL DEFAULT TRUE,
    include_rehearsals BOOLEAN NOT NULL DEFAULT TRUE,
    include_other BOOLEAN NOT NULL DEFAULT TRUE,
    include_tasks BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    revoked_at TIMESTAMPTZ
);

CREATE INDEX idx_calendar_feeds_user_band
    ON calendar_feeds(user_id, band_id);

CREATE INDEX idx_calendar_feeds_band_id
    ON calendar_feeds(band_id);

-- +goose Down
DROP TABLE calendar_feeds;
