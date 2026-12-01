package database

import (
	"bandplan/src/models"
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"

	_ "github.com/lib/pq"
)

func UsersTableGetUserByEmail(email string) (models.User, error) {
	var user models.User

	query := `
	SELECT 
		id,
		user_id,
		name,
		COALESCE(first_name, ''),
		COALESCE(last_name, ''),
		display_name,
		LOWER(email),
		COALESCE(slug, ''),
		password_hash,
		COALESCE(profile_image_id, ''),
		COALESCE(profile_image_path, ''),
		COALESCE(timezone, ''),
		is_email_verified,
		legal_accepted,
		legal_accepted_at,
		COALESCE(terms_version, ''),
		COALESCE(privacy_version, ''),
		last_login,
		created_at,
		updated_at
	FROM users u
	WHERE LOWER(email) = $1
	LIMIT 1
	`

	err := DB.QueryRow(
		query,
		strings.ToLower(email),
	).Scan(
		&user.ID,
		&user.UserID,
		&user.Name,
		&user.FirstName,
		&user.LastName,
		&user.DisplayName,
		&user.Email,
		&user.Slug,
		&user.PasswordHash,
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

	if err != nil {
		return models.User{}, fmt.Errorf("UsersTableGetUserByEmail - get user by email:  %w", err)
	}

	return user, nil
}

func UsersTableGetUserByID(userID string) (models.User, error) {
	var user models.User

	query := `
	SELECT 
		id,
		user_id,
		name,
		COALESCE(first_name, ''),
		COALESCE(last_name, ''),
		display_name,
		LOWER(email),
		COALESCE(slug, ''),
		password_hash,
		COALESCE(profile_image_id, ''),
		COALESCE(profile_image_path, ''),
		COALESCE(timezone, ''),
		is_email_verified,
		legal_accepted,
		legal_accepted_at,
		COALESCE(terms_version, ''),
		COALESCE(privacy_version, ''),
		last_login,
		created_at,
		updated_at
	FROM users u
	WHERE user_id = $1
	LIMIT 1
	`

	err := DB.QueryRow(
		query,
		strings.ToLower(userID),
	).Scan(
		&user.ID,
		&user.UserID,
		&user.Name,
		&user.FirstName,
		&user.LastName,
		&user.DisplayName,
		&user.Email,
		&user.Slug,
		&user.PasswordHash,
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

	if err != nil {
		return models.User{}, fmt.Errorf("UsersTableGetUserByEmail - get user by email:  %w", err)
	}

	return user, nil
}

func UsersTableUpdateProfileImage(userID string, imageID string, imagePath string) error {
	query := `
	UPDATE users
	SET
		profile_image_id = $1,
		profile_image_path = $2,
		updated_at = CURRENT_TIMESTAMP
	WHERE user_id = $3
	`

	_, err := DB.Exec(query, imageID, imagePath, userID)
	if err != nil {
		return fmt.Errorf("UsersTableUpdateProfileImage - update profile image:  %w", err)
	}

	return nil
}

func UsersTableUpdateProfile(ctx context.Context, user models.User) (bool, error) {
	tx, err := DB.BeginTx(ctx, nil)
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

func UsersTableUpdatePassword(ctx context.Context, userID, passwordHash string) error {
	query := `
		UPDATE users
		SET
			password_hash = $1,
			updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $2
	`

	result, err := DB.ExecContext(ctx, query, passwordHash, userID)
	if err != nil {
		return fmt.Errorf("UsersTableUpdatePassword - update password: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("UsersTableUpdatePassword - count updated users: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func UsersTableCheckEmailVerification(userID string) (bool, error) {
	log.Println("- UsersTableCheckEmailVerification")

	query := `
		SELECT is_email_verified
		FROM users
		WHERE user_id = $1
	`

	var verified bool

	err := DB.QueryRow(query, userID).Scan(&verified)
	if err != nil {
		return false, fmt.Errorf("UsersTableCheckEmailVerification - check email verification:  %w", err)
	}

	return verified, nil
}

func UsersTableVerifyEmail(userID string) error {
	query := `
		UPDATE users
		SET
			is_email_verified = TRUE,
			email_verified_at = COALESCE(email_verified_at, CURRENT_TIMESTAMP),
			updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $1
	`

	result, err := DB.Exec(query, userID)
	if err != nil {
		return fmt.Errorf("UsersTableVerifyEmail - verify email:  %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("UsersTableVerifyEmail - count updated users:  %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func UsersTableGetUsersByBand(bandID string) ([]models.User, error) {

	query := `
		SELECT
			u.id,
			u.user_id,
			COALESCE(u.name, ''),
			COALESCE(u.first_name, ''),
			COALESCE(u.last_name, ''),
			u.display_name,
			u.email,
			COALESCE(u.slug, ''),
			u.is_admin,
			COALESCE(u.profile_image_id, ''),
			COALESCE(u.profile_image_path, ''),
			COALESCE(u.timezone, ''),
			u.is_email_verified,
			u.legal_accepted,
			u.legal_accepted_at,
			COALESCE(u.terms_version, ''),
			COALESCE(u.privacy_version, ''),
			u.last_login,
			u.created_at,
			u.updated_at
		FROM users u
		LEFT JOIN band_members bm
			ON u.user_id = bm.user_id
		WHERE bm.band_id = $1
	`

	rows, err := DB.Query(query, bandID)
	if err != nil {
		return []models.User{}, fmt.Errorf("UsersTableGetUsersByBand - query users by band:  %w", err)
	}

	defer rows.Close()

	var members []models.User

	for rows.Next() {
		var user models.User

		err := rows.Scan(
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
		if err != nil {
			return []models.User{}, fmt.Errorf("UsersTableGetUsersByBand - scan user:  %w", err)
		}

		members = append(members, user)
	}
	return members, nil
}

func UsersTableTouchLastActive(ctx context.Context, userID string) error {

	query := `
		UPDATE users
		SET last_active_at = NOW()
		WHERE user_id = $1
	`

	_, err := DB.ExecContext(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("UsersTableTouchLastActive - query: %w", err)
	}
	return nil
}
