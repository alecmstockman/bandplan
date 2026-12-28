package events

import (
	"bandplan/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

var ErrInvalidEventChecklist = errors.New("invalid event checklist template or name")
var ErrEventChecklistForbidden = errors.New("creating event checklists requires event-edit and checklist-create permission")

func (s Store) eventChecklistTemplatesGetBand(ctx context.Context, bandID string) ([]models.Checklist, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT checklist_id, name
		FROM checklist_lists
		WHERE band_id = $1
			AND is_template
		ORDER BY LOWER(name), checklist_id
		`, bandID)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	templates := []models.Checklist{}
	for rows.Next() {
		template := models.Checklist{IsTemplate: true}
		if err := rows.Scan(&template.ChecklistID, &template.Name); err != nil {
			return nil, err
		}
		templates = append(templates, template)
	}
	return templates, rows.Err()
}

func (s Store) eventChecklistsGet(ctx context.Context, eventID, bandID string) ([]models.Checklist, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT
			cl.checklist_id,
			cl.name,
			cl.is_complete,
			cl.source_template_id,
			COUNT(ci.item_id),
			COUNT(ci.item_id)
			FILTER (WHERE ci.is_complete)
		FROM checklist_lists cl
		JOIN events e
			ON e.event_id = cl.event_id
			AND e.band_id = cl.band_id
		LEFT JOIN checklist_items ci
			ON ci.checklist_id = cl.checklist_id
		WHERE cl.event_id = $1
			AND e.band_id = $2
			AND NOT cl.is_template
		GROUP BY cl.id
		ORDER BY LOWER(cl.name), cl.id
	`, eventID, bandID)
	if err != nil {
		return nil, err
	}

	defer rows.Close()
	checklists := []models.Checklist{}

	for rows.Next() {
		var checklist models.Checklist
		if err := rows.Scan(
			&checklist.ChecklistID,
			&checklist.Name,
			&checklist.IsComplete,
			&checklist.SourceTemplateID,
			&checklist.ItemCount,
			&checklist.CompletedCount,
		); err != nil {
			return nil, err
		}
		checklists = append(checklists, checklist)
	}
	return checklists, rows.Err()
}

func eventSeriesChecklistTemplates(ctx context.Context, db eventQueryer, bandID, seriesID string) ([]models.EventChecklistTemplate, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT
			a.attachment_id,
			a.template_id,
			cl.name, a.name,
			a.starts_on,
			a.ends_before
		FROM event_series_checklist_templates a
		JOIN checklist_lists cl
			ON cl.checklist_id = a.template_id
			AND cl.band_id = a.band_id
			AND cl.is_template
		WHERE a.band_id = $1
			AND a.series_id = $2
		ORDER BY a.created_at, a.attachment_id
	`, bandID, seriesID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	attachments := []models.EventChecklistTemplate{}
	for rows.Next() {
		var attachment models.EventChecklistTemplate
		if err := rows.Scan(&attachment.AttachmentID, &attachment.TemplateID, &attachment.TemplateName,
			&attachment.Name, &attachment.StartsOn, &attachment.EndsBefore); err != nil {
			return nil, err
		}
		attachments = append(attachments, attachment)
	}
	return attachments, rows.Err()
}

func (s Store) eventSeriesChecklistTemplatesGet(ctx context.Context, bandID, seriesID string) ([]models.EventChecklistTemplate, error) {
	return eventSeriesChecklistTemplates(ctx, s.db, bandID, seriesID)
}

func createEventChecklist(ctx context.Context, db eventQueryRower, event models.Event, attachment models.EventChecklistTemplate, userID string) error {
	var permitted bool
	if err := db.QueryRowContext(ctx,
		`SELECT EXISTS (
		SELECT 1 FROM band_members
		WHERE band_id = $1
			AND user_id = $2
			AND edit_events
			AND create_todos
	)`, event.BandID, userID).Scan(&permitted); err != nil {
		return err
	}

	if !permitted {
		return ErrEventChecklistForbidden
	}

	var template models.Checklist
	err := db.QueryRowContext(ctx, `
		SELECT
			checklist_id, name,
			COALESCE(description, '')
		FROM checklist_lists
		WHERE checklist_id = $1
			AND band_id = $2
			AND is_template
		FOR SHARE
	`, attachment.TemplateID, event.BandID).Scan(&template.ChecklistID, &template.Name, &template.Description)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrInvalidEventChecklist
	}
	if err != nil {
		return err
	}

	name := attachment.Name
	if name == "" {
		name = template.Name
	}
	if len([]rune(name)) > 120 {
		return ErrInvalidEventChecklist
	}
	id := uuid.NewString()
	if _, err := db.ExecContext(ctx, `
		INSERT INTO
			checklist_lists (
				checklist_id,
				band_id,
				name,
				description,
				event_id,
				source_template_id,
				created_by,
				updated_by
		) VALUES (
			$1, $2, $3, NULLIF($4, ''), $5, $6, $7, $7
		)
	`, id, event.BandID, name, template.Description, event.EventID, template.ChecklistID, userID); err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO
			checklist_items (
				item_id,
				checklist_id,
				name,
				position,
				body,
				created_by,
				updated_by
			)
		SELECT gen_random_uuid()::text, $1, name, position, body, $3, $3
		FROM checklist_items
		WHERE checklist_id = $2
	`, id, template.ChecklistID, userID)
	return err
}

func saveSeriesChecklistTemplate(ctx context.Context, db eventQueryRower, event models.Event, attachment models.EventChecklistTemplate, userID string) error {
	result, err := db.ExecContext(ctx, `
		INSERT INTO
			event_series_checklist_templates (
				attachment_id,
				band_id,
				series_id,
				template_id,
				name,
				starts_on,
				ends_before,
				created_by
			)
		SELECT
			$1, $2, $3, checklist_id,
			$5, $6, $7, $8
		FROM checklist_lists
		WHERE checklist_id = $4
			AND band_id = $2
			AND is_template
	`, uuid.NewString(), event.BandID, event.SeriesID, attachment.TemplateID, attachment.Name,
		attachment.StartsOn, attachment.EndsBefore, userID)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n != 1 {
		return ErrInvalidEventChecklist
	}
	return err
}

func createInitialEventChecklists(ctx context.Context, db eventQueryRower, events []models.Event) error {
	if len(events) == 0 {
		return nil
	}

	first := events[0]

	for _, attachment := range first.ChecklistTemplates {
		if first.SeriesID != "" && first.Recurrence != models.EventRecurrenceNone {
			if err := saveSeriesChecklistTemplate(ctx, db, first, attachment, first.CreatedBy); err != nil {
				return err
			}
		}
		for _, event := range events {
			if err := createEventChecklist(ctx, db, event, attachment, first.CreatedBy); err != nil {
				return err
			}
		}
	}
	return nil
}

func dateInTemplateRange(date time.Time, attachment models.EventChecklistTemplate) bool {
	value := date.Format("2006-01-02")
	return (attachment.StartsOn == nil || value >= attachment.StartsOn.Format("2006-01-02")) &&
		(attachment.EndsBefore == nil || value < attachment.EndsBefore.Format("2006-01-02"))
}

func createNewOccurrenceChecklists(ctx context.Context, db eventQueryer, event models.Event, userID string) error {
	if event.SeriesID == "" {
		return nil
	}
	attachments, err := eventSeriesChecklistTemplates(ctx, db, event.BandID, event.SeriesID)
	if err != nil {
		return err
	}
	for _, attachment := range attachments {
		if dateInTemplateRange(event.EventDate, attachment) {
			if err := createEventChecklist(ctx, db, event, attachment, userID); err != nil {
				return err
			}
		}
	}
	return nil
}

// Scope affects new attachments only; existing copies are never rewritten.
func (s Store) eventChecklistsAdd(ctx context.Context, eventID, bandID, userID string, attachment models.EventChecklistTemplate, scope models.EventRecurrenceUpdate) error {
	if scope != models.EventRecurrenceUpdateThis && scope != models.EventRecurrenceUpdateFuture && scope != models.EventRecurrenceUpdateAll {
		return ErrInvalidEventChecklist
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	target, err := lockEventChecklistTarget(ctx, tx, eventID, bandID)
	if err != nil {
		return err
	}
	if scope == models.EventRecurrenceUpdateThis {
		if err := createEventChecklist(ctx, tx, target, attachment, userID); err != nil {
			return err
		}
	} else {
		if target.SeriesID == "" {
			return ErrInvalidEventChecklist
		}
		if scope == models.EventRecurrenceUpdateFuture {
			attachment.StartsOn = &target.EventDate
		}
		if err := saveSeriesChecklistTemplate(ctx, tx, target, attachment, userID); err != nil {
			return err
		}
		rows, err := tx.QueryContext(ctx, `
			SELECT
				e.event_id,
				e.event_date
			FROM events e
			JOIN event_recurrence er
				ON er.event_id = e.event_id
				AND er.band_id = e.band_id
			WHERE e.band_id = $1
				AND er.series_id = $2
				AND e.event_status = 'active'
				AND e.event_date >= (CURRENT_TIMESTAMP AT TIME ZONE e.time_zone)::date
			ORDER BY e.event_id FOR UPDATE OF e
		`, bandID, target.SeriesID)
		if err != nil {
			return err
		}

		events := []models.Event{}
		for rows.Next() {
			event := models.Event{BandID: bandID}
			if err := rows.Scan(&event.EventID, &event.EventDate); err != nil {
				rows.Close()
				return err
			}
			events = append(events, event)
		}

		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}

		for _, event := range events {
			if dateInTemplateRange(event.EventDate, attachment) {
				if err := createEventChecklist(ctx, tx, event, attachment, userID); err != nil {
					return err
				}
			}
		}
	}
	return tx.Commit()
}

// Lock the series before the event, using the same lock in recurrence updates.
// Advisory locks also cover future instances/configuration with no rows yet.
func lockEventChecklistTarget(ctx context.Context, tx *sql.Tx, eventID, bandID string) (models.Event, error) {
	var event models.Event
	event.EventID, event.BandID = eventID, bandID
	err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(er.series_id, '')
		FROM events e
		LEFT JOIN event_recurrence er
			ON er.event_id = e.event_id
			AND er.band_id = e.band_id
		WHERE e.event_id = $1
			AND e.band_id = $2`, eventID, bandID).Scan(&event.SeriesID)
	if err != nil {
		return event, err
	}

	if event.SeriesID != "" {
		if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, event.SeriesID); err != nil {
			return event, err
		}
	}

	err = tx.QueryRowContext(ctx, `
		SELECT event_date
		FROM events
		WHERE event_id = $1
			AND band_id = $2 FOR UPDATE
	`, eventID, bandID).Scan(&event.EventDate)
	if err != nil {
		return event, err
	}

	var currentSeriesID string
	err = tx.QueryRowContext(ctx,
		`SELECT COALESCE(
			(SELECT series_id FROM event_recurrence
			WHERE event_id = $1 AND band_id = $2), ''
		)`, eventID, bandID).Scan(&currentSeriesID)
	if err == nil && currentSeriesID != event.SeriesID {
		return event, fmt.Errorf("event series changed concurrently; reload and retry")
	}

	return event, err
}

func (s Store) eventChecklistDelete(ctx context.Context, eventID, checklistID, bandID string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := lockEventChecklistTarget(ctx, tx, eventID, bandID); err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx,
		`DELETE FROM checklist_lists
		WHERE checklist_id = $1
			AND event_id = $2
			AND band_id = $3
			AND NOT is_template
		`,
		checklistID, eventID, bandID)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n != 1 {
		return sql.ErrNoRows
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (s Store) eventSeriesChecklistTemplateRemove(ctx context.Context, eventID, attachmentID, bandID string, scope models.EventRecurrenceUpdate) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer tx.Rollback()
	target, err := lockEventChecklistTarget(ctx, tx, eventID, bandID)
	if err != nil {
		return err
	}

	var result sql.Result
	if scope == models.EventRecurrenceUpdateFuture {
		result, err = tx.ExecContext(ctx, `
			UPDATE event_series_checklist_templates
			SET ends_before = LEAST(COALESCE(ends_before, $4::date), $4::date)
			WHERE attachment_id = $1
				AND band_id = $2
				AND series_id = $3
		`, attachmentID, bandID, target.SeriesID, target.EventDate,
		)

	} else if scope == models.EventRecurrenceUpdateAll {
		result, err = tx.ExecContext(ctx, `
			DELETE FROM event_series_checklist_templates
			WHERE attachment_id = $1
				AND band_id = $2
				AND series_id = $3
		`, attachmentID, bandID, target.SeriesID)

	} else {
		return ErrInvalidEventChecklist
	}
	if err != nil {
		return err
	}

	n, err := result.RowsAffected()
	if err == nil && n != 1 {
		return sql.ErrNoRows
	}
	if err != nil {
		return fmt.Errorf("remove series template: %w", err)
	}
	return tx.Commit()
}
