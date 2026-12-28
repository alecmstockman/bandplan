package database

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
)

// NotificationPreferenceTable returns the allowed table for a delivery channel.
func NotificationPreferenceTable(channel string) (string, error) {
	switch channel {
	case "app":
		return "user_app_notifications", nil
	case "push":
		return "user_push_notifications", nil
	case "email":
		return "user_email_notifications", nil
	default:
		return "", fmt.Errorf("invalid notification channel")
	}
}

// UserNotificationsAllow fails closed for optional delivery, without failing the
// underlying event, chat, or other action.
func UserNotificationsAllow(ctx context.Context, db *sql.DB, userID, channel string) bool {
	table, err := NotificationPreferenceTable(channel)
	if err != nil {
		slog.Error("invalid notification preference channel", "channel", channel)
		return false
	}
	var enabled bool
	err = db.QueryRowContext(ctx, `SELECT COALESCE((SELECT enabled FROM `+table+` WHERE user_id = $1), TRUE)`,
		userID).Scan(&enabled)
	if err != nil {
		slog.Error("notification skipped: preference lookup failed",
			"user_id", userID, "channel", channel, "error", err)
		return false
	}
	return enabled
}
