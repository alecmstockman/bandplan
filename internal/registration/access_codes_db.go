package registration

import (
	"bandplan/internal/database"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

func (s Store) AccessCodesTablesCreateCode(ctx context.Context, bandID, userID, codeHash string, expiresAt time.Time) error {

	inviteID := uuid.NewString()

	query := `
		INSERT INTO access_codes(
			invite_id,
			code_hash, 
			band_id, 
			created_by,
			expires_at
		)
		VALUES (
			$1, $2, $3, $4, $5
		)
	`
	_, err := s.db.ExecContext(
		ctx,
		query,
		inviteID,
		codeHash,
		bandID,
		userID,
		expiresAt,
	)

	if err != nil {
		return fmt.Errorf("AccessCodesTablesCreateCode - create code:  %w", err)
	}

	return nil
}

func (s Store) AccessCodesTableValidateCodeReturnBandID(ctx context.Context, code string) (string, error) {

	if code == "" {
		return "", errors.New("no access code provided")
	}

	query := `
		SELECT band_id, expires_at
		FROM access_codes
		WHERE code_hash = $1
	`

	var bandID string
	var expiresAt time.Time

	err := s.db.QueryRowContext(ctx, query, code).Scan(&bandID, &expiresAt)
	if err != nil {
		return "", fmt.Errorf("AccessCodesTableValidateCodeReturnBandID - validate code:  %w", err)
	}
	if !expiresAt.After(time.Now().UTC()) {
		return "", database.ErrAccessCodeExpired
	}

	return bandID, nil
}
