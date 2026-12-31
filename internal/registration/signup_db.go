package registration

import (
	"bandplan/internal/database"
	"bandplan/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

func (s Store) RegisterInitialUserBandAndChat(ctx context.Context, user models.User, band models.Band, registrationTokenHash string) error {

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("RegisterInitialUserBandAndChat - begin transaction:  %w", err)
	}

	defer tx.Rollback()

	userQuery := `
		INSERT INTO users (
			user_id,
			name,
			first_name,
			last_name,
			display_name,
			email,
			slug,
			password_hash,
			is_admin,
			timezone,
			legal_accepted,
			legal_accepted_at,
			terms_version,
			privacy_version
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11,
			CASE WHEN $11 THEN CURRENT_TIMESTAMP ELSE NULL END,
			CASE WHEN $11 THEN NULLIF($12, '') ELSE NULL END,
			CASE WHEN $11 THEN NULLIF($13, '') ELSE NULL END
		)
		`

	_, err = tx.ExecContext(
		ctx,
		userQuery,
		user.UserID,
		user.Name,
		user.FirstName,
		user.LastName,
		user.DisplayName,
		user.Email,
		user.Slug,
		user.PasswordHash,
		user.IsAdmin,
		user.TimeZone,
		user.LegalAccepted,
		user.TermsVersion,
		user.PrivacyVersion,
	)

	if err != nil {
		return fmt.Errorf("RegisterInitialUserBandAndChat - create user:  %w", err)
	}

	if err := createDefaultNotificationPreferences(ctx, tx, user.UserID); err != nil {
		return fmt.Errorf("RegisterInitialUserBandAndChat - create notification preferences: %w", err)
	}

	bandQuery := `
		INSERT INTO bands(
			band_id,
			name,
			slug,
			created_by,
			updated_by
		) VALUES ($1, $2, $3, $4, $5)
	`
	_, err = tx.ExecContext(
		ctx,
		bandQuery,
		band.BandID,
		band.Name,
		band.Slug,
		user.UserID,
		user.UserID,
	)

	if err != nil {
		return fmt.Errorf("RegisterInitialUserBandAndChat - create band:  %w", err)
	}

	_, err = tx.ExecContext(ctx, database.InsertBandMemberWithFullPermissions, band.BandID, user.UserID, true, nil)

	if err != nil {
		return fmt.Errorf("RegisterInitialUserBandAndChat - insert band member:  %w", err)
	}

	chatID := uuid.New().String()
	chatName := fmt.Sprintf("%s (Band Chat)", band.Name)

	primaryChatQuery := `
		INSERT INTO chats (
			chat_id,
			band_id,
			name,
			slug,
			is_primary,
			created_by,
			updated_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7
		)
	`

	_, err = tx.ExecContext(
		ctx,
		primaryChatQuery,
		chatID,
		band.BandID,
		chatName,
		band.Slug,
		true,
		user.UserID,
		user.UserID,
	)

	if err != nil {
		return fmt.Errorf("RegisterInitialUserBandAndChat - create primary chat:  %w", err)
	}

	chatMembersQuery := `
		INSERT INTO chat_members(
			chat_id,
			user_id
		) VALUES (
			$1, $2
		)
	`

	_, err = tx.ExecContext(
		ctx,
		chatMembersQuery,
		chatID,
		user.UserID,
	)
	if err != nil {
		return fmt.Errorf("RegisterInitialUserBandAndChat - insert chat member:  %w", err)
	}

	bandTodoListID := uuid.New().String()
	bandTodoListName := fmt.Sprintf("%v To-do List", band.Name)

	primaryBandToDoListQuery := `
		INSERT INTO todo_lists(
			todo_list_id,
			band_id,
			name,
			is_primary,
			created_by
		) VALUES (
			$1, $2, $3, $4, $5
		)
	`

	_, err = tx.ExecContext(
		ctx,
		primaryBandToDoListQuery,
		bandTodoListID,
		band.BandID,
		bandTodoListName,
		true,
		user.UserID,
	)

	if err != nil {
		return fmt.Errorf("RegisterInitialUserBandAndChat - insert primary band to-do list:  %w", err)
	}

	userTodoListID := uuid.New().String()
	userTodoListName := fmt.Sprintf("%v To-do List", user.DisplayName)

	primaryUserToDoListQuery := `
		INSERT INTO todo_lists(
			todo_list_id,
			user_id,
			name,
			is_primary,
			created_by
		) VALUES (
			$1, $2, $3, $4, $5
		)
	`

	_, err = tx.ExecContext(
		ctx,
		primaryUserToDoListQuery,
		userTodoListID,
		user.UserID,
		userTodoListName,
		true,
		user.UserID,
	)

	if err != nil {
		return fmt.Errorf("RegisterInitialUserBandAndChat - insert primary user to-do list:  %w", err)
	}

	registrationCodeQuery := `
		DELETE FROM user_registrations
		WHERE user_registration_id = $1
			AND email = $2
			AND access_code_hash IS NULL
			AND expires_at > NOW()
	`

	result, err := tx.ExecContext(
		ctx,
		registrationCodeQuery,
		registrationTokenHash,
		user.Email,
	)
	if err != nil {
		return fmt.Errorf("RegisterInitialUserBandAndChat - delete registration code:  %w", err)
	}

	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("RegisterInitialUserBandAndChat - count deleted registration codes:  %w", err)
	}

	if count == 0 {
		return ErrRegistrationExpired
	}
	if count > 1 {
		return errors.New("registration code matches multiple active rows")
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("RegisterInitialUserBandAndChat - commit transaction:  %w", err)
	}

	return nil
}

func (s Store) RegisterNewBandUser(ctx context.Context, user models.User, bandID, chatID, registrationTokenHash, accessCodeHash string) (string, error) {

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("RegisterNewBandUser - begin transaction:  %w", err)
	}

	defer tx.Rollback()

	userQuery := `
		INSERT INTO users (
			user_id,
			name,
			first_name,
			last_name,
			display_name,
			email,
			slug,
			password_hash,
			is_admin,
			timezone,
			legal_accepted,
			legal_accepted_at,
			terms_version,
			privacy_version
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11,
			CASE WHEN $11 THEN CURRENT_TIMESTAMP ELSE NULL END,
			CASE WHEN $11 THEN NULLIF($12, '') ELSE NULL END,
			CASE WHEN $11 THEN NULLIF($13, '') ELSE NULL END
		)
		`

	_, err = tx.ExecContext(
		ctx,
		userQuery,
		user.UserID,
		user.Name,
		user.FirstName,
		user.LastName,
		user.DisplayName,
		user.Email,
		user.Slug,
		user.PasswordHash,
		user.IsAdmin,
		user.TimeZone,
		user.LegalAccepted,
		user.TermsVersion,
		user.PrivacyVersion,
	)

	if err != nil {
		return "", fmt.Errorf("RegisterNewBandUser - create user:  %w", err)
	}

	if err := createDefaultNotificationPreferences(ctx, tx, user.UserID); err != nil {
		return "", fmt.Errorf("RegisterNewBandUser - create notification preferences: %w", err)
	}

	registrationCodeQuery := `
		DELETE FROM user_registrations
		WHERE user_registration_id = $1
			AND email = $2
			AND access_code_hash = $3
			AND expires_at > NOW()
	`

	result, err := tx.ExecContext(
		ctx,
		registrationCodeQuery,
		registrationTokenHash,
		user.Email,
		accessCodeHash,
	)
	if err != nil {
		return "", fmt.Errorf("RegisterNewBandUser - delete registration code:  %w", err)
	}

	count, err := result.RowsAffected()
	if err != nil {
		return "", fmt.Errorf("RegisterNewBandUser - count deleted registration codes:  %w", err)
	}

	if count == 0 {
		return "", ErrRegistrationExpired
	}
	if count > 1 {
		return "", errors.New("registration code matches multiple active rows")
	}

	accessCodeQuery := `
		DELETE FROM access_codes
		WHERE code_hash = $1
		AND band_id = $2
		AND expires_at > NOW()
	`

	result, err = tx.ExecContext(
		ctx,
		accessCodeQuery,
		accessCodeHash,
		bandID,
	)

	if err != nil {
		return "", fmt.Errorf("RegisterNewBandUser - delete access code:  %w", err)
	}

	count, err = result.RowsAffected()
	if err != nil {
		return "", fmt.Errorf("RegisterNewBandUser - count deleted access codes:  %w", err)
	}

	if count == 0 {
		return "", database.ErrAccessCodeExpired
	}
	if count > 1 {
		return "", errors.New("access code matches multiple active rows")
	}

	_, err = tx.ExecContext(ctx, database.InsertBandMemberWithBasicPermissions, bandID, user.UserID)

	if err != nil {
		return "", fmt.Errorf("RegisterNewBandUser - insert band member:  %w", err)
	}

	chatMembersQuery := `
		INSERT INTO chat_members(
			chat_id,
			user_id
		) VALUES (
			$1, $2
		)
	`

	_, err = tx.ExecContext(
		ctx,
		chatMembersQuery,
		chatID,
		user.UserID,
	)
	if err != nil {
		return "", fmt.Errorf("RegisterNewBandUser - insert chat member:  %w", err)
	}

	userTodoListID := uuid.New().String()
	userTodoListName := fmt.Sprintf("%v To-do List", user.DisplayName)

	primaryUserToDoListQuery := `
		INSERT INTO todo_lists(
			todo_list_id,
			user_id,
			name,
			is_primary,
			created_by
		) VALUES (
			$1, $2, $3, $4, $5
		)
	`

	_, err = tx.ExecContext(
		ctx,
		primaryUserToDoListQuery,
		userTodoListID,
		user.UserID,
		userTodoListName,
		true,
		user.UserID,
	)

	if err != nil {
		return "", fmt.Errorf("RegisterNewBandUser - insert primary user to-do list:  %w", err)
	}

	if err := tx.Commit(); err != nil {
		return bandID, fmt.Errorf("RegisterNewBandUser - commit transaction:  %w", err)
	}

	return bandID, nil
}

func (s *Store) primaryChatID(ctx context.Context, bandID string) (string, error) {

	query := `
		SELECT chat_id
		FROM chats
		WHERE chats.band_id = $1
			AND chats.is_primary = TRUE;
	`

	var chatID string

	err := s.db.QueryRowContext(ctx, query, bandID).Scan(
		&chatID,
	)
	if err != nil {
		return "", fmt.Errorf("ChatsTableGetPrimaryChatIDByBandID - get primary chat id:  %w", err)
	}

	return chatID, nil
}

// createDefaultNotificationPreferences creates default preferences within the caller's
// transaction without changing any existing preferences.
func createDefaultNotificationPreferences(ctx context.Context, tx *sql.Tx, userID string) error {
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
