package database

import (
	"context"
	"database/sql"
	"fmt"
)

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
