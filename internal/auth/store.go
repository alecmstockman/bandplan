package auth

import (
	"bandplan/internal/database"
	"bandplan/internal/models"
	"context"
	"database/sql"
	"fmt"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) getUserByEmail(ctx context.Context, email string) (models.User, error) {
	return database.GetUserByEmail(ctx, s.db, email)
}

func (s *Store) checkEmailVerification(ctx context.Context, userID string) (bool, error) {
	const query = `
		SELECT is_email_verified
		FROM users
		WHERE user_id = $1
	`
	var verified bool
	if err := s.db.QueryRowContext(ctx, query, userID).Scan(&verified); err != nil {
		return false, fmt.Errorf("check email verification: %w", err)
	}
	return verified, nil
}

func (s *Store) touchLastActive(ctx context.Context, userID string) error {
	const query = `
		UPDATE users
		SET last_active_at = NOW()
		WHERE user_id = $1
	`
	if _, err := s.db.ExecContext(ctx, query, userID); err != nil {
		return fmt.Errorf("touch last active: %w", err)
	}
	return nil
}

func (s *Store) getDefaultBand(ctx context.Context, userID string) (models.Band, error) {
	const query = `
		SELECT
			bands.id,
			bands.band_id,
			bands.name,
			bands.slug,
			COALESCE(bands.profile_image_id, ''),
			COALESCE(bands.profile_image_path, ''),
			bands.created_at,
			bands.created_by,
			bands.updated_at,
			bands.updated_by
		FROM bands
		JOIN band_members
			ON bands.band_id = band_members.band_id
		WHERE band_members.user_id = $1
		ORDER BY band_members.created_at, bands.band_id
		LIMIT 1
	`
	var band models.Band
	err := s.db.QueryRowContext(ctx, query, userID).Scan(
		&band.ID,
		&band.BandID,
		&band.Name,
		&band.Slug,
		&band.ProfileImageID,
		&band.ProfileImagePath,
		&band.CreatedAt,
		&band.CreatedBy,
		&band.UpdatedAt,
		&band.UpdatedBy,
	)
	if err != nil {
		return models.Band{}, fmt.Errorf("get default band: %w", err)
	}
	return band, nil
}
