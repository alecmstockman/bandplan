-- +goose Up
-- Do not silently move an existing checklist between events or delete a shared
-- checklist later through the new event-ownership cascade.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM events e JOIN checklist_lists cl ON cl.checklist_id = e.checklist_id
        WHERE cl.event_id IS NOT NULL AND cl.event_id <> e.event_id
    ) THEN
        RAISE EXCEPTION 'Conflicting event/checklist links: reconcile events.checklist_id and checklist_lists.event_id before migrating';
    END IF;
    IF EXISTS (
        SELECT 1 FROM checklist_lists cl
        WHERE (cl.event_id IS NOT NULL OR EXISTS (SELECT 1 FROM events e WHERE e.checklist_id = cl.checklist_id))
          AND (cl.is_template
            OR EXISTS (SELECT 1 FROM songs s WHERE s.checklist_id = cl.checklist_id)
            OR EXISTS (SELECT 1 FROM setlists s WHERE s.checklist_id = cl.checklist_id)
            OR EXISTS (SELECT 1 FROM todo_items t WHERE t.checklist_id = cl.checklist_id))
    ) THEN
        RAISE EXCEPTION 'Event checklists include templates or checklists shared with other records: make independent copies before migrating';
    END IF;
    IF EXISTS (
        SELECT 1 FROM checklist_lists cl JOIN events e
          ON e.event_id = cl.event_id OR e.checklist_id = cl.checklist_id
        WHERE cl.band_id IS NOT NULL AND cl.band_id <> e.band_id
    ) THEN
        RAISE EXCEPTION 'Event checklist belongs to a different band: reconcile ownership before migrating';
    END IF;
END;
$$;
-- +goose StatementEnd

UPDATE checklist_lists cl SET event_id = e.event_id
FROM events e WHERE e.checklist_id = cl.checklist_id;

-- All existing attachments become event-owned, retaining their items/progress.
UPDATE checklist_lists cl SET band_id = e.band_id, user_id = NULL
FROM events e WHERE e.event_id = cl.event_id;

ALTER TABLE events DROP COLUMN checklist_id;
ALTER TABLE checklist_lists DROP CONSTRAINT checklist_lists_event_id_fkey;
ALTER TABLE checklist_lists ADD CONSTRAINT checklist_lists_event_id_fkey
    FOREIGN KEY (event_id) REFERENCES events(event_id) ON DELETE CASCADE;
ALTER TABLE checklist_lists ADD CONSTRAINT checklist_event_owned
    CHECK (event_id IS NULL OR (band_id IS NOT NULL AND user_id IS NULL AND NOT is_template));
ALTER TABLE checklist_lists ADD COLUMN source_template_id TEXT
    REFERENCES checklist_lists(checklist_id) ON DELETE SET NULL;
CREATE INDEX idx_checklists_event_id ON checklist_lists(event_id) WHERE event_id IS NOT NULL;

-- Repeated use of a template is intentional: each row is a separate attachment.
-- Date boundaries allow "this and future" changes without rewriting copies.
CREATE TABLE event_series_checklist_templates (
    attachment_id TEXT PRIMARY KEY,
    band_id TEXT NOT NULL REFERENCES bands(band_id) ON DELETE CASCADE,
    series_id TEXT NOT NULL,
    template_id TEXT NOT NULL REFERENCES checklist_lists(checklist_id) ON DELETE CASCADE,
    name TEXT NOT NULL DEFAULT '',
    starts_on DATE,
    ends_before DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by TEXT NOT NULL REFERENCES users(user_id)
);
CREATE INDEX idx_event_series_checklist_templates_series
    ON event_series_checklist_templates(band_id, series_id);

-- The existing recurrence schema has no parent series table to reference.
-- +goose StatementBegin
CREATE FUNCTION cleanup_event_series_checklist_templates() RETURNS TRIGGER AS $$
BEGIN
    DELETE FROM event_series_checklist_templates a
    WHERE a.band_id = OLD.band_id AND a.series_id = OLD.series_id
      AND NOT EXISTS (SELECT 1 FROM event_recurrence er
          WHERE er.band_id = a.band_id AND er.series_id = a.series_id);
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd
CREATE TRIGGER event_series_checklist_templates_cleanup
AFTER DELETE OR UPDATE ON event_recurrence
FOR EACH ROW EXECUTE FUNCTION cleanup_event_series_checklist_templates();

-- +goose Down
-- A single legacy link cannot represent multiple attachments without data loss.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM checklist_lists WHERE event_id IS NOT NULL GROUP BY event_id HAVING COUNT(*) > 1) THEN
        RAISE EXCEPTION 'Cannot roll back while events have multiple checklists; reduce to one per event first';
    END IF;
END;
$$;
-- +goose StatementEnd
DROP TRIGGER event_series_checklist_templates_cleanup ON event_recurrence;
DROP FUNCTION cleanup_event_series_checklist_templates();
DROP TABLE event_series_checklist_templates;
DROP INDEX idx_checklists_event_id;
ALTER TABLE checklist_lists DROP COLUMN source_template_id;
ALTER TABLE checklist_lists DROP CONSTRAINT checklist_event_owned;
ALTER TABLE checklist_lists DROP CONSTRAINT checklist_lists_event_id_fkey;
ALTER TABLE checklist_lists ADD CONSTRAINT checklist_lists_event_id_fkey
    FOREIGN KEY (event_id) REFERENCES events(event_id) ON DELETE SET NULL;
ALTER TABLE events ADD COLUMN checklist_id TEXT REFERENCES checklist_lists(checklist_id) ON DELETE SET NULL;
UPDATE events e SET checklist_id = cl.checklist_id FROM checklist_lists cl WHERE cl.event_id = e.event_id;
CREATE UNIQUE INDEX idx_events_checklist_id ON events(checklist_id) WHERE checklist_id IS NOT NULL;
