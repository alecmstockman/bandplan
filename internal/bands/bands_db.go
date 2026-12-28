package bands

import (
	"bandplan/internal/database"
	"bandplan/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

var errBandAlreadyJoined = errors.New("user is already a member of this band")

func (s *Store) getMemberByID(ctx context.Context, bandID, userID string) (models.UserPermissions, error) {
	return database.BandMembersTableGetMemberByID(ctx, s.db, bandID, userID)
}

func (s *Store) getBandsByUserID(ctx context.Context, userID string) ([]models.Band, error) {
	query := `
	SELECT
		bands.id,
		bands.band_id,
		bands.name,
		bands.slug,
		COALESCE(bands.profile_image_path, ''),
		bands.created_at,
		bands.created_by,
		bands.updated_at,
		bands.updated_by
	FROM bands
	JOIN band_members
		ON bands.band_id = band_members.band_id
	WHERE band_members.user_id = $1
	ORDER BY bands.name, bands.band_id
	`

	rows, err := s.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("query bands by user id: %w", err)
	}
	defer rows.Close()

	bands := make([]models.Band, 0)
	for rows.Next() {
		var band models.Band
		err = rows.Scan(
			&band.ID,
			&band.BandID,
			&band.Name,
			&band.Slug,
			&band.ProfileImagePath,
			&band.CreatedAt,
			&band.CreatedBy,
			&band.UpdatedAt,
			&band.UpdatedBy,
		)
		if err != nil {
			return nil, fmt.Errorf("scan band: %w", err)
		}
		bands = append(bands, band)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate bands: %w", err)
	}

	return bands, nil
}

func (s *Store) getBandByBandIDAndUserID(ctx context.Context, bandID, userID string) (models.Band, error) {
	query := `
		SELECT
			bands.id,
			bands.band_id,
			bands.name,
			bands.slug,
			COALESCE(bands.profile_image_id, ''),
			COALESCE(bands.profile_image_path, ''),
			COALESCE(bands.email_address, ''),
			bands.is_email_verified,
			COALESCE(bands.timezone, ''),
			COALESCE(bands.city, ''),
			COALESCE(bands.state, ''),
			COALESCE(bands.country, ''),
			bands.created_at,
			bands.created_by,
			bands.updated_at,
			bands.updated_by
		FROM bands
		JOIN band_members
			ON bands.band_id = band_members.band_id
		WHERE bands.band_id = $1
			AND band_members.user_id = $2
	`

	var band models.Band
	err := s.db.QueryRowContext(ctx, query, bandID, userID).Scan(
		&band.ID,
		&band.BandID,
		&band.Name,
		&band.Slug,
		&band.ProfileImageID,
		&band.ProfileImagePath,
		&band.EmailAddress,
		&band.IsEmailVerified,
		&band.Timezone,
		&band.City,
		&band.State,
		&band.Country,
		&band.CreatedAt,
		&band.CreatedBy,
		&band.UpdatedAt,
		&band.UpdatedBy,
	)
	if err != nil {
		return models.Band{}, fmt.Errorf("get band by band id and user id: %w", err)
	}

	return band, nil
}

func (s *Store) updateProfileImage(ctx context.Context, bandID, imageID, imagePath string) error {
	query := `
	UPDATE bands
	SET
		profile_image_id = $1,
		profile_image_path = $2,
		updated_at = CURRENT_TIMESTAMP
	WHERE band_id = $3
	`

	_, err := s.db.ExecContext(ctx, query, imageID, imagePath, bandID)
	if err != nil {
		return fmt.Errorf("update band profile image: %w", err)
	}

	return nil
}

func (s *Store) updateProfile(ctx context.Context, band models.Band, userID string) (bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin band profile update: %w", err)
	}
	defer tx.Rollback()

	var currentEmail string
	err = tx.QueryRowContext(ctx, `
		SELECT COALESCE(b.email_address, '')
		FROM bands b
		JOIN band_members bm ON bm.band_id = b.band_id
		WHERE b.band_id = $1
			AND bm.user_id = $2
			AND bm.edit_band = TRUE
		FOR UPDATE OF b
	`, band.BandID, userID).Scan(&currentEmail)
	if err != nil {
		return false, fmt.Errorf("get current band email: %w", err)
	}

	emailChanged := currentEmail != band.EmailAddress
	result, err := tx.ExecContext(ctx, `
		UPDATE bands
		SET
			name = $1,
			email_address = NULLIF($2, ''),
			timezone = $3,
			city = NULLIF($4, ''),
			state = NULLIF($5, ''),
			country = NULLIF($6, ''),
			is_email_verified = CASE WHEN $7 THEN FALSE ELSE is_email_verified END,
			email_verified_at = CASE WHEN $7 THEN NULL ELSE email_verified_at END,
			updated_by = $8,
			updated_at = CURRENT_TIMESTAMP
		WHERE band_id = $9
	`,
		band.Name,
		band.EmailAddress,
		band.Timezone,
		band.City,
		band.State,
		band.Country,
		emailChanged,
		userID,
		band.BandID,
	)
	if err != nil {
		return false, fmt.Errorf("update band profile: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("count updated bands: %w", err)
	}
	if rowsAffected == 0 {
		return false, sql.ErrNoRows
	}

	if emailChanged {
		if _, err := tx.ExecContext(ctx, `DELETE FROM band_email_verification_tokens WHERE band_id = $1`, band.BandID); err != nil {
			return false, fmt.Errorf("delete band email verification token: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit band profile update: %w", err)
	}

	return emailChanged, nil
}

func (s *Store) createForExistingUser(ctx context.Context, band models.Band, userID string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("BandsTableCreateForExistingUser - begin transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO bands (
			band_id, name, slug, created_by, updated_by
		) VALUES ($1, $2, $3, $4, $4)
	`, band.BandID, band.Name, band.Slug, userID)
	if err != nil {
		return fmt.Errorf("BandsTableCreateForExistingUser - create band: %w", err)
	}

	_, err = tx.ExecContext(ctx, database.InsertBandMemberWithFullPermissions, band.BandID, userID, true, userID)
	if err != nil {
		return fmt.Errorf("BandsTableCreateForExistingUser - add band member: %w", err)
	}

	chatID := uuid.NewString()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO chats (
			chat_id, band_id, name, slug, is_primary, created_by, updated_by
		) VALUES ($1, $2, $3, $4, TRUE, $5, $5)
	`, chatID, band.BandID, fmt.Sprintf("%s (Band Chat)", band.Name), band.Slug, userID)
	if err != nil {
		return fmt.Errorf("BandsTableCreateForExistingUser - create primary chat: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO chat_members (chat_id, user_id)
		VALUES ($1, $2)
	`, chatID, userID)
	if err != nil {
		return fmt.Errorf("BandsTableCreateForExistingUser - add chat member: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO todo_lists (
			todo_list_id, band_id, name, is_primary, created_by
		) VALUES ($1, $2, $3, TRUE, $4)
	`, uuid.NewString(), band.BandID, fmt.Sprintf("%s To-do List", band.Name), userID)
	if err != nil {
		return fmt.Errorf("BandsTableCreateForExistingUser - create primary to-do list: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("BandsTableCreateForExistingUser - commit transaction: %w", err)
	}

	return nil
}

func (s *Store) joinWithAccessCode(ctx context.Context, userID, sessionToken, accessCodeHash string) (string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("BandMembersJoinWithAccessCode - begin transaction:  %w", err)
	}
	defer tx.Rollback()

	var bandID string
	err = tx.QueryRowContext(ctx, `
		DELETE FROM access_codes
		WHERE code_hash = $1
			AND expires_at > NOW()
		RETURNING band_id
	`, accessCodeHash).Scan(&bandID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", database.ErrAccessCodeExpired
	}
	if err != nil {
		return "", fmt.Errorf("BandMembersJoinWithAccessCode - consume access code:  %w", err)
	}

	result, err := tx.ExecContext(ctx, `
		INSERT INTO band_members (band_id, user_id)
		VALUES ($1, $2)
		ON CONFLICT (band_id, user_id) DO NOTHING
	`, bandID, userID)
	if err != nil {
		return "", fmt.Errorf("BandMembersJoinWithAccessCode - insert band member:  %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return "", fmt.Errorf("BandMembersJoinWithAccessCode - count inserted band members:  %w", err)
	}
	if affected == 0 {
		return "", errBandAlreadyJoined
	}

	var chatID string
	err = tx.QueryRowContext(ctx, `
		SELECT chat_id
		FROM chats
		WHERE band_id = $1
			AND is_primary = TRUE
	`, bandID).Scan(&chatID)
	if err != nil {
		return "", fmt.Errorf("BandMembersJoinWithAccessCode - get primary chat:  %w", err)
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO chat_members (chat_id, user_id)
		VALUES ($1, $2)
		ON CONFLICT (chat_id, user_id) DO NOTHING
	`, chatID, userID)
	if err != nil {
		return "", fmt.Errorf("BandMembersJoinWithAccessCode - insert primary chat member:  %w", err)
	}

	result, err = tx.ExecContext(ctx, `
		UPDATE sessions
		SET band_id = $1
		WHERE token = $2
			AND user_id = $3
			AND expires_at > NOW()
	`, bandID, sessionToken, userID)
	if err != nil {
		return "", fmt.Errorf("BandMembersJoinWithAccessCode - update current band:  %w", err)
	}

	affected, err = result.RowsAffected()
	if err != nil {
		return "", fmt.Errorf("BandMembersJoinWithAccessCode - count updated sessions:  %w", err)
	}
	if affected != 1 {
		return "", errors.New("active session not found")
	}

	if err = tx.Commit(); err != nil {
		return "", fmt.Errorf("BandMembersJoinWithAccessCode - commit transaction:  %w", err)
	}

	return bandID, nil
}

func (s *Store) removeMemberByID(ctx context.Context, memberID, bandID string) error {

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("BandMembersTableRemoveMemberByID - begin transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		DELETE FROM chat_members cm
		USING chats c
		WHERE cm.chat_id = c.chat_id
			AND cm.user_id = $1
			AND c.band_id = $2
	`, memberID, bandID)
	if err != nil {
		return fmt.Errorf("BandMembersTableRemoveMemberByID - remove chat memberships: %w", err)
	}

	result, err := tx.ExecContext(ctx, `
		DELETE FROM band_members
		WHERE user_id = $1
			AND band_id = $2
	`, memberID, bandID)
	if err != nil {
		return fmt.Errorf("BandMembersTableRemoveMemberByID - remove band member: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("BandMembersTableRemoveMemberByID - confirm member removal: %w", err)
	}
	if rowsAffected != 1 {
		return sql.ErrNoRows
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("BandMembersTableRemoveMemberByID - commit transaction: %w", err)
	}

	return nil
}
