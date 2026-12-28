package database

import (
	"bandplan/internal/models"
	"context"
	"database/sql"
	"fmt"
)

func BandsTableGetBandByBandID(ctx context.Context, db *sql.DB, bandID string) (models.Band, error) {

	query := `
	SELECT
		id,
		band_id,
		name,
		slug,
		COALESCE(email_address, ''),
		created_at,
		created_by,
		updated_at,
		updated_by
	FROM bands
	WHERE band_id = $1
	LIMIT 1
	`
	var band models.Band

	err := db.QueryRowContext(ctx, query, bandID).Scan(
		&band.ID,
		&band.BandID,
		&band.Name,
		&band.Slug,
		&band.EmailAddress,
		&band.CreatedAt,
		&band.CreatedBy,
		&band.UpdatedAt,
		&band.UpdatedBy,
	)

	if err != nil {
		return models.Band{}, fmt.Errorf("BandsTableGetBandByBandID - get band by band id:  %w", err)
	}

	return band, nil
}
