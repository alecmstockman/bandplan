package profile

import (
	"bandplan/internal/database"
	"bandplan/internal/models"
	"context"
	"database/sql"
	"fmt"
	"strings"
)

func (s *Store) notifications(ctx context.Context, bandID, userID string) ([]models.Notification, error) {
	return database.NotifTableGetNotificationsByUserID(ctx, s.db, bandID, userID)
}

func (s *Store) getBandMemberByID(ctx context.Context, bandID, userID string) (models.User, error) {
	var user models.User

	query := `
	SELECT
		u.id,
		u.user_id,
		name,
		COALESCE(first_name, ''),
		COALESCE(last_name, ''),
		display_name,
		LOWER(email),
		COALESCE(slug, ''),
		bm.is_admin,
		COALESCE(profile_image_id, ''),
		COALESCE(profile_image_path, ''),
		COALESCE(timezone, ''),
		is_email_verified,
		legal_accepted,
		legal_accepted_at,
		COALESCE(terms_version, ''),
		COALESCE(privacy_version, ''),
		last_login,
		u.created_at,
		u.updated_at
	FROM users u
	JOIN band_members bm
		ON bm.user_id = u.user_id
	WHERE u.user_id = $1
		AND bm.band_id = $2
	LIMIT 1
	`

	err := s.db.QueryRowContext(
		ctx,
		query,
		strings.ToLower(userID),
		bandID,
	).Scan(
		&user.ID,
		&user.UserID,
		&user.Name,
		&user.FirstName,
		&user.LastName,
		&user.DisplayName,
		&user.Email,
		&user.Slug,
		&user.IsAdmin,
		&user.ProfileImageID,
		&user.ProfileImagePath,
		&user.TimeZone,
		&user.IsEmailVerified,
		&user.LegalAccepted,
		&user.LegalAcceptedAt,
		&user.TermsVersion,
		&user.PrivacyVersion,
		&user.LastLogin,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return models.User{}, sql.ErrNoRows
	}
	if err != nil {
		return models.User{}, fmt.Errorf("get band member by ID: %w", err)
	}

	return user, nil
}

func (s *Store) updateProfileImage(ctx context.Context, userID string, imageID string, imagePath string) error {
	query := `
	UPDATE users
	SET
		profile_image_id = $1,
		profile_image_path = $2,
		updated_at = CURRENT_TIMESTAMP
	WHERE user_id = $3
	`

	_, err := s.db.ExecContext(ctx, query, imageID, imagePath, userID)
	if err != nil {
		return fmt.Errorf("UsersTableUpdateProfileImage - update profile image:  %w", err)
	}

	return nil
}

func (s *Store) updateProfile(ctx context.Context, user models.User) (bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("UsersTableUpdateProfile - begin transaction:  %w", err)
	}
	defer tx.Rollback()

	var currentEmail string
	err = tx.QueryRowContext(
		ctx,
		`SELECT email FROM users WHERE user_id = $1 FOR UPDATE`,
		user.UserID,
	).Scan(&currentEmail)
	if err != nil {
		return false, fmt.Errorf("UsersTableUpdateProfile - get current email:  %w", err)
	}

	emailChanged := currentEmail != user.Email
	_, err = tx.ExecContext(ctx, `
		UPDATE users
		SET
			name = $1,
			first_name = $2,
			last_name = $3,
			display_name = $4,
			email = $5,
			timezone = $6,
			is_email_verified = CASE WHEN $7 THEN FALSE ELSE is_email_verified END,
			email_verified_at = CASE WHEN $7 THEN NULL ELSE email_verified_at END,
			updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $8
	`,
		user.Name,
		user.FirstName,
		user.LastName,
		user.DisplayName,
		user.Email,
		user.TimeZone,
		emailChanged,
		user.UserID,
	)
	if err != nil {
		return false, fmt.Errorf("UsersTableUpdateProfile - update profile:  %w", err)
	}

	if emailChanged {
		_, err = tx.ExecContext(
			ctx,
			`DELETE FROM email_verification_tokens WHERE user_id = $1`,
			user.UserID,
		)
		if err != nil {
			return false, fmt.Errorf("UsersTableUpdateProfile - delete email verification token:  %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("UsersTableUpdateProfile - commit transaction:  %w", err)
	}

	return emailChanged, nil
}
