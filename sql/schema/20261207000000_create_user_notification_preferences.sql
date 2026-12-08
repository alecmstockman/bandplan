-- +goose Up

-- Master switches preserve individual preferences when a channel is disabled.
CREATE TABLE user_app_notifications (
    id SERIAL PRIMARY KEY,
    user_id TEXT NOT NULL UNIQUE REFERENCES users(user_id) ON DELETE CASCADE,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,

    song_updates BOOLEAN NOT NULL DEFAULT TRUE,

    event_created BOOLEAN NOT NULL DEFAULT TRUE,
    event_updated BOOLEAN NOT NULL DEFAULT TRUE,
    event_deleted BOOLEAN NOT NULL DEFAULT TRUE,
    event_invite BOOLEAN NOT NULL DEFAULT TRUE,
    event_cancelled BOOLEAN NOT NULL DEFAULT TRUE,

    todo_list_updates BOOLEAN NOT NULL DEFAULT TRUE,
    todo_list_assigned BOOLEAN NOT NULL DEFAULT TRUE,

    checklist_updates BOOLEAN NOT NULL DEFAULT TRUE,
    checklist_assigned BOOLEAN NOT NULL DEFAULT TRUE,

    chat_updates BOOLEAN NOT NULL DEFAULT TRUE,
    chat_mention BOOLEAN NOT NULL DEFAULT TRUE,
    chat_message BOOLEAN NOT NULL DEFAULT TRUE,

    setlist_updates BOOLEAN NOT NULL DEFAULT TRUE,

    new_member BOOLEAN NOT NULL DEFAULT TRUE,
    band_updated BOOLEAN NOT NULL DEFAULT TRUE,
    todo_reminder BOOLEAN NOT NULL DEFAULT TRUE,
    event_reminder BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE user_push_notifications (
    id SERIAL PRIMARY KEY,
    user_id TEXT NOT NULL UNIQUE REFERENCES users(user_id) ON DELETE CASCADE,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,

    song_updates BOOLEAN NOT NULL DEFAULT TRUE,

    event_created BOOLEAN NOT NULL DEFAULT TRUE,
    event_updated BOOLEAN NOT NULL DEFAULT TRUE,
    event_deleted BOOLEAN NOT NULL DEFAULT TRUE,
    event_invite BOOLEAN NOT NULL DEFAULT TRUE,
    event_cancelled BOOLEAN NOT NULL DEFAULT TRUE,

    todo_list_updates BOOLEAN NOT NULL DEFAULT TRUE,
    todo_list_assigned BOOLEAN NOT NULL DEFAULT TRUE,

    checklist_updates BOOLEAN NOT NULL DEFAULT TRUE,
    checklist_assigned BOOLEAN NOT NULL DEFAULT TRUE,

    chat_updates BOOLEAN NOT NULL DEFAULT TRUE,
    chat_mention BOOLEAN NOT NULL DEFAULT TRUE,
    chat_message BOOLEAN NOT NULL DEFAULT TRUE,

    setlist_updates BOOLEAN NOT NULL DEFAULT TRUE,

    new_member BOOLEAN NOT NULL DEFAULT TRUE,
    band_updated BOOLEAN NOT NULL DEFAULT TRUE,
    todo_reminder BOOLEAN NOT NULL DEFAULT TRUE,
    event_reminder BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE user_email_notifications (
    id SERIAL PRIMARY KEY,
    user_id TEXT NOT NULL UNIQUE REFERENCES users(user_id) ON DELETE CASCADE,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,

    song_updates BOOLEAN NOT NULL DEFAULT FALSE,

    event_created BOOLEAN NOT NULL DEFAULT TRUE,
    event_updated BOOLEAN NOT NULL DEFAULT TRUE,
    event_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    event_invite BOOLEAN NOT NULL DEFAULT TRUE,
    event_cancelled BOOLEAN NOT NULL DEFAULT TRUE,

    todo_list_updates BOOLEAN NOT NULL DEFAULT FALSE,
    todo_list_assigned BOOLEAN NOT NULL DEFAULT FALSE,

    checklist_updates BOOLEAN NOT NULL DEFAULT FALSE,
    checklist_assigned BOOLEAN NOT NULL DEFAULT FALSE,

    chat_updates BOOLEAN NOT NULL DEFAULT FALSE,
    chat_mention BOOLEAN NOT NULL DEFAULT FALSE,
    chat_message BOOLEAN NOT NULL DEFAULT FALSE,

    setlist_updates BOOLEAN NOT NULL DEFAULT TRUE,

    new_member BOOLEAN NOT NULL DEFAULT TRUE,
    band_updated BOOLEAN NOT NULL DEFAULT FALSE,
    todo_reminder BOOLEAN NOT NULL DEFAULT FALSE,
    event_reminder BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Backfill existing users using each channel's defaults.
INSERT INTO user_app_notifications (user_id)
SELECT user_id FROM users;

INSERT INTO user_push_notifications (user_id)
SELECT user_id FROM users;

INSERT INTO user_email_notifications (user_id)
SELECT user_id FROM users;

-- +goose Down

DROP TABLE user_email_notifications;
DROP TABLE user_push_notifications;
DROP TABLE user_app_notifications;
