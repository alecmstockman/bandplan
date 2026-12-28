package bands

import (
	"bandplan/internal/clients"
	"bandplan/internal/models"
	"bandplan/internal/tokens"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var errEmailVerificationRateLimited = errors.New("email verification rate limited")

func (s *Service) sendEmailVerification(ctx context.Context, band models.Band) error {
	if band.EmailAddress == "" {
		return nil
	}

	token, err := tokens.GenerateSessionToken()
	if err != nil {
		return fmt.Errorf("generate band email verification token: %w", err)
	}
	tokenHash := tokens.HashRegistrationCode(token)

	return s.store.createVerificationCode(ctx, band, tokenHash, func() error {
		return clients.SendBandEmailVerification(models.BandVerificationPage{
			BandID:   band.BandID,
			BandName: band.Name,
			Email:    band.EmailAddress,
			Token:    token,
		})
	})
}

func (s *Store) createVerificationCode(ctx context.Context, band models.Band, tokenHash string, send func() error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin band email verification transaction: %w", err)
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(
		ctx,
		`
		INSERT INTO band_email_verification_tokens (
			band_id,
			email,
			token_hash,
			expires_at
		) VALUES ($1, $2, $3, $4)
		ON CONFLICT (band_id) DO UPDATE SET
			email = EXCLUDED.email,
			token_hash = EXCLUDED.token_hash,
			expires_at = EXCLUDED.expires_at,
			created_at = CURRENT_TIMESTAMP
		WHERE band_email_verification_tokens.created_at <= CURRENT_TIMESTAMP - INTERVAL '60 seconds'
		`,
		band.BandID,
		band.EmailAddress,
		tokenHash,
		time.Now().UTC().Add(30*time.Minute),
	)
	if err != nil {
		return fmt.Errorf("create band email verification code: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count affected band verification tokens: %w", err)
	}
	if rowsAffected == 0 {
		return errEmailVerificationRateLimited
	}

	if err := send(); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit band email verification transaction: %w", err)
	}
	return nil
}

func (s *Store) redeemVerificationCode(ctx context.Context, tokenHash string) (string, error) {
	if tokenHash == "" {
		return "", errors.New("no band email verification code provided")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("begin band email verification transaction: %w", err)
	}
	defer tx.Rollback()

	var bandID string
	var email string
	err = tx.QueryRowContext(ctx, `
		DELETE FROM band_email_verification_tokens
		WHERE token_hash = $1
			AND expires_at > CURRENT_TIMESTAMP
		RETURNING band_id, email
	`, tokenHash).Scan(&bandID, &email)
	if err != nil {
		return "", fmt.Errorf("consume band email verification code: %w", err)
	}

	result, err := tx.ExecContext(ctx, `
		UPDATE bands
		SET
			is_email_verified = TRUE,
			email_verified_at = CURRENT_TIMESTAMP,
			updated_at = CURRENT_TIMESTAMP
		WHERE band_id = $1
			AND email_address = $2
	`, bandID, email)
	if err != nil {
		return "", fmt.Errorf("verify band email: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return "", fmt.Errorf("count updated bands: %w", err)
	}
	if rowsAffected == 0 {
		return "", sql.ErrNoRows
	}

	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit band email verification transaction: %w", err)
	}

	return bandID, nil
}

func (s *Service) resendEmailVerification(ctx context.Context, band models.Band) error {
	if band.EmailAddress == "" || band.IsEmailVerified {
		return nil
	}

	err := s.sendEmailVerification(ctx, band)
	if errors.Is(err, errEmailVerificationRateLimited) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("resend band email verification: %w", err)
	}

	return nil
}
