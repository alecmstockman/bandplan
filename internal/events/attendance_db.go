package events

import (
	"bandplan/internal/models"
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

func (s Store) createEventWithAttendance(ctx context.Context, event models.Event, attendance []models.EventAttendance) (models.Event, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.Event{}, fmt.Errorf("EventsTableCreateEventWithAttendance - begin: %w", err)
	}
	defer tx.Rollback()

	var events []models.Event
	if event.Recurrence != models.EventRecurrenceNone && event.RecurrenceCount > 0 {
		events, err = eventsTableCreateRecurringEvent(ctx, tx, event)
		if err != nil {
			return models.Event{}, err
		}
		event = events[0]
	} else {
		event, err = eventsTableCreateEvent(ctx, tx, event)
		if err != nil {
			return models.Event{}, err
		}
		events = []models.Event{event}
	}

	if err := createInitialEventChecklists(ctx, tx, events); err != nil {
		return models.Event{}, err
	}
	query := `
		INSERT INTO event_attendance (
			event_attendance_id,
			event_id,
			user_id,
			status
		) VALUES ($1, $2, $3, $4)
	`

	for eventIndex, createdEvent := range events {
		for _, attendee := range attendance {
			attendanceID := attendee.EventAttendanceID
			if eventIndex > 0 {
				attendanceID = uuid.NewString()
			}
			if _, err := tx.ExecContext(
				ctx,
				query,
				attendanceID,
				createdEvent.EventID,
				attendee.UserID,
				attendee.Status,
			); err != nil {
				return models.Event{}, fmt.Errorf("EventsTableCreateEventWithAttendance - insert attendance: %w", err)
			}
		}
	}

	if event.ReminderTimeOf || event.ReminderFiveMinBefore || event.ReminderThirtyMinBefore ||
		event.ReminderHourBefore || event.ReminderDayBefore {
		eventIDs := make([]string, 0, len(events))
		for _, occurrence := range events {
			eventIDs = append(eventIDs, occurrence.EventID)
		}
		if err := syncEventReminders(ctx, tx, event.BandID, event.CreatedBy, eventIDs); err != nil {
			return models.Event{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return models.Event{}, fmt.Errorf("EventsTableCreateEventWithAttendance - commit: %w", err)
	}

	return event, nil
}

func (s Store) updateEventWithAttendance(ctx context.Context, event models.Event, inviteeIDs []string) (models.Event, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.Event{}, fmt.Errorf("EventsTableUpdateEventWithAttendance - begin: %w", err)
	}
	defer tx.Rollback()

	event, err = eventsTableUpdateEvent(ctx, tx, event)
	if err != nil {
		return models.Event{}, err
	}

	_, err = tx.ExecContext(ctx, `
		DELETE FROM event_attendance ea
		USING band_members bm
		WHERE ea.event_id = $1
			AND bm.band_id = $2
			AND bm.user_id = ea.user_id
			AND ea.user_id <> ALL($3::text[])
	`, event.EventID, event.BandID, pq.Array(inviteeIDs))
	if err != nil {
		return models.Event{}, fmt.Errorf("EventsTableUpdateEventWithAttendance - remove invitees: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO event_attendance (event_attendance_id, event_id, user_id, status)
		SELECT gen_random_uuid()::text, $1, bm.user_id, $4
		FROM band_members bm
		WHERE bm.band_id = $2
			AND bm.user_id = ANY($3::text[])
		ON CONFLICT (event_id, user_id) DO NOTHING
	`, event.EventID, event.BandID, pq.Array(inviteeIDs), models.EventAttendanceUnseen)
	if err != nil {
		return models.Event{}, fmt.Errorf("EventsTableUpdateEventWithAttendance - add invitees: %w", err)
	}

	if err := syncEventReminders(ctx, tx, event.BandID, event.UpdatedBy, []string{event.EventID}); err != nil {
		return models.Event{}, err
	}

	if err := tx.Commit(); err != nil {
		return models.Event{}, fmt.Errorf("EventsTableUpdateEventWithAttendance - commit: %w", err)
	}
	return event, nil
}

func (s Store) eventAttendanceGetByEventID(ctx context.Context, eventID, bandID string) ([]models.EventAttendance, error) {
	query := `
		SELECT
			ea.id,
			ea.event_attendance_id,
			ea.event_id,
			ea.user_id,
			u.display_name,
			ea.status,
			ea.created_at,
			ea.updated_at
		FROM event_attendance ea
		JOIN events e
			ON e.event_id = ea.event_id
		JOIN users u
			ON u.user_id = ea.user_id
		WHERE ea.event_id = $1
			AND e.band_id = $2
		ORDER BY
			CASE ea.status
				WHEN 'confirmed' THEN 1
				WHEN 'maybe' THEN 2
				WHEN 'cannot' THEN 3
				ELSE 4
			END,
			u.display_name
	`

	rows, err := s.db.QueryContext(ctx, query, eventID, bandID)
	if err != nil {
		return nil, fmt.Errorf("EventAttendanceGetByEventID - query: %w", err)
	}
	defer rows.Close()

	attendance := []models.EventAttendance{}
	for rows.Next() {
		var attendee models.EventAttendance
		if err := rows.Scan(
			&attendee.ID,
			&attendee.EventAttendanceID,
			&attendee.EventID,
			&attendee.UserID,
			&attendee.DisplayName,
			&attendee.Status,
			&attendee.CreatedAt,
			&attendee.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("EventAttendanceGetByEventID - scan: %w", err)
		}
		attendance = append(attendance, attendee)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("EventAttendanceGetByEventID - rows: %w", err)
	}

	return attendance, nil
}

func (s Store) eventAttendanceUpdateStatus(ctx context.Context, eventID, bandID, userID string, status models.EventAttendanceStatus) (bool, bool, error) {
	query := `
		UPDATE event_attendance ea
		SET
			status = $4,
			updated_at = CURRENT_TIMESTAMP
		FROM events e
		WHERE ea.event_id = e.event_id
			AND ea.event_id = $1
			AND ea.user_id = $2
			AND e.band_id = $3;
	`

	countQuery := `
		SELECT
			COUNT(*) FILTER (WHERE ea.status = 'confirmed') AS confirmed_count,
			COUNT(*) AS attendance_count
		FROM event_attendance AS ea
		JOIN events AS e
			ON e.event_id = ea.event_id
		WHERE ea.event_id = $1
			AND e.band_id = $2;
	`

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, false, err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, query, eventID, userID, bandID, status)
	if err != nil {
		return false, false, fmt.Errorf("EventAttendanceUpdateStatus - update query: %w", err)
	}

	updated, err := result.RowsAffected()
	if err != nil {
		return false, false, fmt.Errorf("EventAttendanceUpdateStatus - rows affected: %w", err)
	}

	var confirmedCount, attendanceCount int

	err = tx.QueryRowContext(
		ctx, countQuery,
		eventID,
		bandID,
	).Scan(
		&confirmedCount,
		&attendanceCount,
	)

	if err != nil {
		return false, false, fmt.Errorf("EventAttendanceUpdateStatus - count query: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return false, false, fmt.Errorf("EventAttendanceUpdateStatus - commit: %w", err)
	}

	allConfirmed := attendanceCount > 0 && confirmedCount == attendanceCount

	return updated == 1, allConfirmed, nil
}
