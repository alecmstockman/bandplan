package database

import (
	"bandplan/internal/models"
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
)

// Creation helpers return eligible recipients, including those who opted out of
// in-app notifications. Push delivery must remain independent of in-app inserts.
func NotifTableCreateUserNotification(ctx context.Context, db *sql.DB, notif models.Notification) (string, error) {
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

	_, err := db.ExecContext(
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

func NotifTableGetNotificationsByUserID(ctx context.Context, db *sql.DB, bandID, userID string) ([]models.Notification, error) {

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

	rows, err := db.QueryContext(ctx, query, userID, bandID)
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
