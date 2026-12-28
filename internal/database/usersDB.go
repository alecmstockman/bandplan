package database

import (
	"bandplan/internal/models"
	"context"
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/lib/pq"
)

func GetUserByEmail(ctx context.Context, db *sql.DB, email string) (models.User, error) {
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

	err := db.QueryRowContext(
		ctx, query,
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
