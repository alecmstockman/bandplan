package database

import (
	"bandplan/internal/models"
	"context"
	"database/sql"
	"fmt"
)

func SongsTableGetAllSongsSummariesByBandID(ctx context.Context, db *sql.DB, bandID string) ([]models.SongSummary, error) {

	query := `
		SELECT
			id,
			song_id,
			band_id,

			title,
			album_title,
			album_id,
			album_slug,
			artist_name,
			artist_id,
			artist_slug,

			artwork_id,
			artwork_path,

			recording_bpm,
			live_bpm,
			original_key,
			live_key,
			length_seconds,
			itunes_track_id
		FROM songs
		WHERE band_id = $1
		ORDER BY title ASC
	`

	rows, err := db.QueryContext(ctx, query, bandID)
	if err != nil {
		return nil, fmt.Errorf("SongsTableGetAllSongsSummariesByBandID - query:  %w", err)
	}
	defer rows.Close()

	var songs []models.SongSummary

	for rows.Next() {
		var song models.SongSummary

		err := rows.Scan(
			&song.ID,
			&song.SongID,
			&song.BandID,

			&song.Title,
			&song.AlbumTitle,
			&song.AlbumID,
			&song.AlbumSlug,
			&song.ArtistName,
			&song.ArtistID,
			&song.ArtistSlug,

			&song.ArtworkID,
			&song.ArtworkPath,

			&song.RecordingBPM,
			&song.LiveBPM,
			&song.OriginalKey,
			&song.LiveKey,
			&song.LengthSeconds,
			&song.ITunesTrackID,
		)
		if err != nil {
			return nil, fmt.Errorf("SongsTableGetAllSongsSummariesByBandID - scan:  %w", err)
		}

		songs = append(songs, song)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("SongsTableGetAllSongsSummariesByBandID - rows:  %w", err)
	}

	return songs, nil
}

func SongsTableGetSongNameAndID(ctx context.Context, db *sql.DB, bandID, userID string) ([]models.Song, error) {
	query := `
		SELECT
			song_id,
			title
		FROM songs
		WHERE band_id = $1
			AND EXISTS (
				SELECT 1
				FROM band_members bm
				WHERE bm.band_id = songs.band_id
					AND bm.user_id = $2
			)
		ORDER BY title
	`

	rows, err := db.QueryContext(ctx, query, bandID, userID)
	if err != nil {
		return nil, fmt.Errorf("SongsTableGetSongNameAndID - query:  %w", err)
	}
	defer rows.Close()

	var songs []models.Song

	for rows.Next() {
		var song models.Song

		err := rows.Scan(
			&song.SongID,
			&song.Title,
		)

		if err != nil {
			return nil, fmt.Errorf("SongsTableGetSongNameAndID - scan:  %w", err)
		}
		songs = append(songs, song)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("SongsTableGetSongNameAndID - rows:  %w", err)
	}

	return songs, nil
}
