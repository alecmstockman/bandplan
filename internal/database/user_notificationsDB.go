package database

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	"bandplan/internal/models"
)

func notificationPreferenceTable(channel string) (string, error) {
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

// Missing rows use the channel defaults established by the preferences migration.
func UserNotificationsGetPreferences(ctx context.Context, userID string) (models.NotificationPreferences, error) {
	var prefs models.NotificationPreferences
	err := DB.QueryRowContext(ctx, `
		SELECT
			COALESCE((SELECT enabled FROM user_app_notifications WHERE user_id = $1), TRUE),
			COALESCE((SELECT enabled FROM user_push_notifications WHERE user_id = $1), TRUE),
			COALESCE((SELECT enabled FROM user_email_notifications WHERE user_id = $1), TRUE)
	`, userID).Scan(&prefs.AppEnabled, &prefs.PushEnabled, &prefs.EmailEnabled)
	return prefs, err
}

func UserNotificationsSetEnabled(ctx context.Context, userID, channel string, enabled bool) error {
	table, err := notificationPreferenceTable(channel)
	if err != nil {
		return err
	}
	// The table name comes only from the allowlist above, never request input.
	_, err = DB.ExecContext(ctx, `INSERT INTO `+table+` (user_id, enabled)
		VALUES ($1, $2)
		ON CONFLICT (user_id) DO UPDATE SET enabled = EXCLUDED.enabled, updated_at = CURRENT_TIMESTAMP`,
		userID, enabled)
	return err
}

// UserNotificationsAllow fails closed for optional delivery, without failing the
// underlying event, chat, or other action.
func UserNotificationsAllow(ctx context.Context, userID, channel string) bool {
	table, err := notificationPreferenceTable(channel)
	if err != nil {
		slog.Error("invalid notification preference channel", "channel", channel)
		return false
	}
	var enabled bool
	err = DB.QueryRowContext(ctx, `SELECT COALESCE((SELECT enabled FROM `+table+` WHERE user_id = $1), TRUE)`,
		userID).Scan(&enabled)
	if err != nil {
		slog.Error("notification skipped: preference lookup failed",
			"user_id", userID, "channel", channel, "error", err)
		return false
	}
	return enabled
}

// UserNotificationsCreateRows creates default preferences within the caller's
// transaction without changing any existing preferences.
func UserNotificationsCreateRows(ctx context.Context, tx *sql.Tx, userID string) error {
	queries := []string{
		`INSERT INTO user_app_notifications (user_id) VALUES ($1) ON CONFLICT (user_id) DO NOTHING`,
		`INSERT INTO user_push_notifications (user_id) VALUES ($1) ON CONFLICT (user_id) DO NOTHING`,
		`INSERT INTO user_email_notifications (user_id) VALUES ($1) ON CONFLICT (user_id) DO NOTHING`,
	}

	for _, query := range queries {
		if _, err := tx.ExecContext(ctx, query, userID); err != nil {
			return fmt.Errorf("UserNotificationsCreateRows - create default preferences: %w", err)
		}
	}

	return nil
}
