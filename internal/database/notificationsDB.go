package database

import (
	"bandplan/internal/models"
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// Creation helpers return eligible recipients, including those who opted out of
// in-app notifications. Push delivery must remain independent of in-app inserts.
func NotifTableCreateUserNotification(ctx context.Context, notif models.Notification) (string, error) {
	if notif.BandID == nil || *notif.BandID == "" {
		return "", fmt.Errorf("band ID is required")
	}
	if notif.UserID == "" {
		return "", fmt.Errorf("user ID is required")
	}
	if notif.CreatedBy == "" {
		return "", fmt.Errorf("created by ID is required")
	}

	notifID := uuid.New().String()

	query := `
        INSERT INTO notifications (
            notification_id,
            band_id,
            user_id,
            type,
            item_id,
            body,
            created_by,
            message,
            parent_id,
            parent_type,
            parent_name,
            due_date
		) SELECT
			$1, $2, $3, $4,
			$5, $6, $7, $8, $9, $10, $11, $12
		WHERE COALESCE((SELECT enabled FROM user_app_notifications WHERE user_id = $3), TRUE)
    `

	_, err := DB.ExecContext(
		ctx,
		query,
		notifID,
		*notif.BandID,
		notif.UserID,
		notif.Type,
		notif.ItemID,
		notif.Body,
		notif.CreatedBy,
		notif.Message,
		notif.ParentID,
		notif.ParentType,
		notif.ParentName,
		notif.DueDate,
	)
	if err != nil {
		return "", fmt.Errorf("NotifTableCreateUserNotification - create:  %w", err)
	}

	return notif.UserID, nil
}

// NotifTableCreateBandNotification returns all eligible recipients for independent
// push delivery; the data-modifying CTE inserts only for in-app-enabled users.
func NotifTableCreateBandNotification(ctx context.Context, notif models.Notification) ([]string, error) {
	if notif.BandID == nil || *notif.BandID == "" {
		return nil, fmt.Errorf("band ID is required")
	}
	if notif.CreatedBy == "" {
		return nil, fmt.Errorf("created by ID is required")
	}

	query := `
		WITH recipients AS (
			SELECT band_id, user_id FROM band_members
			WHERE band_id = $1 AND user_id <> $5
		), inserted AS (
        INSERT INTO notifications (
            notification_id,
            band_id,
            user_id,
            type,
            item_id,
            body,
            created_by,
            message,
            parent_id,
            parent_type,
            parent_name,
            due_date
        )
        SELECT
            gen_random_uuid()::text,
            bm.band_id,
            bm.user_id,
            $2,
            $3,
            $4,
            $5,
            $6,
            $7,
            $8,
            $9,
            $10
        FROM recipients bm
		LEFT JOIN user_app_notifications prefs ON prefs.user_id = bm.user_id
        WHERE COALESCE(prefs.enabled, TRUE)
		RETURNING user_id
		)
		SELECT user_id FROM recipients
    `

	rows, err := DB.QueryContext(
		ctx,
		query,
		*notif.BandID,
		notif.Type,
		notif.ItemID,
		notif.Body,
		notif.CreatedBy,
		notif.Message,
		notif.ParentID,
		notif.ParentType,
		notif.ParentName,
		notif.DueDate,
	)
	if err != nil {
		return nil, fmt.Errorf("NotifTableCreateBandNotification - create:  %w", err)
	}
	defer rows.Close()

	var userIDs []string
	for rows.Next() {
		var userID string
		if err := rows.Scan(&userID); err != nil {
			return nil, fmt.Errorf("NotifTableCreateBandNotification - scan:  %w", err)
		}

		userIDs = append(userIDs, userID)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("NotifTableCreateBandNotification - rows:  %w", err)
	}

	return userIDs, nil
}

func NotifTableCreateMemberNotifications(ctx context.Context, notif models.Notification, recipientIDs []string) ([]string, error) {
	if notif.BandID == nil || *notif.BandID == "" {
		return nil, fmt.Errorf("band ID is required")
	}
	if notif.CreatedBy == "" {
		return nil, fmt.Errorf("created by ID is required")
	}
	if len(recipientIDs) == 0 {
		return []string{}, nil
	}

	query := `
		WITH recipients AS (
			SELECT band_id, user_id FROM band_members
			WHERE band_id = $1 AND user_id = ANY($6::text[]) AND user_id <> $5
		), inserted AS (
		INSERT INTO notifications (
			notification_id,
			band_id,
			user_id,
			type,
			item_id,
			body,
			created_by,
			message,
			parent_id,
			parent_type,
			parent_name,
			due_date
		)
		SELECT
			gen_random_uuid()::text,
			bm.band_id,
			bm.user_id,
			$2,
			$3,
			$4,
			$5,
			$7,
			$8,
			$9,
			$10,
			$11
		FROM recipients bm
		LEFT JOIN user_app_notifications prefs ON prefs.user_id = bm.user_id
		WHERE COALESCE(prefs.enabled, TRUE)
		RETURNING user_id
		)
		SELECT user_id FROM recipients
	`

	rows, err := DB.QueryContext(
		ctx,
		query,
		*notif.BandID,
		notif.Type,
		notif.ItemID,
		notif.Body,
		notif.CreatedBy,
		pq.Array(recipientIDs),
		notif.Message,
		notif.ParentID,
		notif.ParentType,
		notif.ParentName,
		notif.DueDate,
	)
	if err != nil {
		return nil, fmt.Errorf("NotifTableCreateMemberNotifications - create: %w", err)
	}
	defer rows.Close()

	userIDs := []string{}
	for rows.Next() {
		var userID string
		if err := rows.Scan(&userID); err != nil {
			return nil, fmt.Errorf("NotifTableCreateMemberNotifications - scan: %w", err)
		}
		userIDs = append(userIDs, userID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("NotifTableCreateMemberNotifications - rows: %w", err)
	}

	return userIDs, nil
}

func NotifTableCreateReminderNotifications(ctx context.Context, notif models.Notification, recipientIDs []string) ([]models.ReminderNotificationResult, error) {
	if notif.BandID == nil || *notif.BandID == "" {
		return nil, fmt.Errorf("band ID is required")
	}
	if notif.CreatedBy == "" {
		return nil, fmt.Errorf("created by ID is required")
	}
	if len(recipientIDs) == 0 {
		return []models.ReminderNotificationResult{}, nil
	}

	query := `
		WITH recipients AS (
			SELECT band_id, user_id FROM band_members
			WHERE band_id = $1 AND user_id = ANY($6::text[])
		), inserted AS (
		INSERT INTO notifications (
			notification_id,
			band_id,
			user_id,
			type,
			item_id,
			body,
			created_by,
			message,
			parent_id,
			parent_type,
			parent_name,
			due_date,
			reminder_id
		)
		SELECT
			gen_random_uuid()::text,
			bm.band_id,
			bm.user_id,
			$2,
			$3,
			$4,
			$5,
			$7,
			$8,
			$9,
			$10,
			$11,
			$12
		FROM recipients bm
		LEFT JOIN user_app_notifications prefs ON prefs.user_id = bm.user_id
		WHERE COALESCE(prefs.enabled, TRUE)
		ON CONFLICT (reminder_id) DO NOTHING
		RETURNING user_id, notification_id, created_at
		)
		SELECT r.user_id, i.notification_id, i.created_at
		FROM recipients r
		LEFT JOIN inserted i ON i.user_id = r.user_id
	`

	rows, err := DB.QueryContext(
		ctx,
		query,
		*notif.BandID,
		notif.Type,
		notif.ItemID,
		notif.Body,
		notif.CreatedBy,
		pq.Array(recipientIDs),
		notif.Message,
		notif.ParentID,
		notif.ParentType,
		notif.ParentName,
		notif.DueDate,
		notif.ReminderID,
	)
	if err != nil {
		return nil, fmt.Errorf("NotifTableCreateReminderNotifications - create: %w", err)
	}
	defer rows.Close()

	results := []models.ReminderNotificationResult{}
	for rows.Next() {
		var result models.ReminderNotificationResult
		err := rows.Scan(
			&result.UserID,
			&result.NotificationID,
			&result.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("NotifTableCreateReminderNotifications - scan: %w", err)
		}

		result.Created = result.NotificationID != nil

		results = append(results, result)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("NotifTableCreateReminderNotifications - rows: %w", err)
	}

	const findExistingNotification = `
	    SELECT
			notification_id,
			created_at
	    FROM notifications
	    WHERE reminder_id = $1
			AND band_id = $2
			AND user_id = $3
	`

	for i := range results {
		result := &results[i]
		if result.NotificationID != nil {
			continue
		}

		err := DB.QueryRowContext(
			ctx,
			findExistingNotification,
			notif.ReminderID,
			*notif.BandID,
			result.UserID,
		).Scan(&result.NotificationID, &result.CreatedAt)

		if err != nil && err != sql.ErrNoRows {
			return nil, fmt.Errorf("look up existing reminder notification: %w", err)
		}
	}

	return results, nil
}

func NotifTableGetNotificationsByUserID(ctx context.Context, bandID, userID string) ([]models.Notification, error) {

	query := `
		SELECT
			n.id,
			n.notification_id,
			n.band_id,
			n.user_id,
			n.type,
			n.item_id,
			n.body,
			n.message,
			n.parent_id,
			n.parent_type,
			n.parent_name,
			COALESCE(e.event_date, n.due_date),
			e.start_time,
			n.created_at,
			n.created_by,
			u.display_name,
			COALESCE(u.profile_image_path, ''),
			n.read_at
		FROM notifications n
		LEFT JOIN users u
			ON n.created_by = u.user_Id
		LEFT JOIN events e
			ON e.event_id = n.item_id
			AND e.band_id = n.band_id
			AND n.type IN ('event_created', 'event_updated', 'event_cancelled', 'event_invite', 'event_all_confirmed')
		WHERE n.user_id = $1
			AND n.band_id = $2
		ORDER BY
			(n.read_at IS NULL) DESC,
			n.created_at DESC
		LIMIT 50
	`

	rows, err := DB.QueryContext(ctx, query, userID, bandID)
	if err != nil {
		return []models.Notification{}, fmt.Errorf("NotifTableGetNotificationsByUserID - query:  %w", err)
	}

	defer rows.Close()

	var notifications []models.Notification

	for rows.Next() {
		var notif models.Notification

		err = rows.Scan(
			&notif.ID,
			&notif.NotificationID,
			&notif.BandID,
			&notif.UserID,
			&notif.Type,
			&notif.ItemID,
			&notif.Body,
			&notif.Message,
			&notif.ParentID,
			&notif.ParentType,
			&notif.ParentName,
			&notif.DueDate,
			&notif.StartTime,
			&notif.CreatedAt,
			&notif.CreatedBy,
			&notif.CreatedByName,
			&notif.CreatedByImagePath,
			&notif.ReadAt,
		)
		if err != nil {
			return []models.Notification{}, fmt.Errorf("NotifTableGetNotificationsByUserID - scan:  %w", err)
		}

		notifications = append(notifications, notif)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("NotifTableGetNotificationsByUserID - rows:  %w", err)
	}

	return notifications, nil
}

func NotifTableMarkNotifAsRead(ctx context.Context, bandID, userID, notifID string) (models.Notification, error) {

	readTime := time.Now()

	query := `
		UPDATE notifications
		SET read_at = COALESCE(read_at, $4)
		WHERE notification_id = $3
			AND band_id = $2
			AND user_id = $1
		RETURNING
			id,
			notification_id,
			band_id,
			user_id,
			type,
			item_id,
			body,
			created_at,
			created_by,
			read_at,
			parent_id,
			parent_type
	`

	var notif models.Notification

	err := DB.QueryRowContext(ctx, query, userID, bandID, notifID, readTime).Scan(
		&notif.ID,
		&notif.NotificationID,
		&notif.BandID,
		&notif.UserID,
		&notif.Type,
		&notif.ItemID,
		&notif.Body,
		&notif.CreatedAt,
		&notif.CreatedBy,
		&notif.ReadAt,
		&notif.ParentID,
		&notif.ParentType,
	)
	if err != nil {
		return models.Notification{}, fmt.Errorf("NotifTableMarkNotifAsRead - query row:  %w", err)
	}

	return notif, nil
}

func NotifTableMarkAllAsRead(ctx context.Context, bandID, userID string) error {

	query := `
		UPDATE notifications
		SET read_at = NOW()
		WHERE user_id = $1
			AND band_id = $2
	`

	_, err := DB.QueryContext(ctx, query, userID, bandID)
	if err != nil {
		return fmt.Errorf("NotifTableMarkAllAsRead - query: %w", err)
	}

	return nil
}
