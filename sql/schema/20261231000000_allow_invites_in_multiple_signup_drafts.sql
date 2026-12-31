-- +goose Up
ALTER TABLE user_registrations DROP CONSTRAINT user_registrations_access_code_hash_key;

-- +goose Down
-- Rollback requires any drafts sharing a code to be resolved first.
ALTER TABLE user_registrations ADD UNIQUE (access_code_hash);
