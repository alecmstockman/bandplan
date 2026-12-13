-- +goose Up
ALTER TABLE checklist_lists ADD COLUMN is_template BOOLEAN NOT NULL DEFAULT FALSE;

-- Reconcile historical completion with item progress. Empty lists remain active.
WITH progress AS (
    SELECT cl.checklist_id, COUNT(ci.item_id) > 0 AND BOOL_AND(ci.is_complete) AS complete
    FROM checklist_lists cl
    LEFT JOIN checklist_items ci USING (checklist_id)
    GROUP BY cl.checklist_id
)
UPDATE checklist_lists cl
SET is_complete = p.complete,
    completed_at = CASE WHEN p.complete THEN COALESCE(cl.completed_at, CURRENT_TIMESTAMP) END,
    completed_by = CASE WHEN p.complete THEN COALESCE(cl.completed_by, cl.updated_by, cl.created_by) END
FROM progress p
WHERE p.checklist_id = cl.checklist_id;

-- Serialize item changes per checklist and prevent checking off blueprint items.
-- +goose StatementBegin
CREATE FUNCTION prepare_checklist_item_progress() RETURNS TRIGGER AS $$
DECLARE
    template BOOLEAN;
BEGIN
    SELECT is_template INTO template FROM checklist_lists
    WHERE checklist_id = COALESCE(NEW.checklist_id, OLD.checklist_id)
    FOR UPDATE;
    IF TG_OP <> 'DELETE' AND template THEN
        NEW.is_complete := FALSE;
        NEW.completed_at := NULL;
        NEW.completed_by := NULL;
    END IF;
    IF TG_OP = 'DELETE' THEN RETURN OLD; END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION refresh_checklist_progress() RETURNS TRIGGER AS $$
DECLARE
    target_id TEXT := COALESCE(NEW.checklist_id, OLD.checklist_id);
    complete BOOLEAN;
BEGIN
    SELECT COUNT(*) > 0 AND COALESCE(BOOL_AND(is_complete), FALSE)
    INTO complete FROM checklist_items WHERE checklist_id = target_id;
    UPDATE checklist_lists
    SET is_complete = complete AND NOT is_template,
        completed_at = CASE WHEN complete AND NOT is_template
            THEN COALESCE(completed_at, CURRENT_TIMESTAMP) END,
        completed_by = CASE WHEN complete AND NOT is_template
            THEN COALESCE(completed_by, NEW.updated_by, OLD.updated_by, created_by) END
    WHERE checklist_id = target_id;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER checklist_item_prepare_progress
BEFORE INSERT OR UPDATE OR DELETE ON checklist_items
FOR EACH ROW EXECUTE FUNCTION prepare_checklist_item_progress();

CREATE TRIGGER checklist_item_refresh_progress
AFTER INSERT OR UPDATE OR DELETE ON checklist_items
FOR EACH ROW EXECUTE FUNCTION refresh_checklist_progress();

-- +goose Down
DROP TRIGGER checklist_item_refresh_progress ON checklist_items;
DROP TRIGGER checklist_item_prepare_progress ON checklist_items;
DROP FUNCTION refresh_checklist_progress();
DROP FUNCTION prepare_checklist_item_progress();
ALTER TABLE checklist_lists DROP COLUMN is_template;
