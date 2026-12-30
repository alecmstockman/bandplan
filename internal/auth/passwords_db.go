package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var errPasswordResetRateLimited = errors.New("password reset rate limited")

func (s *Store) createPasswordResetToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error {
	const query = `
		INSERT INTO password_reset_tokens (
			user_id,
			token_hash,
			expires_at
		) VALUES (
			$1, $2, $3
		) ON CONFLICT (user_id) DO UPDATE SET
			token_hash = EXCLUDED.token_hash,
			expires_at = EXCLUDED.expires_at,
			created_at = CURRENT_TIMESTAMP
		WHERE password_reset_tokens.created_at <= CURRENT_TIMESTAMP - INTERVAL '60 seconds'
	`
	result, err := s.db.ExecContext(ctx, query, userID, tokenHash, expiresAt)
	if err != nil {
		return fmt.Errorf("create password reset token: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count affected password reset tokens: %w", err)
	}
	if rowsAffected == 0 {
		return errPasswordResetRateLimited
	}
	return nil
}

func (s *Store) resetPassword(ctx context.Context, tokenHash, passwordHash string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin password reset: %w", err)
	}
	defer tx.Rollback()

	const query = `
		DELETE FROM password_reset_tokens
		WHERE token_hash = $1
			AND expires_at > NOW()
		RETURNING user_id, expires_at
	`
	var userID string
	var expiresAt time.Time
	if err := tx.QueryRowContext(ctx, query, tokenHash).Scan(&userID, &expiresAt); err != nil {
		return fmt.Errorf("consume password reset token: %w", err)
	}
	if !expiresAt.After(time.Now()) {
		return errors.New("password reset token expired")
	}
	if err := updateUserPassword(ctx, tx, userID, passwordHash); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit password reset: %w", err)
	}
	return nil
}

func (s *Store) updatePassword(ctx context.Context, userID, passwordHash string) error {
	return updateUserPassword(ctx, s.db, userID, passwordHash)
}

func updateUserPassword(
	ctx context.Context,
	db interface {
		ExecContext(context.Context, string, ...any) (sql.Result, error)
	},
	userID,
	passwordHash string,
) error {

	const query = `
		UPDATE users
		SET
			password_hash = $1,
			updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $2
	`
	result, err := db.ExecContext(ctx, query, passwordHash, userID)
	if err != nil {
		return fmt.Errorf("write password hash: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count updated users: %w", err)
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
