package accountverification

import (
	"bandplan/internal/database"
	"bandplan/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var (
	errVerificationCodeExpired      = errors.New("email verification code expired")
	errEmailVerificationRateLimited = errors.New("email verification rate limited")
)

func (s Store) redeemCode(ctx context.Context, tokenHash string) (string, error) {
	if tokenHash == "" {
		return "", errors.New("no email verification code provided")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("begin email verification transaction: %w", err)
	}
	defer tx.Rollback()

	selectQuery := `
		SELECT user_id, expires_at
		FROM email_verification_tokens
		WHERE token_hash = $1
		FOR UPDATE
	`

	var userID string
	var expiresAt time.Time
	if err := tx.QueryRowContext(ctx, selectQuery, tokenHash).Scan(&userID, &expiresAt); err != nil {
		return "", fmt.Errorf("get verification code: %w", err)
	}
	if !expiresAt.After(time.Now().UTC()) {
		return "", errVerificationCodeExpired
	}

	deleteQuery := `
		DELETE FROM email_verification_tokens
		WHERE token_hash = $1
	`
	result, err := tx.ExecContext(ctx, deleteQuery, tokenHash)
	if err != nil {
		return "", fmt.Errorf("consume verification code: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return "", fmt.Errorf("count consumed verification codes: %w", err)
	}
	if rowsAffected != 1 {
		return "", sql.ErrNoRows
	}

	query := `
		UPDATE users
		SET
			is_email_verified = TRUE,
			email_verified_at = COALESCE(email_verified_at, CURRENT_TIMESTAMP),
			updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $1
	`
	result, err = tx.ExecContext(ctx, query, userID)
	if err != nil {
		return "", fmt.Errorf("verify email: %w", err)
	}
	rowsAffected, err = result.RowsAffected()
	if err != nil {
		return "", fmt.Errorf("count users updated by verification: %w", err)
	}
	if rowsAffected == 0 {
		return "", sql.ErrNoRows
	}

	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit email verification transaction: %w", err)
	}
	return userID, nil
}

func (s Store) expiredUserByTokenHash(ctx context.Context, tokenHash string) (string, string, error) {
	query := `
		SELECT evt.user_id, evt.email
		FROM email_verification_tokens evt
		JOIN users u ON u.user_id = evt.user_id
		WHERE evt.token_hash = $1
			AND evt.expires_at <= NOW()
			AND u.is_email_verified = FALSE
		LIMIT 1
	`

	var userID string
	var email string
	if err := s.db.QueryRowContext(ctx, query, tokenHash).Scan(&userID, &email); err != nil {
		return "", "", fmt.Errorf("get expired verification user: %w", err)
	}
	return userID, email, nil
}

func insertVerificationCode(ctx context.Context, tx *sql.Tx, userID, email, tokenHash string, expiresAt time.Time) error {
	query := `
		INSERT INTO email_verification_tokens (
			user_id,
			email,
			token_hash,
			expires_at
		) VALUES (
			$1, $2, $3, $4
		)
		ON CONFLICT (user_id) DO UPDATE SET
			email = EXCLUDED.email,
			token_hash = EXCLUDED.token_hash,
			expires_at = EXCLUDED.expires_at,
			created_at = CURRENT_TIMESTAMP
		WHERE email_verification_tokens.created_at <= CURRENT_TIMESTAMP - INTERVAL '60 seconds'
	`

	result, err := tx.ExecContext(ctx, query, userID, email, tokenHash, expiresAt)
	if err != nil {
		return fmt.Errorf("EmailVerificationTableCreateCode - create code:  %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("EmailVerificationTableCreateCode - count affected verification tokens:  %w", err)
	}
	if rowsAffected == 0 {
		return errEmailVerificationRateLimited
	}

	return nil
}

func (s *Store) getUserByEmail(ctx context.Context, email string) (models.User, error) {
	return database.GetUserByEmail(ctx, s.db, email)
}
