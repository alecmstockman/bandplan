package database

import (
	"bandplan/internal/models"
	"context"
	"database/sql"
	"fmt"

	"github.com/lib/pq"
)

func RemindersTableCancelReminders(ctx context.Context, tx *sql.Tx, resourceType, bandID, userID string, resourceIDs []string) error {
	if _, err := tx.ExecContext(ctx, `
		UPDATE reminders
		SET cancelled_at = NOW(), updated_at = NOW(), updated_by = $2
		WHERE band_id = $1
			AND resource_type = $4
			AND resource_id = ANY($3::text[])
			AND sent_at IS NULL AND failed_at IS NULL AND cancelled_at IS NULL
	`, bandID, userID, pq.Array(resourceIDs), resourceType); err != nil {
		return fmt.Errorf("cancel pending reminders: %w", err)
	}
	return nil
}

func syncEventReminders(ctx context.Context, tx *sql.Tx, bandID, userID string, eventIDs []string) error {
	if err := RemindersTableCancelReminders(ctx, tx, "event", bandID, userID, eventIDs); err != nil {
		return err
	}
	ids := pq.Array(eventIDs)

	if _, err := tx.ExecContext(ctx, `
		WITH desired AS (
			SELECT e.event_id, ea.user_id,
				COALESCE(e.start_time, (e.event_date + TIME '09:00') AT TIME ZONE e.time_zone) - timing.lead AS remind_at,
				format(timing.message, e.name) AS body
			FROM events e
			JOIN event_attendance ea ON ea.event_id = e.event_id
			JOIN band_members bm ON bm.band_id = e.band_id AND bm.user_id = ea.user_id
			CROSS JOIN LATERAL (VALUES
				(e.reminder_time_of, INTERVAL '0 minutes', '%s is starting now!'),
				(e.reminder_five_min_before, INTERVAL '5 minutes', '%s is starting in 5 min!'),
				(e.reminder_thirty_min_before, INTERVAL '30 minutes', '%s is starting in 30 min!'),
				(e.reminder_hour_before, INTERVAL '1 hour', '%s is starting in one hour!'),
				(e.reminder_day_before, INTERVAL '24 hours', 'Reminder %s is tomorrow!')
			) AS timing(enabled, lead, message)
			WHERE e.band_id = $1
				AND e.event_id = ANY($3::text[])
				AND e.event_status <> $4
				AND timing.enabled
		)
		INSERT INTO reminders (
			reminder_id,
			band_id,
			user_id,
			resource_type,
			resource_id,
			body,
			remind_at,
			created_by
		)
		SELECT
			gen_random_uuid()::text,
			$1,
			d.user_id,
			'event',
			d.event_id,
			d.body,
			d.remind_at,
			$2
		FROM desired d
		WHERE d.remind_at > statement_timestamp()
			AND NOT EXISTS (
				SELECT 1 FROM reminders r
				WHERE r.band_id = $1 AND r.resource_type = 'event'
					AND r.resource_id = d.event_id AND r.user_id = d.user_id
					AND r.remind_at = d.remind_at AND r.sent_at IS NOT NULL
			)
	`, bandID, userID, ids, models.EventStatusCancelled); err != nil {
		return fmt.Errorf("schedule event reminders: %w", err)
	}
	return nil
}
