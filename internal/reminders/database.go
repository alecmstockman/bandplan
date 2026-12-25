package reminders

import (
	"context"
	"fmt"
)

func (s *Service) RemindersTableCreateReminder(ctx context.Context, reminder Reminder) error {

	query := `
		INSERT INTO reminders (
			reminder_id,
			band_id,
			user_id,
			resource_type,
			resource_id,
			body,
			remind_at,
			created_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8
		)
	`

	_, err := s.store.db.ExecContext(
		ctx, query,
		reminder.ReminderID,
		reminder.BandID,
		reminder.UserID,
		reminder.ResourceType,
		reminder.ResourceID,
		reminder.Body,
		reminder.RemindAt,
		reminder.CreatedBy,
	)
	if err != nil {
		return fmt.Errorf("RemindersTableCreateReminder - query: %w", err)
	}

	return nil
}

func (s *Service) RemindersTablePullCurrent(ctx context.Context, batchSize int, workerID string) ([]Reminder, error) {

	query := `
		WITH due AS (
			SELECT id
			FROM reminders
			WHERE remind_at <= NOW()
				AND sent_at IS NULL
				AND failed_at is NULL
				AND cancelled_at is NULL
				AND (
					claimed_at is NULL
					OR claimed_at <= NOW() - INTERVAL '2 minutes'
				)
			ORDER BY remind_at, id
			LIMIT $1
			FOR UPDATE SKIP LOCKED
		)
		UPDATE reminders AS r
		SET claimed_at = NOW(),
			claimed_by = $2,
			updated_at = NOW()
		FROM due
		WHERE r.id = due.id
		RETURNING
			r.id,
			r.reminder_id,
			r.band_id,
			r.user_id,
			r.resource_type,
			r.resource_id,
			r.body,
			r.remind_at,
			r.notification_id,
			r.push_sent_at,
			r.attempt_count,
			r.last_attempt_at,
			last_error,
			r.claimed_at,
			r.claimed_by,
			r.sent_at,
			r.failed_at,
			r.cancelled_at,
			r.created_at,
			r.created_by,
			r.updated_at,
			r.updated_by
	`

	rows, err := s.store.db.QueryContext(ctx, query, batchSize, workerID)

	if err != nil {
		return []Reminder{}, fmt.Errorf("RemindersTablePullCurrent - query: %w", err)
	}

	defer rows.Close()

	var reminders []Reminder

	for rows.Next() {
		var reminder Reminder

		err := rows.Scan(
			&reminder.ID,
			&reminder.ReminderID,
			&reminder.BandID,
			&reminder.UserID,
			&reminder.ResourceType,
			&reminder.ResourceID,
			&reminder.Body,
			&reminder.RemindAt,
			&reminder.NotificationID,
			&reminder.PushSentAt,
			&reminder.AttemptCount,
			&reminder.LastAttemptAt,
			&reminder.LastError,
			&reminder.ClaimedAt,
			&reminder.ClaimedBy,
			&reminder.SentAt,
			&reminder.FailedAt,
			&reminder.CancelledAt,
			&reminder.CreatedAt,
			&reminder.CreatedBy,
			&reminder.UpdatedAt,
			&reminder.UpdatedBy,
		)

		if err != nil {
			return []Reminder{}, fmt.Errorf("RemindersTablePullCurrent - scan: %w", err)
		}

		reminders = append(reminders, reminder)
	}

	if err := rows.Err(); err != nil {
		return []Reminder{}, fmt.Errorf("RemindersTablePullCurrent - rows: %w", err)
	}

	return reminders, nil
}

func (s *Service) RemindersTableClearClaim(ctx context.Context, reminder Reminder) error {

	query := `
		UPDATE reminders
		SET claimed_at = NULL,
			claimed_by = NULL,
			updated_at = NOW(),
			attempt_count = attempt_count + 1,
			failed_at = CASE
				WHEN attempt_count + 1 >= 6 THEN NOW()
				ELSE NULL
			END
		WHERE reminder_id = $1
			AND claimed_at = $2
			AND claimed_by = $3
			AND sent_at IS NULL
			AND failed_at IS NULL
			AND cancelled_at IS NULL
	`

	result, err := s.store.db.ExecContext(ctx, query, reminder.ReminderID, reminder.ClaimedAt, reminder.ClaimedBy)
	if err != nil {
		return fmt.Errorf("RemindersTableClearClaim - query: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("RemindersTableClearClaim - rows affected: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("RemindersTableClearClaim: no active claim matched reminder %q", reminder.ReminderID)
	}

	return nil
}

func (s *Service) RemindersTableUpdateReminder(ctx context.Context, reminder Reminder) error {
	query := `
		UPDATE reminders
		SET notification_id = $1,
			push_sent_at = $2,
			attempt_count = $3,
			last_attempt_at = $4,
			last_error = $5,
			sent_at = $6,
			failed_at = $7,
			cancelled_at = $8,
			claimed_at = NULL,
			claimed_by = NULL,
			updated_at = NOW(),
			updated_by = $9
		WHERE reminder_id = $10
			AND claimed_at = $11
			AND claimed_by = $12
			AND sent_at IS NULL
			AND failed_at IS NULL
			AND cancelled_at IS NULL
	`

	result, err := s.store.db.ExecContext(ctx, query,
		reminder.NotificationID,
		reminder.PushSentAt,
		reminder.AttemptCount,
		reminder.LastAttemptAt,
		reminder.LastError,
		reminder.SentAt,
		reminder.FailedAt,
		reminder.CancelledAt,
		reminder.UpdatedBy,
		reminder.ReminderID,
		reminder.ClaimedAt,
		reminder.ClaimedBy,
	)
	if err != nil {
		return fmt.Errorf("RemindersTableUpdateReminder - query: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("RemindersTableUpdateReminder - rows affected: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("RemindersTableUpdateReminder: no active claim matched reminder %q", reminder.ReminderID)
	}

	return nil
}
