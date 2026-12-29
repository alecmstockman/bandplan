package events

import (
	"bandplan/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

var ErrEventRecurrenceCountTooSmall = errors.New("recurrence count is too small")

type eventSeriesOccurrence struct {
	EventID      string
	Slug         string
	EventDate    time.Time
	RecurrenceID string
	CreatedAt    time.Time
	CreatedBy    string
	TodoListID   string
}

func (s Store) updateEventSeries(
	ctx context.Context,
	target models.Event,
	original models.Event,
	scope models.EventRecurrenceUpdate,
	inviteeIDs []string,
	editAttendance bool,
) (models.Event, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.Event{}, fmt.Errorf("EventsTableUpdateEventSeries - begin: %w", err)
	}
	defer tx.Rollback()
	seriesID := original.SeriesID
	var rows *sql.Rows
	if seriesID == "" {
		// Lock the standalone event as occurrence zero. A concurrent conversion
		// changes recurrence, so a second save cannot start another series.
		seriesID = target.SeriesID
		rows, err = tx.QueryContext(ctx, `
			SELECT event_id, slug, event_date, $3::text, created_at, created_by, COALESCE(todo_list_id, '')
			FROM events
			WHERE band_id = $1 AND event_id = $2 AND recurrence = $4
			FOR UPDATE
		`, original.BandID, original.EventID, target.RecurrenceID, models.EventRecurrenceNone)
	} else {
		if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, original.SeriesID); err != nil {
			return models.Event{}, err
		}

		rows, err = tx.QueryContext(ctx, `
			SELECT
				e.event_id,
				e.slug,
				e.event_date,
				er.recurrence_id,
				e.created_at,
				e.created_by,
				COALESCE(e.todo_list_id, '')
			FROM events e
			JOIN event_recurrence er
				ON er.event_id = e.event_id
				AND er.band_id = e.band_id
			WHERE e.band_id = $1
				AND er.series_id = $2
			ORDER BY e.event_date, e.event_id
			FOR UPDATE OF e, er
		`, original.BandID, original.SeriesID)
	}
	if err != nil {
		return models.Event{}, fmt.Errorf("EventsTableUpdateEventSeries - load series: %w", err)
	}

	series := []eventSeriesOccurrence{}
	for rows.Next() {
		var occurrence eventSeriesOccurrence
		if err := rows.Scan(
			&occurrence.EventID,
			&occurrence.Slug,
			&occurrence.EventDate,
			&occurrence.RecurrenceID,
			&occurrence.CreatedAt,
			&occurrence.CreatedBy,
			&occurrence.TodoListID,
		); err != nil {
			rows.Close()
			return models.Event{}, fmt.Errorf("EventsTableUpdateEventSeries - scan series: %w", err)
		}
		series = append(series, occurrence)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return models.Event{}, fmt.Errorf("EventsTableUpdateEventSeries - iterate series: %w", err)
	}
	rows.Close()

	targetIndex := -1
	for i := range series {
		if series[i].EventID == original.EventID {
			targetIndex = i
			break
		}
	}
	if targetIndex < 0 {
		return models.Event{}, fmt.Errorf("EventsTableUpdateEventSeries - target event is not in series")
	}

	affected := series
	desiredTargetIndex := targetIndex
	if scope == models.EventRecurrenceUpdateFuture {
		affected = series[targetIndex:]
		desiredTargetIndex = 0
		seriesID = uuid.NewString()
		// Carry configuration forward when an event edit splits a series.
		if target.Recurrence != models.EventRecurrenceNone {
			if _, err := tx.ExecContext(ctx, `
			INSERT INTO event_series_checklist_templates
				(attachment_id, band_id, series_id, template_id, name, starts_on, ends_before, created_by)
			SELECT gen_random_uuid()::text, band_id, $1, template_id, name, starts_on, ends_before, $2
			FROM event_series_checklist_templates WHERE band_id = $3 AND series_id = $4
			`, seriesID, target.UpdatedBy, target.BandID, original.SeriesID); err != nil {
				return models.Event{}, err
			}
		}
	}

	desiredCount := len(affected)
	if target.Recurrence != models.EventRecurrenceNone {
		desiredCount = target.RecurrenceCount
		if desiredCount <= 0 {
			return models.Event{}, ErrEventRecurrenceCountTooSmall
		}
		if scope == models.EventRecurrenceUpdateAll && desiredCount <= targetIndex {
			return models.Event{}, ErrEventRecurrenceCountTooSmall
		}
	}

	if desiredCount < len(affected) {
		for _, occurrence := range affected[desiredCount:] {
			if _, err := tx.ExecContext(ctx, `
				DELETE FROM events
				WHERE event_id = $1
					AND band_id = $2
			`, occurrence.EventID, target.BandID); err != nil {
				return models.Event{}, fmt.Errorf("EventsTableUpdateEventSeries - remove excess occurrence: %w", err)
			}
		}
	}

	if scope == models.EventRecurrenceUpdateFuture && targetIndex > 0 {
		if _, err := tx.ExecContext(ctx, `
			UPDATE event_recurrence
			SET recurrence_count = $1,
				updated_at = CURRENT_TIMESTAMP,
				updated_by = $2
			WHERE band_id = $3
				AND series_id = $4
				AND event_id <> ALL($5::text[])
		`, targetIndex, target.UpdatedBy, target.BandID, original.SeriesID, pq.Array(occurrenceIDs(affected))); err != nil {
			return models.Event{}, fmt.Errorf("EventsTableUpdateEventSeries - update past series count: %w", err)
		}
	}

	nameChanged := target.Name != original.Name
	recurrenceChanged := target.Recurrence != original.Recurrence
	result := models.Event{}
	updatedIDs := make([]string, 0, desiredCount)
	newEventIDs := make([]string, 0)

	for index := 0; index < desiredCount; index++ {
		isNew := index >= len(affected)
		var occurrence eventSeriesOccurrence
		if isNew {
			occurrence.EventID = uuid.NewString()
			occurrence.RecurrenceID = uuid.NewString()
			occurrence.CreatedBy = target.UpdatedBy
		} else {
			occurrence = affected[index]
		}

		event := target
		event.EventID = occurrence.EventID
		event.SeriesID = seriesID
		event.RecurrenceID = occurrence.RecurrenceID
		event.CreatedAt = occurrence.CreatedAt
		event.CreatedBy = occurrence.CreatedBy

		if target.Recurrence == models.EventRecurrenceNone {
			event.SeriesID = ""
			event.RecurrenceID = ""
			event.RecurrenceCount = 0
			event.EventDate = shiftSeriesDate(
				occurrence.EventDate,
				original.EventDate,
				target.EventDate,
			)
		} else if !recurrenceChanged && !isNew {
			event.EventDate = shiftSeriesDate(
				occurrence.EventDate,
				original.EventDate,
				target.EventDate,
			)
		} else if !recurrenceChanged {
			shiftedSeriesStart := shiftSeriesDate(
				series[0].EventDate,
				original.EventDate,
				target.EventDate,
			)
			absoluteIndex := index
			if scope == models.EventRecurrenceUpdateFuture {
				absoluteIndex += targetIndex
			}
			event.EventDate = eventRecurrenceDate(
				shiftedSeriesStart,
				target.Recurrence,
				absoluteIndex,
			)
		} else {
			event.EventDate = eventRecurrenceDate(
				target.EventDate,
				target.Recurrence,
				index-desiredTargetIndex,
			)
		}
		applyEventSchedule(&event, target, event.EventDate)

		isTarget := occurrence.EventID == original.EventID
		if isTarget {
			event.Slug = target.Slug
			event.TodoListID = target.TodoListID
		} else {
			if isNew || nameChanged {
				event.Slug = fmt.Sprintf("%s-%s", target.Slug, occurrence.EventID[:8])
			} else {
				event.Slug = occurrence.Slug
			}
			if isNew {
				event.TodoListID = ""
			} else {
				event.TodoListID = occurrence.TodoListID
			}
		}

		if isNew {
			event.ID = 0
			event.UpdatedAt = time.Time{}
			event, err = eventsTableCreateEvent(ctx, tx, event)
			newEventIDs = append(newEventIDs, event.EventID)
		} else {
			event, err = eventsTableUpdateEvent(ctx, tx, event)
		}
		if err != nil {
			return models.Event{}, fmt.Errorf("EventsTableUpdateEventSeries - save occurrence: %w", err)
		}
		if isNew {
			if err := createNewOccurrenceChecklists(ctx, tx, event, target.UpdatedBy); err != nil {
				return models.Event{}, fmt.Errorf("create occurrence checklists: %w", err)
			}
		}

		updatedIDs = append(updatedIDs, event.EventID)
		if isTarget {
			result = event
		}
	}

	if result.EventID == "" {
		return models.Event{}, ErrEventRecurrenceCountTooSmall
	}

	for _, eventID := range newEventIDs {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO event_attendance (
				event_attendance_id,
				event_id,
				user_id,
				status
			)
			SELECT
				gen_random_uuid()::text,
				$1,
				user_id,
				status
			FROM event_attendance
			WHERE event_id = $2
			ON CONFLICT (event_id, user_id) DO NOTHING
		`, eventID, original.EventID); err != nil {
			return models.Event{}, fmt.Errorf("EventsTableUpdateEventSeries - copy attendance: %w", err)
		}
	}

	if editAttendance {
		if err := updateEventSeriesAttendance(ctx, tx, updatedIDs, target.BandID, inviteeIDs); err != nil {
			return models.Event{}, err
		}
	}

	if desiredCount < len(affected) {
		updatedIDs = append(updatedIDs, occurrenceIDs(affected[desiredCount:])...)
	}
	if err := syncEventReminders(ctx, tx, target.BandID, target.UpdatedBy, updatedIDs); err != nil {
		return models.Event{}, err
	}

	if err := tx.Commit(); err != nil {
		return models.Event{}, fmt.Errorf("EventsTableUpdateEventSeries - commit: %w", err)
	}
	return result, nil
}

func updateEventSeriesAttendance(
	ctx context.Context,
	tx *sql.Tx,
	eventIDs []string,
	bandID string,
	inviteeIDs []string,
) error {
	for _, eventID := range eventIDs {
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM event_attendance ea
			USING band_members bm
			WHERE ea.event_id = $1
				AND bm.band_id = $2
				AND bm.user_id = ea.user_id
				AND ea.user_id <> ALL($3::text[])
		`, eventID, bandID, pq.Array(inviteeIDs)); err != nil {
			return fmt.Errorf("EventsTableUpdateEventSeries - remove invitees: %w", err)
		}

		if _, err := tx.ExecContext(ctx, `
			INSERT INTO event_attendance (event_attendance_id, event_id, user_id, status)
			SELECT gen_random_uuid()::text, $1, bm.user_id, $4
			FROM band_members bm
			WHERE bm.band_id = $2
				AND bm.user_id = ANY($3::text[])
			ON CONFLICT (event_id, user_id) DO NOTHING
		`, eventID, bandID, pq.Array(inviteeIDs), models.EventAttendanceUnseen); err != nil {
			return fmt.Errorf("EventsTableUpdateEventSeries - add invitees: %w", err)
		}
	}
	return nil
}

func occurrenceIDs(occurrences []eventSeriesOccurrence) []string {
	ids := make([]string, 0, len(occurrences))
	for _, occurrence := range occurrences {
		ids = append(ids, occurrence.EventID)
	}
	return ids
}

func eventRecurrenceDate(anchor time.Time, recurrence models.EventRecurrence, offset int) time.Time {
	switch recurrence {
	case models.EventRecurrenceDaily:
		return anchor.AddDate(0, 0, offset)
	case models.EventRecurrenceWeekly:
		return anchor.AddDate(0, 0, 7*offset)
	case models.EventRecurrenceBiweekly:
		return anchor.AddDate(0, 0, 14*offset)
	case models.EventRecurrenceMonthly:
		return addMonthsClamped(anchor, offset)
	case models.EventRecurrenceYearly:
		return addMonthsClamped(anchor, 12*offset)
	default:
		return anchor
	}
}

func addMonthsClamped(value time.Time, months int) time.Time {
	first := time.Date(value.Year(), value.Month()+time.Month(months), 1, 0, 0, 0, 0, value.Location())
	lastDay := time.Date(first.Year(), first.Month()+1, 0, 0, 0, 0, 0, first.Location()).Day()
	day := value.Day()
	if day > lastDay {
		day = lastDay
	}
	return time.Date(first.Year(), first.Month(), day, 0, 0, 0, 0, value.Location())
}

func shiftSeriesDate(value, oldTarget, newTarget time.Time) time.Time {
	offset := calendarDayDifference(oldTarget, value)
	return newTarget.AddDate(0, 0, offset)
}

func applyEventSchedule(event *models.Event, template models.Event, occurrenceDate time.Time) {
	event.EndDate = shiftOptionalDate(template.EndDate, template.EventDate, occurrenceDate)
	event.StartTime = shiftOptionalTime(template.StartTime, template.EventDate, occurrenceDate, template.Timezone)
	event.EndTime = shiftOptionalTime(template.EndTime, template.EventDate, occurrenceDate, template.Timezone)
	event.LoadInTime = shiftOptionalTime(template.LoadInTime, template.EventDate, occurrenceDate, template.Timezone)
	event.LoadUpTime = shiftOptionalTime(template.LoadUpTime, template.EventDate, occurrenceDate, template.Timezone)
	event.DoorTime = shiftOptionalTime(template.DoorTime, template.EventDate, occurrenceDate, template.Timezone)
	event.LoadOutTime = shiftOptionalTime(template.LoadOutTime, template.EventDate, occurrenceDate, template.Timezone)
	event.CallTime = shiftOptionalTime(template.CallTime, template.EventDate, occurrenceDate, template.Timezone)
	event.SoundCheckTime = shiftOptionalTime(template.SoundCheckTime, template.EventDate, occurrenceDate, template.Timezone)
	event.SetTime = shiftOptionalTime(template.SetTime, template.EventDate, occurrenceDate, template.Timezone)
}

func shiftOptionalDate(value *time.Time, templateDate, occurrenceDate time.Time) *time.Time {
	if value == nil {
		return nil
	}
	shifted := occurrenceDate.AddDate(0, 0, calendarDayDifference(templateDate, *value))
	return &shifted
}

func shiftOptionalTime(value *time.Time, templateDate, occurrenceDate time.Time, timezone string) *time.Time {
	if value == nil {
		return nil
	}
	location, err := time.LoadLocation(timezone)
	if err != nil {
		location = value.Location()
	}
	local := value.In(location)
	date := occurrenceDate.AddDate(0, 0, calendarDayDifference(templateDate, local))
	shifted := time.Date(
		date.Year(),
		date.Month(),
		date.Day(),
		local.Hour(),
		local.Minute(),
		local.Second(),
		local.Nanosecond(),
		location,
	)
	return &shifted
}

func calendarDayDifference(start, end time.Time) int {
	startUTC := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, time.UTC)
	endUTC := time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, time.UTC)
	return int(endUTC.Sub(startUTC).Hours() / 24)
}

func (s Store) eventImageInUse(ctx context.Context, imageID string) (bool, error) {
	if imageID == "" {
		return false, nil
	}

	var inUse bool
	if err := s.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM events
			WHERE image_id = $1
		)
	`, imageID).Scan(&inUse); err != nil {
		return false, fmt.Errorf("EventsTableEventImageInUse - query: %w", err)
	}
	return inUse, nil
}
