package registration

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"
)

var ErrRegistrationExpired = errors.New("registration expired")

func (s Store) UsersRegTableCreateInititialUser(ctx context.Context, user UserRegistration) (UserRegistration, error) {

	expiresAt := time.Now().Add(10 * time.Minute)

	query := `
		INSERT INTO user_registrations (
			user_registration_id,
			access_code_hash,
			first_name,
			last_name,
			display_name,
			band_id,
			timezone,
			email,
			expires_at
		) VALUES (
			$1, NULLIF($2, ''), $3, $4, $5, NULLIF($6, ''), $7, $8, $9
		)
		RETURNING
			id,
			user_registration_id,
			COALESCE(access_code_hash, ''),
			first_name,
			last_name,
			display_name,
			COALESCE(band_id, ''),
			timezone,
			email,
			email_verified,
			created_at,
			updated_at,
			expires_at
	`

	var newUser UserRegistration

	err := s.db.QueryRowContext(
		ctx,
		query,
		user.RegistrationTokenHash,
		user.AccessCodeHash,
		user.FirstName,
		user.LastName,
		user.DisplayName,
		user.BandID,
		user.Timezone,
		user.Email,
		expiresAt,
	).Scan(
		&newUser.ID,
		&newUser.RegistrationTokenHash,
		&newUser.AccessCodeHash,
		&newUser.FirstName,
		&newUser.LastName,
		&newUser.DisplayName,
		&newUser.BandID,
		&newUser.Timezone,
		&newUser.Email,
		&newUser.EmailVerified,
		&newUser.CreatedAt,
		&newUser.UpdatedAt,
		&newUser.ExpiresAt,
	)
	if err != nil {
		return UserRegistration{}, fmt.Errorf("UsersRegTableCreateInititialUser - create initial user:  %w", err)
	}

	return newUser, nil
}

func (s Store) UsersRegTableUpdateInitialUser(ctx context.Context, user UserRegistration) (UserRegistration, error) {

	query := `
		UPDATE user_registrations
		SET
			first_name = $2,
			last_name = $3,
			display_name = $4,
			timezone = $5,
			email = $6,
			updated_at = CURRENT_TIMESTAMP
		WHERE user_registration_id = $1
			AND expires_at > NOW()
		RETURNING
			id,
			user_registration_id,
			COALESCE(access_code_hash, ''),
			first_name,
			last_name,
			display_name,
			COALESCE(band_id, ''),
			timezone,
			email,
			email_verified,
			created_at,
			updated_at,
			expires_at
	`

	var updatedUser UserRegistration

	err := s.db.QueryRowContext(
		ctx,
		query,
		user.RegistrationTokenHash,
		user.FirstName,
		user.LastName,
		user.DisplayName,
		user.Timezone,
		user.Email,
	).Scan(
		&updatedUser.ID,
		&updatedUser.RegistrationTokenHash,
		&updatedUser.AccessCodeHash,
		&updatedUser.FirstName,
		&updatedUser.LastName,
		&updatedUser.DisplayName,
		&updatedUser.BandID,
		&updatedUser.Timezone,
		&updatedUser.Email,
		&updatedUser.EmailVerified,
		&updatedUser.CreatedAt,
		&updatedUser.UpdatedAt,
		&updatedUser.ExpiresAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return UserRegistration{}, ErrRegistrationExpired
		}
		return UserRegistration{}, fmt.Errorf("UsersRegTableUpdateInitialUser - update initial user:  %w", err)
	}

	if updatedUser.ExpiresAt.Before(time.Now().UTC()) {
		return UserRegistration{}, ErrRegistrationExpired
	}

	return updatedUser, nil
}

func (s Store) updateRegistrationBand(ctx context.Context, registrationTokenHash, accessCodeHash, bandID string) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE user_registrations
		SET access_code_hash = NULLIF($2, ''), band_id = NULLIF($3, ''), updated_at = CURRENT_TIMESTAMP
		WHERE user_registration_id = $1 AND expires_at > NOW()
	`, registrationTokenHash, accessCodeHash, bandID)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrRegistrationExpired
	}
	return nil
}

func (s Store) discardRegistration(ctx context.Context, registrationTokenHash string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM user_registrations WHERE user_registration_id = $1`, registrationTokenHash)
	return err
}

func (s Store) UserRegTableValidateRegistrationToken(ctx context.Context, registrationTokenHash string) (bool, error) {
	query := `
		SELECT expires_at
		FROM user_registrations
		WHERE user_registration_id = $1
	`
	var expiresAt time.Time
	err := s.db.QueryRowContext(
		ctx,
		query,
		registrationTokenHash,
	).Scan(
		&expiresAt,
	)

	if err != nil {
		return false, fmt.Errorf("UserRegTableValidateRegistrationToken - validate registration token:  %w", err)
	}
	if !expiresAt.After(time.Now().UTC()) {
		return false, ErrRegistrationExpired
	}
	return true, nil
}

func (s Store) UsersRegTableGetRegistrationToken(ctx context.Context, registrationTokenHash string) (UserRegistration, error) {
	query := `
		SELECT
			id,
			user_registration_id,
			COALESCE(access_code_hash, ''),
			first_name,
			last_name,
			display_name,
			COALESCE(band_id, ''),
			timezone,
			email,
			email_verified,
			created_at,
			updated_at,
			expires_at
		FROM user_registrations
		WHERE user_registration_id = $1
	`

	var newUser UserRegistration

	err := s.db.QueryRowContext(ctx, query, registrationTokenHash).Scan(
		&newUser.ID,
		&newUser.RegistrationTokenHash,
		&newUser.AccessCodeHash,
		&newUser.FirstName,
		&newUser.LastName,
		&newUser.DisplayName,
		&newUser.BandID,
		&newUser.Timezone,
		&newUser.Email,
		&newUser.EmailVerified,
		&newUser.CreatedAt,
		&newUser.UpdatedAt,
		&newUser.ExpiresAt,
	)
	if err != nil {
		return UserRegistration{}, fmt.Errorf("UsersRegTableGetRegistrationToken - get registration token:  %w", err)
	}

	if newUser.ExpiresAt.Before(time.Now().UTC()) {
		return UserRegistration{}, ErrRegistrationExpired
	}

	return newUser, nil
}

func (s Store) UsersRegTableDeleteExpiredUserByEmail(ctx context.Context, email string) error {
	query := `
		DELETE FROM user_registrations
		WHERE LOWER(email) = LOWER($1)
			AND expires_at <= NOW()
	`

	_, err := s.db.ExecContext(ctx, query, email)
	if err != nil {
		log.Println("Unable to delete user registration", err)
		return fmt.Errorf("UsersRegTableDeleteExpiredUserByEmail - delete expired user registration:  %w", err)
	}

	return nil
}
