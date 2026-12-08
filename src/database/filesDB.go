package database

import (
	"bandplan/src/models"
	"context"
	"database/sql"
	"errors"
)

func BandFilesTableGetFiles(ctx context.Context, bandID string) ([]models.BandFile, error) {
	rows, err := DB.QueryContext(ctx, `
		SELECT file_id, band_id, file_type, file_url
		FROM band_files WHERE band_id = $1`, bandID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []models.BandFile
	for rows.Next() {
		var file models.BandFile
		if err := rows.Scan(&file.FileID, &file.BandID, &file.FileType, &file.FileURL); err != nil {
			return nil, err
		}
		files = append(files, file)
	}
	return files, rows.Err()
}

func BandFilesTableGetFile(ctx context.Context, bandID, fileType string) (models.BandFile, error) {
	var file models.BandFile
	err := DB.QueryRowContext(ctx, `
		SELECT file_id, band_id, file_type, file_url
		FROM band_files WHERE band_id = $1 AND file_type = $2`,
		bandID, fileType).Scan(&file.FileID, &file.BandID, &file.FileType, &file.FileURL)
	return file, err
}

// Return the replaced URL so storage cleanup only removes the previous upload.
func BandFilesTableSaveFile(ctx context.Context, file models.BandFile) (string, error) {
	tx, err := DB.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	// Serialize replacements, including the first upload when no file row exists.
	var bandID string
	if err := tx.QueryRowContext(ctx, `SELECT band_id FROM bands WHERE band_id = $1 FOR UPDATE`,
		file.BandID).Scan(&bandID); err != nil {
		return "", err
	}
	var oldURL string
	err = tx.QueryRowContext(ctx, `SELECT file_url FROM band_files WHERE band_id = $1 AND file_type = $2`,
		file.BandID, file.FileType).Scan(&oldURL)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO band_files (file_id, band_id, file_type, file_url)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (band_id, file_type) DO UPDATE
		SET file_id = EXCLUDED.file_id, file_url = EXCLUDED.file_url, updated_at = CURRENT_TIMESTAMP`,
		file.FileID, file.BandID, file.FileType, file.FileURL)
	if err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return oldURL, nil
}

func BandFilesTableDeleteFile(ctx context.Context, bandID, fileType string) (string, error) {
	var fileURL string
	err := DB.QueryRowContext(ctx, `
		DELETE FROM band_files WHERE band_id = $1 AND file_type = $2 RETURNING file_url`,
		bandID, fileType).Scan(&fileURL)
	return fileURL, err
}
