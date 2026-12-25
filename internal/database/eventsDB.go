package database

import (
	"bandplan/internal/models"
	"context"
	"database/sql"
	"fmt"
	"time"
)

type eventQueryRower interface {
	QueryRow(query string, args ...any) *sql.Row
	Exec(query string, args ...any) (sql.Result, error)
}

type eventQueryer interface {
	eventQueryRower
	Query(query string, args ...any) (*sql.Rows, error)
}

func eventsTableCreateEvent(db eventQueryRower, event models.Event) (models.Event, error) {
	query := `
		INSERT INTO events (
			event_id,
			band_id,
			name,
			slug,
			image_id,
			image_path,
			event_date,
			end_date,
			event_type,
			event_ages,
			recurrence,
			location,
			address,
			start_time,
			end_time,
			time_zone,
			set_location,
			load_in_time,
			load_in_instructions,
			sound_check_time,
			set_time,
			set_length_seconds,
			venue_name,
			address_one,
			address_two,
			city,
			state,
			zip_code,
			presale_ticket_price,
			ticket_price,
			ticket_link,
			setlist_id,
			todo_list_id,
			notes,
			link_one_name,
			link_one,
			link_two_name,
			link_two,
			event_status,
			created_by,
			updated_by,
			load_up_time,
			door_time,
			load_out_time,
			call_time,
			reminder_time_of,
			reminder_five_min_before,
			reminder_thirty_min_before,
			reminder_hour_before,
			reminder_day_before
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
			$11, $12, $13, $14, $15, $16, $17, $18, $19, $20,
			$21, $22, $23, $24, $25, $26, $27, $28, NULLIF($29, '')::NUMERIC,
			NULLIF($30, '')::NUMERIC, $31, NULLIF($32, ''), NULLIF($33, ''),
			$34, $35, $36, $37, $38, $39, $40, $41,
			$42, $43, $44, $45, $46, $47, $48, $49, $50
		)
		RETURNING id, created_at, updated_at, reminder_time_of, reminder_five_min_before,
			reminder_thirty_min_before, reminder_hour_before, reminder_day_before
	`

	nullableTime := func(value *time.Time) any {
		if value == nil || value.IsZero() {
			return nil
		}
		return value
	}

	err := db.QueryRow(
		query,
		event.EventID,
		event.BandID,
		event.Name,
		event.Slug,
		event.ImageID,
		event.ImagePath,
		event.EventDate,
		nullableTime(event.EndDate),
		event.EventType,
		event.Ages,
		event.Recurrence,
		event.Location,
		event.Address,
		nullableTime(event.StartTime),
		nullableTime(event.EndTime),
		event.Timezone,
		event.SetLocation,
		nullableTime(event.LoadInTime),
		event.LoadInInstructions,
		nullableTime(event.SoundCheckTime),
		nullableTime(event.SetTime),
		event.SetLengthSeconds,
		event.VenueName,
		event.AddressOne,
		event.AddressTwo,
		event.City,
		event.State,
		event.ZipCode,
		event.PresaleTicketPrice,
		event.TicketPrice,
		event.TicketLink,
		event.SetlistID,
		event.TodoListID,
		event.Notes,
		event.LinkOneName,
		event.LinkOne,
		event.LinkTwoName,
		event.LinkTwo,
		event.EventStatus,
		event.CreatedBy,
		event.UpdatedBy,
		nullableTime(event.LoadUpTime),
		nullableTime(event.DoorTime),
		nullableTime(event.LoadOutTime),
		nullableTime(event.CallTime),
		event.ReminderTimeOf,
		event.ReminderFiveMinBefore,
		event.ReminderThirtyMinBefore,
		event.ReminderHourBefore,
		event.ReminderDayBefore,
	).Scan(
		&event.ID,
		&event.CreatedAt,
		&event.UpdatedAt,
		&event.ReminderTimeOf,
		&event.ReminderFiveMinBefore,
		&event.ReminderThirtyMinBefore,
		&event.ReminderHourBefore,
		&event.ReminderDayBefore,
	)
	if err != nil {
		return models.Event{}, fmt.Errorf("EventsTableCreateEvent - create:  %w", err)
	}

	if err := syncEventRecurrence(db, event); err != nil {
		return models.Event{}, err
	}

	return event, nil
}

func eventsTableCreateRecurringEvent(db eventQueryer, event models.Event) ([]models.Event, error) {

	if event.Recurrence == models.EventRecurrenceNone {
		return nil, fmt.Errorf("eventsTableCreateRecurringEvent - recurrence is required")
	}
	if event.RecurrenceCount <= 0 {
		return nil, fmt.Errorf("eventsTableCreateRecurringEvent - recurrence count must be positive")
	}
	if event.RecurrenceID == "" || event.SeriesID == "" {
		return nil, fmt.Errorf("eventsTableCreateRecurringEvent - recurrence and series IDs are required")
	}

	query := `
		WITH generated AS (
			SELECT
				n,
				CASE WHEN n = 0 THEN $1 ELSE gen_random_uuid()::text END AS event_id,
				CASE WHEN n = 0 THEN $43 ELSE gen_random_uuid()::text END AS recurrence_id,
				CASE $11::text
					WHEN 'daily' THEN n * INTERVAL '1 day'
					WHEN 'weekly' THEN n * INTERVAL '1 week'
					WHEN 'biweekly' THEN n * INTERVAL '2 weeks'
					WHEN 'monthly' THEN n * INTERVAL '1 month'
					WHEN 'yearly' THEN n * INTERVAL '1 year'
					ELSE INTERVAL '0'
				END AS recurrence_offset
			FROM generate_series(0, $42::integer - 1) AS occurrence(n)
		),
		occurrences AS (
			SELECT
				n,
				event_id,
				recurrence_id,
				recurrence_offset,
				CASE
					WHEN n = 0 THEN $4
					ELSE $4 || '-' || n::text || '-' || left(event_id, 8)
				END AS slug
			FROM generated
		),
		inserted_events AS (
			INSERT INTO events (
				event_id,
				band_id,
				name,
				slug,
				image_id,
				image_path,
				event_date,
				end_date,
				event_type,
				event_ages,
				recurrence,
				location,
				address,
				start_time,
				end_time,
				time_zone,
				set_location,
				load_in_time,
				load_in_instructions,
				sound_check_time,
				set_time,
				set_length_seconds,
				venue_name,
				address_one,
				address_two,
				city,
				state,
				zip_code,
				presale_ticket_price,
				ticket_price,
				ticket_link,
				setlist_id,
				todo_list_id,
				notes,
				link_one_name,
				link_one,
				link_two_name,
				link_two,
				event_status,
				created_by,
				updated_by,
				load_up_time,
				door_time,
				load_out_time,
				call_time,
				reminder_time_of,
				reminder_five_min_before,
				reminder_thirty_min_before,
				reminder_hour_before,
				reminder_day_before
			)
			SELECT
				o.event_id,
				$2,
				$3,
				o.slug,
				$5,
				$6,
				($7::date + o.recurrence_offset)::date,
				CASE
					WHEN $8::date IS NULL THEN NULL
					ELSE ($8::date + o.recurrence_offset)::date
				END,
				$9,
				$10,
				$11,
				$12,
				$13,
				CASE
					WHEN $14::timestamptz IS NULL THEN NULL
					ELSE (($14::timestamptz AT TIME ZONE $16) + o.recurrence_offset) AT TIME ZONE $16
				END,
				CASE
					WHEN $15::timestamptz IS NULL THEN NULL
					ELSE (($15::timestamptz AT TIME ZONE $16) + o.recurrence_offset) AT TIME ZONE $16
				END,
				$16,
				$17,
				CASE
					WHEN $18::timestamptz IS NULL THEN NULL
					ELSE (($18::timestamptz AT TIME ZONE $16) + o.recurrence_offset) AT TIME ZONE $16
				END,
				$19,
				CASE
					WHEN $20::timestamptz IS NULL THEN NULL
					ELSE (($20::timestamptz AT TIME ZONE $16) + o.recurrence_offset) AT TIME ZONE $16
				END,
				CASE
					WHEN $21::timestamptz IS NULL THEN NULL
					ELSE (($21::timestamptz AT TIME ZONE $16) + o.recurrence_offset) AT TIME ZONE $16
				END,
				$22,
				$23,
				$24,
				$25,
				$26,
				$27,
				$28,
				NULLIF($29, '')::numeric,
				NULLIF($30, '')::numeric,
				$31,
				NULLIF($32, ''),
				CASE WHEN o.n = 0 THEN NULLIF($33, '') ELSE NULL END,
				$34,
				$35,
				$36,
				$37,
				$38,
				$39,
				$40,
				$41,
				CASE
					WHEN $45::timestamptz IS NULL THEN NULL
					ELSE (($45::timestamptz AT TIME ZONE $16) + o.recurrence_offset) AT TIME ZONE $16
				END,
				CASE
					WHEN $46::timestamptz IS NULL THEN NULL
					ELSE (($46::timestamptz AT TIME ZONE $16) + o.recurrence_offset) AT TIME ZONE $16
				END,
				CASE
					WHEN $47::timestamptz IS NULL THEN NULL
					ELSE (($47::timestamptz AT TIME ZONE $16) + o.recurrence_offset) AT TIME ZONE $16
				END,
				CASE
					WHEN $48::timestamptz IS NULL THEN NULL
					ELSE (($48::timestamptz AT TIME ZONE $16) + o.recurrence_offset) AT TIME ZONE $16
				END,
				$49,
				$50,
				$51,
				$52,
				$53
			FROM occurrences o
			RETURNING
				id,
				event_id,
				slug,
				event_date,
				end_date,
				start_time,
				end_time,
				load_in_time,
				load_up_time,
				door_time,
				load_out_time,
				call_time,
				sound_check_time,
				set_time,
				created_at,
				updated_at,
				reminder_time_of,
				reminder_five_min_before,
				reminder_thirty_min_before,
				reminder_hour_before,
				reminder_day_before
		),
		inserted_recurrence AS (
			INSERT INTO event_recurrence (
				band_id,
				recurrence_id,
				series_id,
				event_id,
				recurrence,
				recurrence_count,
				created_by,
				updated_by
			)
			SELECT
				$2,
				o.recurrence_id,
				$44,
				o.event_id,
				$11,
				$42,
				$40,
				$41
			FROM occurrences o
			JOIN inserted_events ie ON ie.event_id = o.event_id
			RETURNING event_id
		)
		SELECT
			ie.id,
			ie.event_id,
			o.recurrence_id,
			ie.slug,
			ie.event_date,
			ie.end_date,
			ie.start_time,
			ie.end_time,
			ie.load_in_time,
			ie.load_up_time,
			ie.door_time,
			ie.load_out_time,
			ie.call_time,
			ie.sound_check_time,
			ie.set_time,
			ie.created_at,
			ie.updated_at,
			ie.reminder_time_of,
			ie.reminder_five_min_before,
			ie.reminder_thirty_min_before,
			ie.reminder_hour_before,
			ie.reminder_day_before
		FROM inserted_events ie
		JOIN inserted_recurrence ir ON ir.event_id = ie.event_id
		JOIN occurrences o ON o.event_id = ie.event_id
		ORDER BY o.n
	`

	nullableTime := func(value *time.Time) any {
		if value == nil || value.IsZero() {
			return nil
		}
		return value
	}

	rows, err := db.Query(
		query,
		event.EventID,
		event.BandID,
		event.Name,
		event.Slug,
		event.ImageID,
		event.ImagePath,
		event.EventDate,
		nullableTime(event.EndDate),
		event.EventType,
		event.Ages,
		event.Recurrence,
		event.Location,
		event.Address,
		nullableTime(event.StartTime),
		nullableTime(event.EndTime),
		event.Timezone,
		event.SetLocation,
		nullableTime(event.LoadInTime),
		event.LoadInInstructions,
		nullableTime(event.SoundCheckTime),
		nullableTime(event.SetTime),
		event.SetLengthSeconds,
		event.VenueName,
		event.AddressOne,
		event.AddressTwo,
		event.City,
		event.State,
		event.ZipCode,
		event.PresaleTicketPrice,
		event.TicketPrice,
		event.TicketLink,
		event.SetlistID,
		event.TodoListID,
		event.Notes,
		event.LinkOneName,
		event.LinkOne,
		event.LinkTwoName,
		event.LinkTwo,
		event.EventStatus,
		event.CreatedBy,
		event.UpdatedBy,
		event.RecurrenceCount,
		event.RecurrenceID,
		event.SeriesID,
		nullableTime(event.LoadUpTime),
		nullableTime(event.DoorTime),
		nullableTime(event.LoadOutTime),
		nullableTime(event.CallTime),
		event.ReminderTimeOf,
		event.ReminderFiveMinBefore,
		event.ReminderThirtyMinBefore,
		event.ReminderHourBefore,
		event.ReminderDayBefore,
	)
	if err != nil {
		return nil, fmt.Errorf("eventsTableCreateRecurringEvent - insert series: %w", err)
	}
	defer rows.Close()

	events := make([]models.Event, 0, event.RecurrenceCount)
	for rows.Next() {
		occurrence := event
		if err := rows.Scan(
			&occurrence.ID,
			&occurrence.EventID,
			&occurrence.RecurrenceID,
			&occurrence.Slug,
			&occurrence.EventDate,
			&occurrence.EndDate,
			&occurrence.StartTime,
			&occurrence.EndTime,
			&occurrence.LoadInTime,
			&occurrence.LoadUpTime,
			&occurrence.DoorTime,
			&occurrence.LoadOutTime,
			&occurrence.CallTime,
			&occurrence.SoundCheckTime,
			&occurrence.SetTime,
			&occurrence.CreatedAt,
			&occurrence.UpdatedAt,
			&occurrence.ReminderTimeOf,
			&occurrence.ReminderFiveMinBefore,
			&occurrence.ReminderThirtyMinBefore,
			&occurrence.ReminderHourBefore,
			&occurrence.ReminderDayBefore,
		); err != nil {
			return nil, fmt.Errorf("eventsTableCreateRecurringEvent - scan: %w", err)
		}
		events = append(events, occurrence)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("eventsTableCreateRecurringEvent - rows: %w", err)
	}
	if len(events) != event.RecurrenceCount {
		return nil, fmt.Errorf(
			"eventsTableCreateRecurringEvent - inserted %d events; expected %d",
			len(events),
			event.RecurrenceCount,
		)
	}

	return events, nil
}

func syncEventRecurrence(db eventQueryRower, event models.Event) error {

	if event.Recurrence == models.EventRecurrenceNone {
		_, err := db.Exec(`
			DELETE FROM event_recurrence
			WHERE event_id = $1
				AND band_id = $2
		`, event.EventID, event.BandID)
		if err != nil {
			return fmt.Errorf("syncEventRecurrence - delete: %w", err)
		}
		return nil
	}

	if event.RecurrenceID == "" || event.SeriesID == "" {
		return fmt.Errorf("syncEventRecurrence - recurrence and series IDs are required")
	}

	_, err := db.Exec(`
		INSERT INTO event_recurrence (
			band_id,
			recurrence_id,
			series_id,
			event_id,
			recurrence,
			recurrence_count,
			created_by,
			updated_by
		) VALUES (
			$1, $2, $3, $4, $5, NULLIF($6, 0), $7, $8
		)
		ON CONFLICT (event_id) DO UPDATE
		SET
			recurrence_id = EXCLUDED.recurrence_id,
			series_id = EXCLUDED.series_id,
			recurrence = EXCLUDED.recurrence,
			recurrence_count = EXCLUDED.recurrence_count,
			updated_at = CURRENT_TIMESTAMP,
			updated_by = EXCLUDED.updated_by
	`,
		event.BandID,
		event.RecurrenceID,
		event.SeriesID,
		event.EventID,
		event.Recurrence,
		event.RecurrenceCount,
		event.CreatedBy,
		event.UpdatedBy,
	)
	if err != nil {
		return fmt.Errorf("syncEventRecurrence - upsert: %w", err)
	}

	return nil
}

func EventsTableDeleteEvent(ctx context.Context, eventID, bandID, userID string) error {
	tx, err := DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("EventsTableDeleteEvent - begin: %w", err)
	}
	defer tx.Rollback()

	query := `
		DELETE
		FROM events e
		WHERE event_id = $1
			AND band_id = $2
			AND EXISTS (
				SELECT 1
				FROM band_members bm
				WHERE bm.band_id = e.band_id
					AND bm.user_id = $3
			)
		RETURNING e.event_id
	`
	var deletedEventID string
	err = tx.QueryRowContext(ctx, query, eventID, bandID, userID).Scan(&deletedEventID)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return fmt.Errorf("EventsTableDeleteEvent - delete:  %w", err)
	}

	if err := RemindersTableCancelReminders(ctx, tx, "event", bandID, userID, []string{deletedEventID}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("EventsTableDeleteEvent - commit: %w", err)
	}
	return nil
}

func EventsTableDeleteEventSeriesFuture(ctx context.Context, eventID, bandID, userID string) error {

	query := `
		WITH target_event AS (
			SELECT er.series_id, e.event_date
			FROM event_recurrence er
			JOIN events e
				ON e.event_id = er.event_id
			WHERE er.event_id = $1
				AND er.band_id = $2
				AND e.band_id = $2
				AND EXISTS (
					SELECT 1
					FROM band_members bm
					WHERE bm.band_id = e.band_id
						AND bm.user_id = $3
				)
		)
		DELETE FROM events e
		USING event_recurrence er, target_event target
		WHERE e.event_id = er.event_id
			AND e.band_id = $2
			AND er.band_id = $2
			AND er.series_id = target.series_id
			AND e.event_date >= target.event_date
		RETURNING e.event_id
	`
	if err := deleteEventSeriesOccurrences(ctx, query, eventID, bandID, userID); err != nil {
		return fmt.Errorf("EventsTableDeleteEventSeriesFuture - delete: %w", err)
	}

	return nil
}

func EventsTableDeleteEventSeriesAll(ctx context.Context, eventID, bandID, userID string) error {

	query := `
		WITH target_series AS (
			SELECT er.series_id
			FROM event_recurrence er
			JOIN events e
				ON e.event_id = er.event_id
			WHERE er.event_id = $1
				AND er.band_id = $2
				AND e.band_id = $2
				AND EXISTS (
					SELECT 1
					FROM band_members bm
					WHERE bm.band_id = e.band_id
						AND bm.user_id = $3
				)
		)
		DELETE FROM events e
		USING event_recurrence er, target_series target
		WHERE e.event_id = er.event_id
			AND e.band_id = $2
			AND er.band_id = $2
			AND er.series_id = target.series_id
		RETURNING e.event_id
	`
	if err := deleteEventSeriesOccurrences(ctx, query, eventID, bandID, userID); err != nil {
		return fmt.Errorf("EventsTableDeleteEventSeriesAll - delete: %w", err)
	}

	return nil
}

func deleteEventSeriesOccurrences(ctx context.Context, query, eventID, bandID, userID string) error {
	tx, err := DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, query, eventID, bandID, userID)
	if err != nil {
		return err
	}
	defer rows.Close()

	var deletedEventIDs []string
	for rows.Next() {
		var deletedEventID string
		if err := rows.Scan(&deletedEventID); err != nil {
			return fmt.Errorf("scan deleted event ID: %w", err)
		}
		deletedEventIDs = append(deletedEventIDs, deletedEventID)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read deleted event IDs: %w", err)
	}

	if len(deletedEventIDs) > 0 {
		if err := RemindersTableCancelReminders(ctx, tx, "event", bandID, userID, deletedEventIDs); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

func EventsTableGetAllEventsByBandIDAndUserID(bandID, userID string) ([]models.Event, error) {

	query := `
		SELECT
			e.id,
			e.event_id,
			e.band_id,
			e.name,
			e.slug,
			e.image_id,
			e.image_path,
			e.event_date,
			e.end_date,
			e.event_type,
			e.event_ages,
			e.recurrence,
			COALESCE(er.recurrence_id, ''),
			COALESCE(er.series_id, ''),
			COALESCE(er.recurrence_count, 0),
			e.event_status,
			attendance.confirmed_count,
			attendance.attendance_count,
			COALESCE(e.location, ''),
			COALESCE(e.address, ''),
			e.start_time,
			e.end_time,
			e.time_zone,
			e.set_location,
			e.load_in_time,
			e.load_up_time,
			e.door_time,
			e.load_out_time,
			e.call_time,
			COALESCE(e.load_in_instructions, ''),
			e.sound_check_time,
			e.set_time,
			COALESCE(e.set_length_seconds, 0),
			COALESCE(e.venue_name, ''),
			COALESCE(e.address_one, ''),
			COALESCE(e.address_two, ''),
			COALESCE(e.city, ''),
			COALESCE(e.state, ''),
			COALESCE(e.zip_code, ''),
			COALESCE(e.presale_ticket_price, 0),
			COALESCE(e.ticket_price, 0),
			COALESCE(e.ticket_link, ''),
			COALESCE(e.setlist_id, ''),
			COALESCE(s.name, ''),
			COALESCE(e.notes, ''),
			COALESCE(e.link_one_name, ''),
			COALESCE(e.link_one, ''),
			COALESCE(e.link_two_name, ''),
			COALESCE(e.link_two, ''),
			e.created_at,
			e.created_by,
			e.updated_at,
			COALESCE(e.updated_by, '')
		FROM events e
		LEFT JOIN event_recurrence er
			ON er.event_id = e.event_id
			AND er.band_id = e.band_id
		LEFT JOIN setlists s
			ON s.setlist_id = e.setlist_id
			AND s.band_id = e.band_id
		CROSS JOIN LATERAL (
			SELECT
				COUNT(*) FILTER (WHERE ea.status = 'confirmed') AS confirmed_count,
				COUNT(*) AS attendance_count
			FROM event_attendance ea
			WHERE ea.event_id = e.event_id
		) attendance
		WHERE e.band_id = $1
		AND EXISTS (
			SELECT 1
			FROM band_members bm
			WHERE bm.band_id = e.band_id
			AND bm.user_id = $2
		)
	`

	rows, err := DB.Query(query, bandID, userID)
	if err != nil {
		return []models.Event{}, fmt.Errorf("EventsTableGetAllEventsByBandIDAndUserID - query:  %w", err)
	}

	defer rows.Close()

	events := []models.Event{}

	for rows.Next() {

		var event models.Event

		err := rows.Scan(
			&event.ID,
			&event.EventID,
			&event.BandID,
			&event.Name,
			&event.Slug,
			&event.ImageID,
			&event.ImagePath,
			&event.EventDate,
			&event.EndDate,
			&event.EventType,
			&event.Ages,
			&event.Recurrence,
			&event.RecurrenceID,
			&event.SeriesID,
			&event.RecurrenceCount,
			&event.EventStatus,
			&event.ConfirmedCount,
			&event.AttendanceCount,
			&event.Location,
			&event.Address,
			&event.StartTime,
			&event.EndTime,
			&event.Timezone,
			&event.SetLocation,
			&event.LoadInTime,
			&event.LoadUpTime,
			&event.DoorTime,
			&event.LoadOutTime,
			&event.CallTime,
			&event.LoadInInstructions,
			&event.SoundCheckTime,
			&event.SetTime,
			&event.SetLengthSeconds,
			&event.VenueName,
			&event.AddressOne,
			&event.AddressTwo,
			&event.City,
			&event.State,
			&event.ZipCode,
			&event.PresaleTicketPrice,
			&event.TicketPrice,
			&event.TicketLink,
			&event.SetlistID,
			&event.SetlistName,
			&event.Notes,
			&event.LinkOneName,
			&event.LinkOne,
			&event.LinkTwoName,
			&event.LinkTwo,
			&event.CreatedAt,
			&event.CreatedBy,
			&event.UpdatedAt,
			&event.UpdatedBy,
		)
		if err != nil {
			return []models.Event{}, fmt.Errorf("EventsTableGetAllEventsByBandIDAndUserID - scan:  %w", err)
		}
		events = append(events, event)
	}

	return events, nil
}

func EventsTableGetEventNameAndID(bandID, userID string) ([]models.Event, error) {
	query := `
		SELECT
			event_id,
			name
		FROM events
		WHERE band_id = $1
			AND EXISTS (
				SELECT 1
				FROM band_members bm
				WHERE bm.band_id = events.band_id
					AND bm.user_id = $2
			)
		ORDER BY name
	`

	rows, err := DB.Query(query, bandID, userID)
	if err != nil {
		return nil, fmt.Errorf("EventsTableGetEventNameAndID - query:  %w", err)
	}
	defer rows.Close()

	var events []models.Event
	for rows.Next() {
		var event models.Event
		if err := rows.Scan(&event.EventID, &event.Name); err != nil {
			return nil, fmt.Errorf("EventsTableGetEventNameAndID - scan:  %w", err)
		}
		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("EventsTableGetEventNameAndID - rows:  %w", err)
	}

	return events, nil
}

func EventsTableGetEventByEventIDAndBandID(eventID, bandID string) (models.Event, error) {

	query := `
		SELECT
			e.id,
			e.event_id,
			e.band_id,
			e.name,
			e.slug,
			e.image_id,
			e.image_path,
			e.event_date,
			e.end_date,
			e.event_type,
			e.event_ages,
			e.recurrence,
			COALESCE(er.recurrence_id, ''),
			COALESCE(er.series_id, ''),
			COALESCE(er.recurrence_count, 0),
			e.event_status,
			COALESCE(e.location, ''),
			COALESCE(e.address, ''),
			e.start_time,
			e.end_time,
			e.time_zone,
			COALESCE(e.set_location, ''),
			e.load_in_time,
			e.load_up_time,
			e.door_time,
			e.load_out_time,
			e.call_time,
			COALESCE(e.load_in_instructions, ''),
			e.sound_check_time,
			e.set_time,
			COALESCE(e.set_length_seconds, 0),
			COALESCE(e.venue_name, ''),
			COALESCE(e.address_one, ''),
			COALESCE(e.address_two, ''),
			COALESCE(e.city, ''),
			COALESCE(e.state, ''),
			COALESCE(e.zip_code, ''),
			COALESCE(e.presale_ticket_price, 0),
			COALESCE(e.ticket_price, 0),
			COALESCE(e.ticket_link, ''),
			COALESCE(e.setlist_id, ''),
			COALESCE(e.todo_list_id, ''),
			COALESCE(tl.name, ''),
			COALESCE(e.notes, ''),
			COALESCE(e.link_one_name, ''),
			COALESCE(e.link_one, ''),
			COALESCE(e.link_two_name, ''),
			COALESCE(e.link_two, ''),
			e.created_at,
			e.created_by,
			e.updated_at,
			COALESCE(e.updated_by, ''),
			COALESCE(s.name, ''),
			e.reminder_time_of,
			e.reminder_five_min_before,
			e.reminder_thirty_min_before,
			e.reminder_hour_before,
			e.reminder_day_before
		FROM events e
		LEFT JOIN event_recurrence er
			ON er.event_id = e.event_id
			AND er.band_id = e.band_id
		LEFT JOIN setlists s
			ON s.setlist_id = e.setlist_id
			AND s.band_id = e.band_id
		LEFT JOIN todo_lists tl
			ON tl.todo_list_id = e.todo_list_id
		WHERE e.event_id = $1
			AND e.band_id = $2
	`
	var event models.Event

	err := DB.QueryRow(
		query,
		eventID,
		bandID,
	).Scan(
		&event.ID,
		&event.EventID,
		&event.BandID,
		&event.Name,
		&event.Slug,
		&event.ImageID,
		&event.ImagePath,
		&event.EventDate,
		&event.EndDate,
		&event.EventType,
		&event.Ages,
		&event.Recurrence,
		&event.RecurrenceID,
		&event.SeriesID,
		&event.RecurrenceCount,
		&event.EventStatus,
		&event.Location,
		&event.Address,
		&event.StartTime,
		&event.EndTime,
		&event.Timezone,
		&event.SetLocation,
		&event.LoadInTime,
		&event.LoadUpTime,
		&event.DoorTime,
		&event.LoadOutTime,
		&event.CallTime,
		&event.LoadInInstructions,
		&event.SoundCheckTime,
		&event.SetTime,
		&event.SetLengthSeconds,
		&event.VenueName,
		&event.AddressOne,
		&event.AddressTwo,
		&event.City,
		&event.State,
		&event.ZipCode,
		&event.PresaleTicketPrice,
		&event.TicketPrice,
		&event.TicketLink,
		&event.SetlistID,
		&event.TodoListID,
		&event.TodoListName,
		&event.Notes,
		&event.LinkOneName,
		&event.LinkOne,
		&event.LinkTwoName,
		&event.LinkTwo,
		&event.CreatedAt,
		&event.CreatedBy,
		&event.UpdatedAt,
		&event.UpdatedBy,
		&event.SetlistName,
		&event.ReminderTimeOf,
		&event.ReminderFiveMinBefore,
		&event.ReminderThirtyMinBefore,
		&event.ReminderHourBefore,
		&event.ReminderDayBefore,
	)

	if err != nil {
		return models.Event{}, fmt.Errorf("EventsTableGetEventByEventIDAndBandID - scan:  %w", err)
	}

	return event, nil
}

func EventsTableUpdateEventNotes(ctx context.Context, eventID, bandID, userID, notes string) error {
	result, err := DB.ExecContext(ctx, `
		UPDATE events
		SET notes = $1, updated_by = $2, updated_at = CURRENT_TIMESTAMP
		WHERE event_id = $3 AND band_id = $4
	`, notes, userID, eventID, bandID)
	if err != nil {
		return fmt.Errorf("EventsTableUpdateEventNotes - update: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("EventsTableUpdateEventNotes - rows affected: %w", err)
	}
	if rows != 1 {
		return sql.ErrNoRows
	}
	return nil
}

func EventsTableUpdateEvent(ctx context.Context, event models.Event) (models.Event, error) {
	tx, err := DB.BeginTx(ctx, nil)
	if err != nil {
		return models.Event{}, fmt.Errorf("EventsTableUpdateEvent - begin: %w", err)
	}
	defer tx.Rollback()

	event, err = eventsTableUpdateEvent(tx, event)
	if err != nil {
		return models.Event{}, err
	}

	if err := syncEventReminders(ctx, tx, event.BandID, event.UpdatedBy, []string{event.EventID}); err != nil {
		return models.Event{}, err
	}

	if err := tx.Commit(); err != nil {
		return models.Event{}, fmt.Errorf("EventsTableUpdateEvent - commit: %w", err)
	}

	return event, nil
}

func eventsTableUpdateEvent(db eventQueryRower, event models.Event) (models.Event, error) {

	query := `
		UPDATE events
		SET
			name = $1,
			slug = $2,
			image_id = $3,
			image_path = $4,
			event_date = $5,
			end_date = $6,
			event_type = $7,
			event_ages = $8,
			recurrence = $9,
			location = $10,
			address = $11,
			start_time = $12,
			end_time = $13,
			time_zone = $14,
			set_location = $15,
			load_in_time = $16,
			load_in_instructions = $17,
			sound_check_time = $18,
			set_time = $19,
			set_length_seconds = $20,
			venue_name = $21,
			address_one = $22,
			address_two = $23,
			city = $24,
			state = $25,
			zip_code = $26,
			presale_ticket_price = NULLIF($27, '')::NUMERIC,
			ticket_price = NULLIF($28, '')::NUMERIC,
			ticket_link = $29,
			setlist_id = NULLIF($30, ''),
			todo_list_id = NULLIF($31, ''),
			notes = $32,
			link_one_name = $33,
			link_one = $34,
			link_two_name = $35,
			link_two = $36,
			event_status = $37,
			updated_at = CURRENT_TIMESTAMP,
			updated_by = $38,
			load_up_time = $41,
			door_time = $42,
			load_out_time = $43,
			call_time = $44,
			reminder_time_of = $45,
			reminder_five_min_before = $46,
			reminder_thirty_min_before = $47,
			reminder_hour_before = $48,
			reminder_day_before = $49
		WHERE event_id = $39
			AND band_id = $40
		RETURNING id, created_at, updated_at
	`

	nullableTime := func(value *time.Time) any {
		if value == nil || value.IsZero() {
			return nil
		}
		return value
	}

	err := db.QueryRow(
		query,
		event.Name,
		event.Slug,
		event.ImageID,
		event.ImagePath,
		event.EventDate,
		nullableTime(event.EndDate),
		event.EventType,
		event.Ages,
		event.Recurrence,
		event.Location,
		event.Address,
		nullableTime(event.StartTime),
		nullableTime(event.EndTime),
		event.Timezone,
		event.SetLocation,
		nullableTime(event.LoadInTime),
		event.LoadInInstructions,
		nullableTime(event.SoundCheckTime),
		nullableTime(event.SetTime),
		event.SetLengthSeconds,
		event.VenueName,
		event.AddressOne,
		event.AddressTwo,
		event.City,
		event.State,
		event.ZipCode,
		event.PresaleTicketPrice,
		event.TicketPrice,
		event.TicketLink,
		event.SetlistID,
		event.TodoListID,
		event.Notes,
		event.LinkOneName,
		event.LinkOne,
		event.LinkTwoName,
		event.LinkTwo,
		event.EventStatus,
		event.UpdatedBy,
		event.EventID,
		event.BandID,
		nullableTime(event.LoadUpTime),
		nullableTime(event.DoorTime),
		nullableTime(event.LoadOutTime),
		nullableTime(event.CallTime),
		event.ReminderTimeOf,
		event.ReminderFiveMinBefore,
		event.ReminderThirtyMinBefore,
		event.ReminderHourBefore,
		event.ReminderDayBefore,
	).Scan(
		&event.ID,
		&event.CreatedAt,
		&event.UpdatedAt,
	)
	if err != nil {
		return models.Event{}, fmt.Errorf("EventsTableUpdateEvent - update:  %w", err)
	}

	if err := syncEventRecurrence(db, event); err != nil {
		return models.Event{}, err
	}

	return event, nil
}

func EventsTableGetNextEvent(ctx context.Context, bandID, userID string) (models.Event, error) {

	query := `
		SELECT
			e.id,
			e.event_id,
			e.band_id,
			e.name,
			e.slug,
			e.image_id,
			e.image_path,
			e.event_date,
			e.end_date,
			e.event_type,
			e.event_ages,
			e.recurrence,
			COALESCE(er.recurrence_id, ''),
			COALESCE(er.series_id, ''),
			COALESCE(er.recurrence_count, 0),
			e.event_status,
			COALESCE(e.location, ''),
			COALESCE(e.address, ''),
			e.start_time,
			e.end_time,
			e.time_zone,
			COALESCE(e.set_location, ''),
			e.load_in_time,
			e.load_up_time,
			e.door_time,
			e.load_out_time,
			e.call_time,
			COALESCE(e.load_in_instructions, ''),
			e.sound_check_time,
			e.set_time,
			COALESCE(e.set_length_seconds, 0),
			COALESCE(e.venue_name, ''),
			COALESCE(e.address_one, ''),
			COALESCE(e.address_two, ''),
			COALESCE(e.city, ''),
			COALESCE(e.state, ''),
			COALESCE(e.zip_code, ''),
			COALESCE(e.presale_ticket_price, 0),
			COALESCE(e.ticket_price, 0),
			COALESCE(e.ticket_link, ''),
			COALESCE(e.setlist_id, ''),
			COALESCE(s.name, ''),
			COALESCE(e.notes, ''),
			COALESCE(e.link_one_name, ''),
			COALESCE(e.link_one, ''),
			COALESCE(e.link_two_name, ''),
			COALESCE(e.link_two, ''),
			e.created_at,
			e.created_by,
			e.updated_at,
			COALESCE(e.updated_by, '')
		FROM events e
		LEFT JOIN event_recurrence er
			ON er.event_id = e.event_id
			AND er.band_id = e.band_id
		LEFT JOIN setlists s
			ON s.setlist_id = e.setlist_id
			AND s.band_id = e.band_id
		WHERE e.band_id = $1
			AND (e.event_date >= CURRENT_DATE OR e.end_date >= CURRENT_DATE)
			AND EXISTS (
				SELECT 1
				FROM band_members bm
				WHERE bm.band_id = e.band_id
				AND bm.user_id = $2
		)
		ORDER BY e.event_date ASC, e.start_time ASC NULLS LAST
		LIMIT 1
	`

	var event models.Event

	err := DB.QueryRowContext(ctx, query, bandID, userID).Scan(
		&event.ID,
		&event.EventID,
		&event.BandID,
		&event.Name,
		&event.Slug,
		&event.ImageID,
		&event.ImagePath,
		&event.EventDate,
		&event.EndDate,
		&event.EventType,
		&event.Ages,
		&event.Recurrence,
		&event.RecurrenceID,
		&event.SeriesID,
		&event.RecurrenceCount,
		&event.EventStatus,
		&event.Location,
		&event.Address,
		&event.StartTime,
		&event.EndTime,
		&event.Timezone,
		&event.SetLocation,
		&event.LoadInTime,
		&event.LoadUpTime,
		&event.DoorTime,
		&event.LoadOutTime,
		&event.CallTime,
		&event.LoadInInstructions,
		&event.SoundCheckTime,
		&event.SetTime,
		&event.SetLengthSeconds,
		&event.VenueName,
		&event.AddressOne,
		&event.AddressTwo,
		&event.City,
		&event.State,
		&event.ZipCode,
		&event.PresaleTicketPrice,
		&event.TicketPrice,
		&event.TicketLink,
		&event.SetlistID,
		&event.SetlistName,
		&event.Notes,
		&event.LinkOneName,
		&event.LinkOne,
		&event.LinkTwoName,
		&event.LinkTwo,
		&event.CreatedAt,
		&event.CreatedBy,
		&event.UpdatedAt,
		&event.UpdatedBy,
	)
	if err != nil {
		return models.Event{}, fmt.Errorf("EventsTableGetNextEvent - scan:  %w", err)
	}
	return event, nil
}
