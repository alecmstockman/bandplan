package database

import (
	"bandplan/src/models"
	"context"
	"database/sql"
	"fmt"

	"github.com/lib/pq"
)

func SetlistsTableGetSetlistsByBandIDAndUserID(ctx context.Context, bandID string, userID string) ([]models.Setlist, error) {

	query := `
		SELECT
			s.id,
			s.setlist_id,
			s.band_id,
			s.name,
			COALESCE(s.slug, ''),
			s.explicit,
			COALESCE(s.notes, ''),
			COALESCE(s.image_id, ''),
			COALESCE(s.artwork_path, ''),

			ARRAY(
				SELECT si.song_id
				FROM setlist_items si
				WHERE si.setlist_id = s.setlist_id
					AND si.song_id IS NOT NULL
				ORDER BY si.position
			) AS song_ids,

			s.created_at,
			s.created_by,
			s.updated_at,
			s.updated_by
		FROM setlists s
		WHERE s.band_id = $1
		AND EXISTS (
			SELECT 1
			FROM band_members bm
			WHERE bm.band_id = s.band_id
			AND bm.user_id = $2
	)`

	rows, err := DB.QueryContext(ctx, query, bandID, userID)
	if err != nil {
		return nil, fmt.Errorf("SetlistsTableGetSetlistsByBandIDAndUserID - query setlists:  %w", err)
	}
	defer rows.Close()

	setlists := []models.Setlist{}

	for rows.Next() {
		var setlist models.Setlist

		err := rows.Scan(
			&setlist.ID,
			&setlist.SetlistID,
			&setlist.BandID,
			&setlist.Name,
			&setlist.Slug,
			&setlist.Explicit,
			&setlist.Notes,
			&setlist.ArtworkID,
			&setlist.ArtworkPath,
			pq.Array(&setlist.SongIDs),
			&setlist.CreatedAt,
			&setlist.CreatedBy,
			&setlist.UpdatedAt,
			&setlist.UpdatedBy,
		)
		if err != nil {
			return nil, fmt.Errorf("SetlistsTableGetSetlistsByBandIDAndUserID - scan setlist:  %w", err)
		}

		setlists = append(setlists, setlist)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("SetlistsTableGetSetlistsByBandIDAndUserID - iterate setlists:  %w", err)
	}

	return setlists, nil
}

func SetlistsTableGetSetlistSummariesByBandIDAndUserID(bandID string, userID string) ([]models.SetlistSummary, error) {

	query := `
		SELECT 
			s.setlist_id,
			s.name,
			s.slug,
			s.is_primary,

			COUNT(so.song_id) AS song_count,

			COALESCE(
				SUM(
					COALESCE(so.length_seconds, 0) +
					COALESCE(tr.length_seconds, 0) + 
					COALESCE(br.length_seconds, 0) + 
					COALESCE(ss.pause_after_seconds, 0)
				),
				0
			) AS total_length_seconds,

			COALESCE(s.image_id, ''),
			COALESCE(s.artwork_path, ''),
			s.created_at,
			s.created_by,
			s.updated_at,
			s.updated_by

		FROM setlists s

		LEFT JOIN setlist_items ss
			ON s.setlist_id = ss.setlist_id

		LEFT JOIN songs so
			ON ss.song_id = so.song_id
			AND so.band_id = s.band_id

		LEFT JOIN transitions tr
			ON ss.transition_id = tr.transition_id
			AND tr.band_id = s.band_id

		LEFT JOIN breaks br
			ON ss.break_id = br.break_id
			AND br.band_id = s.band_id

		WHERE 
			s.band_id = $1
			AND EXISTS (
				SELECT 1
				FROM band_members bm
				WHERE bm.band_id = s.band_id
					AND bm.user_id = $2
			)

		GROUP BY
			s.setlist_id,
			s.name,
			s.slug,
			s.is_primary,
			s.image_id,
			s.artwork_path,
			s.created_at,
			s.created_by,
			s.updated_at,
			s.updated_by

		ORDER BY
			s.name ASC;
	`

	rows, err := DB.Query(
		query,
		bandID,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("SetlistsTableGetSetlistSummariesByBandIDAndUserID - query setlist summaries:  %w", err)
	}
	defer rows.Close()

	setlists := []models.SetlistSummary{}

	for rows.Next() {
		setlist := models.SetlistSummary{}

		err := rows.Scan(
			&setlist.SetlistID,
			&setlist.Name,
			&setlist.Slug,
			&setlist.IsPrimary,
			&setlist.SongCount,
			&setlist.Length,
			&setlist.ArtworkID,
			&setlist.ArtworkPath,
			&setlist.CreatedAt,
			&setlist.CreatedBy,
			&setlist.UpdatedAt,
			&setlist.UpdatedBy,
		)
		if err != nil {
			return nil, fmt.Errorf("SetlistsTableGetSetlistSummariesByBandIDAndUserID - scan setlist summary:  %w", err)
		}

		setlist.BandID = bandID
		setlists = append(setlists, setlist)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("SetlistsTableGetSetlistSummariesByBandIDAndUserID - iterate setlist summaries:  %w", err)
	}

	return setlists, nil
}

func SetlistsTableCreateSetlist(setlist models.Setlist) error {

	query := `
		INSERT INTO setlists(
			setlist_id,
			band_id,
			name,
			slug,
			explicit,
			notes,
			image_id,
			artwork_path,
			created_by,
			updated_by,
			is_primary
		)
		SELECT
			$1, $2, $3, $4, $5, 
			$6, $7, $8, $9, $10,
			NOT EXISTS (
				SELECT 1
				FROM setlists existing
				WHERE existing.band_id = $2
					AND existing.is_primary = TRUE
			)
		FROM band_members bm
		WHERE bm.band_id = $2
			AND bm.user_id = $9
	`

	result, err := DB.Exec(
		query,
		setlist.SetlistID,
		setlist.BandID,
		setlist.Name,
		setlist.Slug,
		setlist.Explicit,
		setlist.Notes,
		setlist.ArtworkID,
		setlist.ArtworkPath,
		setlist.CreatedBy,
		setlist.UpdatedBy,
	)

	if err != nil {
		return fmt.Errorf("SetlistsTableCreateSetlist - create setlist:  %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("SetlistsTableCreateSetlist - confirm setlist creation:  %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func SetlistsTableUpdateSetlist(setlist models.Setlist, userID string) (bool, error) {
	tx, err := DB.Begin()
	if err != nil {
		return false, fmt.Errorf("SetlistsTableUpdateSetlist - begin transaction: %w", err)
	}
	defer tx.Rollback()

	if setlist.IsPrimary {
		clearPrimaryQuery := `
			UPDATE setlists
			SET is_primary = FALSE
			WHERE band_id = $1
				AND setlist_id <> $2
				AND is_primary = TRUE
				AND EXISTS (
					SELECT 1
					FROM band_members bm
					WHERE bm.band_id = setlists.band_id
						AND bm.user_id = $3
				)
		`
		if _, err := tx.Exec(clearPrimaryQuery, setlist.BandID, setlist.SetlistID, userID); err != nil {
			return false, fmt.Errorf("SetlistsTableUpdateSetlist - clear existing primary: %w", err)
		}
	}

	query := `
		UPDATE setlists
		SET
			name = $1,
			slug = $2,
			explicit = $3,
			notes = $4,
			image_id = $5,
			artwork_path = $6,
			is_primary = $7,
			updated_at = NOW(),
			updated_by = $8
		WHERE setlist_id = $9
			AND band_id = $10
			AND EXISTS (
				SELECT 1
				FROM band_members bm
				WHERE bm.band_id = setlists.band_id
					AND bm.user_id = $11
			)
	`

	result, err := tx.Exec(
		query,
		setlist.Name,
		setlist.Slug,
		setlist.Explicit,
		setlist.Notes,
		setlist.ArtworkID,
		setlist.ArtworkPath,
		setlist.IsPrimary,
		setlist.UpdatedBy,
		setlist.SetlistID,
		setlist.BandID,
		userID,
	)
	if err != nil {
		return false, fmt.Errorf("SetlistsTableUpdateSetlist - update setlist:  %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("SetlistsTableUpdateSetlist - confirm setlist update:  %w", err)
	}
	if rowsAffected != 1 {
		return false, nil
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("SetlistsTableUpdateSetlist - commit transaction: %w", err)
	}

	return true, nil
}

// func SetlistsTableGetSetlistByIDAndUserID(setlistID string, userID, bandID string) (models.Setlist, error) {

// 	setlistQuery := `
// 		SELECT
// 			id,
// 			setlist_id,
// 			band_id,
// 			name,
// 			COALESCE(slug, ''),
// 			explicit,
// 			COALESCE(notes, ''),
// 			COALESCE(image_id, ''),
// 			COALESCE(artwork_path, ''),
// 			created_at,
// 			created_by,
// 			updated_at,
// 			updated_by
// 		FROM setlists
// 		WHERE setlist_id = $1
// 			AND band_id = $2
// 			AND EXISTS (
// 				SELECT 1
// 				FROM band_members bm
// 				WHERE bm.band_id = setlists.band_id
// 					AND bm.user_id = $3)
// 	`

// 	setlist := models.Setlist{}

// 	err := DB.QueryRow(setlistQuery, setlistID, bandID, userID).Scan(
// 		&setlist.ID,
// 		&setlist.SetlistID,
// 		&setlist.BandID,
// 		&setlist.Name,
// 		&setlist.Slug,
// 		&setlist.Explicit,
// 		&setlist.Notes,
// 		&setlist.ArtworkID,
// 		&setlist.ArtworkPath,
// 		&setlist.CreatedAt,
// 		&setlist.CreatedBy,
// 		&setlist.UpdatedAt,
// 		&setlist.UpdatedBy,
// 	)
// 	if err != nil {
// 		return models.Setlist{}, fmt.Errorf("SetlistsTableGetSetlistByIDAndUserID - query setlist:  %w", err)
// 	}

// 	itemQuery := `
// 		SELECT
// 			si.id,
// 			si.setlist_id,
// 			COALESCE(
// 				si.song_id,
// 				si.transition_id,
// 				si.break_id
// 			) AS item_id,
// 			si.item_type,
// 			si.position,
// 			si.pause_after_seconds,
// 			si.created_at,
// 			si.created_by,
// 			si.updated_at,
// 			si.updated_by
// 		FROM setlist_items si
// 		JOIN setlists s
// 			ON s.setlist_id = si.setlist_id
// 			AND s.band_id = $2
// 		JOIN band_members bm
// 			ON bm.band_id = s.band_id
// 			AND bm.user_id = $3
// 		WHERE si.setlist_id = $1
// 		ORDER BY si.position
// 	`

// 	rows, err := DB.Query(itemQuery, setlistID, bandID, userID)
// 	if err != nil {
// 		return models.Setlist{}, fmt.Errorf("SetlistsTableGetSetlistByIDAndUserID - query setlist items:  %w", err)
// 	}
// 	defer rows.Close()

// 	for rows.Next() {
// 		item := models.SetlistItem{}

// 		err := rows.Scan(
// 			&item.ID,
// 			&item.SetlistID,
// 			&item.ItemID,
// 			&item.ItemType,
// 			&item.Position,
// 			&item.PauseAfterSeconds,
// 			&item.CreatedAt,
// 			&item.CreatedBy,
// 			&item.UpdatedAt,
// 			&item.UpdatedBy,
// 		)
// 		if err != nil {
// 			return models.Setlist{}, fmt.Errorf("SetlistsTableGetSetlistByIDAndUserID - scan setlist item:  %w", err)
// 		}

// 		switch item.ItemType {

// 		case models.SetlistItemSong:
// 			songQuery := `
// 				SELECT
// 					id,
// 					song_id,
// 					band_id,
// 					title,
// 					title_slug,
// 					album_title,
// 					album_id,
// 					album_slug,
// 					artist_name,
// 					artist_id,
// 					artist_slug,
// 					artwork_id,
// 					artwork_path,
// 					release_date,
// 					genre,
// 					recording_bpm,
// 					live_bpm,
// 					time_signature,
// 					original_key,
// 					live_key,
// 					tuning,
// 					capo,
// 					length_seconds,
// 					status,
// 					explicit,
// 					is_cover,
// 					chords,
// 					chart_link,
// 					spotify_link,
// 					apple_music_link,
// 					youtube_link,
// 					amazon_music_link,
// 					pandora_link,
// 					deezer_link,
// 					tidal_link,
// 					other_link,
// 					lyrics,
// 					description,
// 					notes,
// 					created_at,
// 					created_by,
// 					updated_at,
// 					updated_by,
// 					itunes_track_id
// 				FROM songs
// 				WHERE song_id = $1
// 					AND band_id = $2
// 			`

// 			song := models.Song{}

// 			err := DB.QueryRow(songQuery, item.ItemID, bandID).Scan(
// 				&song.ID,
// 				&song.SongID,
// 				&song.BandID,
// 				&song.Title,
// 				&song.TitleSlug,
// 				&song.AlbumTitle,
// 				&song.AlbumID,
// 				&song.AlbumSlug,
// 				&song.ArtistName,
// 				&song.ArtistID,
// 				&song.ArtistSlug,
// 				&song.ArtworkID,
// 				&song.ArtworkPath,
// 				&song.ReleaseDate,
// 				&song.Genre,
// 				&song.RecordingBPM,
// 				&song.LiveBPM,
// 				&song.TimeSignature,
// 				&song.OriginalKey,
// 				&song.LiveKey,
// 				&song.Tuning,
// 				&song.Capo,
// 				&song.LengthSeconds,
// 				&song.Status,
// 				&song.Explicit,
// 				&song.IsCover,
// 				&song.Chords,
// 				&song.ChartLink,
// 				&song.SpotifyLink,
// 				&song.AppleMusicLink,
// 				&song.YouTubeLink,
// 				&song.AmazonMusicLink,
// 				&song.PandoraLink,
// 				&song.DeezerLink,
// 				&song.TidalLink,
// 				&song.OtherLink,
// 				&song.Lyrics,
// 				&song.Description,
// 				&song.Notes,
// 				&song.CreatedAt,
// 				&song.CreatedBy,
// 				&song.UpdatedAt,
// 				&song.UpdatedBy,
// 				&song.ITunesTrackID,
// 			)
// 			if err != nil {
// 				return models.Setlist{}, fmt.Errorf("SetlistsTableGetSetlistByIDAndUserID - query song:  %w", err)
// 			}

// 			item.Song = &song

// 		case models.SetlistItemTransition:
// 			transitionQuery := `
// 				SELECT
// 					id,
// 					transition_id,
// 					band_id,
// 					title,
// 					title_slug,
// 					length_seconds,
// 					bpm,
// 					time_signature,
// 					musical_key,
// 					tuning,
// 					capo,
// 					explicit,
// 					chords,
// 					chart_link,
// 					lyrics,
// 					notes,
// 					link_one,
// 					link_two,
// 					link_three,
// 					created_at,
// 					created_by,
// 					updated_at,
// 					updated_by

// 				FROM transitions
// 				WHERE transition_id = $1
// 					AND band_id = $2
// 			`
// 			transition := models.Transition{}

// 			err := DB.QueryRow(transitionQuery, item.ItemID, bandID).Scan(
// 				&transition.ID,
// 				&transition.TransitionID,
// 				&transition.BandID,
// 				&transition.Title,
// 				&transition.Slug,
// 				&transition.LengthSeconds,
// 				&transition.BPM,
// 				&transition.TimeSignature,
// 				&transition.Key,
// 				&transition.Tuning,
// 				&transition.Capo,
// 				&transition.Explicit,
// 				&transition.Chords,
// 				&transition.ChartLink,
// 				&transition.Lyrics,
// 				&transition.Notes,
// 				&transition.LinkOne,
// 				&transition.LinkTwo,
// 				&transition.LinkThree,
// 				&transition.CreatedAt,
// 				&transition.CreatedBy,
// 				&transition.UpdatedAt,
// 				&transition.UpdatedBy,
// 			)
// 			if err != nil {
// 				return models.Setlist{}, fmt.Errorf("SetlistsTableGetSetlistByIDAndUserID - query transition:  %w", err)
// 			}

// 			item.Transition = &transition

// 		case models.SetlistItemBreak:
// 			breakQuery := `
// 				SELECT
// 					id,
// 					break_id,
// 					band_id,
// 					title,
// 					title_slug,
// 					notes,
// 					length_seconds,
// 					link_one,
// 					link_two,
// 					created_at,
// 					created_by,
// 					updated_at,
// 					updated_by

// 				FROM breaks
// 				WHERE break_id = $1
// 					AND band_id = $2
// 			`
// 			breakItem := models.Break{}
// 			err := DB.QueryRow(breakQuery, item.ItemID, bandID).Scan(
// 				&breakItem.ID,
// 				&breakItem.BreakID,
// 				&breakItem.BandID,
// 				&breakItem.Title,
// 				&breakItem.Slug,
// 				&breakItem.Notes,
// 				&breakItem.LengthSeconds,
// 				&breakItem.LinkOne,
// 				&breakItem.LinkTwo,
// 				&breakItem.CreatedAt,
// 				&breakItem.CreatedBy,
// 				&breakItem.UpdatedAt,
// 				&breakItem.UpdatedBy,
// 			)
// 			if err != nil {
// 				return models.Setlist{}, fmt.Errorf("SetlistsTableGetSetlistByIDAndUserID - query break:  %w", err)
// 			}

// 			item.Break = &breakItem
// 		default:
// 			return models.Setlist{}, fmt.Errorf(
// 				"unknown setlist item type: %s",
// 				item.ItemType,
// 			)
// 		}

// 		setlist.Items = append(setlist.Items, item)
// 	}

// 	if err := rows.Err(); err != nil {
// 		return models.Setlist{}, fmt.Errorf("SetlistsTableGetSetlistByIDAndUserID - iterate setlist items:  %w", err)
// 	}

// 	return setlist, nil
// }

func SetlistsTableGetSetlistByIDAndUserID(ctx context.Context, setlistID string, userID, bandID string) (models.Setlist, error) {

	setlistQuery := `
		SELECT
			id,
			setlist_id,
			band_id,
			name,
			COALESCE(slug, ''),
			explicit,
			COALESCE(notes, ''),
			COALESCE(image_id, ''),
			COALESCE(artwork_path, ''),
			is_primary,
			created_at,
			created_by,
			updated_at,
			updated_by
		FROM setlists
		WHERE setlist_id = $1
			AND band_id = $2
			AND EXISTS (
				SELECT 1
				FROM band_members bm
				WHERE bm.band_id = setlists.band_id
					AND bm.user_id = $3)
	`

	setlist := models.Setlist{}

	err := DB.QueryRowContext(ctx, setlistQuery, setlistID, bandID, userID).Scan(
		&setlist.ID,
		&setlist.SetlistID,
		&setlist.BandID,
		&setlist.Name,
		&setlist.Slug,
		&setlist.Explicit,
		&setlist.Notes,
		&setlist.ArtworkID,
		&setlist.ArtworkPath,
		&setlist.IsPrimary,
		&setlist.CreatedAt,
		&setlist.CreatedBy,
		&setlist.UpdatedAt,
		&setlist.UpdatedBy,
	)
	if err != nil {
		return models.Setlist{}, fmt.Errorf("SetlistsTableGetSetlistByIDAndUserID - query setlist:  %w", err)
	}

	itemQuery := `
		SELECT
			si.id,
			si.setlist_id,
			COALESCE(
				si.song_id,
				si.transition_id,
				si.break_id
			) AS item_id,
			si.item_type,
			si.position,
			si.pause_after_seconds,
			si.created_at,
			si.created_by,
			si.updated_at,
			si.updated_by,
			COALESCE(so.song_id, t.transition_id, b.break_id, '') AS joined_item_id,
			COALESCE(so.title, t.title, b.title, '') AS item_title,
			COALESCE(so.length_seconds, t.length_seconds, b.length_seconds, 0) AS length_seconds,
			COALESCE(so.artwork_path, '') AS artwork_path,
			COALESCE(so.live_bpm, t.bpm, 0) AS bpm,
			COALESCE(so.live_key, t.musical_key, '') AS musical_key,
			COALESCE(so.tuning, t.tuning, '') AS tuning

		FROM setlist_items si

		JOIN setlists s
			ON s.setlist_id = si.setlist_id
			AND s.band_id = $2

		JOIN band_members bm
			ON bm.band_id = s.band_id
			AND bm.user_id = $3

		LEFT JOIN songs so
			ON so.song_id = si.song_id
			AND so.band_id = s.band_id

		LEFT JOIN transitions t
			ON t.transition_id = si.transition_id
			AND t.band_id = s.band_id

		LEFT JOIN breaks b
			ON b.break_id = si.break_id
			AND b.band_id = s.band_id

		WHERE si.setlist_id = $1
		ORDER BY si.position
	`

	rows, err := DB.QueryContext(ctx, itemQuery, setlistID, bandID, userID)
	if err != nil {
		return models.Setlist{}, fmt.Errorf("SetlistsTableGetSetlistByIDAndUserID - query setlist items:  %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		item := models.SetlistItem{}
		var joinedItemID string
		var title string
		var lengthSeconds int
		var artworkPath string
		var bpm int
		var musicalKey string
		var tuning string

		err := rows.Scan(
			&item.ID,
			&item.SetlistID,
			&item.ItemID,
			&item.ItemType,
			&item.Position,
			&item.PauseAfterSeconds,
			&item.CreatedAt,
			&item.CreatedBy,
			&item.UpdatedAt,
			&item.UpdatedBy,
			&joinedItemID,
			&title,
			&lengthSeconds,
			&artworkPath,
			&bpm,
			&musicalKey,
			&tuning,
		)
		if err != nil {
			return models.Setlist{}, fmt.Errorf("SetlistsTableGetSetlistByIDAndUserID - scan setlist item:  %w", err)
		}

		if joinedItemID == "" {
			return models.Setlist{}, fmt.Errorf(
				"SetlistsTableGetSetlistByIDAndUserID - %s item %s does not belong to band %s",
				item.ItemType,
				item.ItemID,
				bandID,
			)
		}

		switch item.ItemType {
		case models.SetlistItemSong:
			setlist.SongIDs = append(setlist.SongIDs, item.ItemID)
			item.Song = &models.Song{
				SongID:        item.ItemID,
				BandID:        bandID,
				Title:         title,
				ArtworkPath:   artworkPath,
				LiveBPM:       bpm,
				LiveKey:       musicalKey,
				Tuning:        tuning,
				LengthSeconds: lengthSeconds,
			}

		case models.SetlistItemTransition:
			item.Transition = &models.Transition{
				TransitionID:  item.ItemID,
				BandID:        bandID,
				Title:         title,
				LengthSeconds: lengthSeconds,
				BPM:           bpm,
				Key:           musicalKey,
				Tuning:        tuning,
			}

		case models.SetlistItemBreak:
			item.Break = &models.Break{
				BreakID:       item.ItemID,
				BandID:        bandID,
				Title:         title,
				LengthSeconds: lengthSeconds,
			}

		default:
			return models.Setlist{}, fmt.Errorf(
				"SetlistsTableGetSetlistByIDAndUserID - unknown setlist item type: %s",
				item.ItemType,
			)
		}

		setlist.Items = append(setlist.Items, item)
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return models.Setlist{}, fmt.Errorf("SetlistsTableGetSetlistByIDAndUserID - iterate setlist items:  %w", err)
	}
	if err := rows.Close(); err != nil {
		return models.Setlist{}, fmt.Errorf("SetlistsTableGetSetlistByIDAndUserID - close setlist items:  %w", err)
	}

	return setlist, nil
}

func SetlistsTableGetPrimarySetlistByIDAndUserID(userID, bandID string) (models.Setlist, error) {

	setlistQuery := `
		SELECT
			id,
			setlist_id,
			band_id,
			name,
			COALESCE(slug, ''),
			explicit,
			COALESCE(notes, ''),
			COALESCE(image_id, ''),
			COALESCE(artwork_path, ''),
			created_at,
			created_by,
			updated_at,
			updated_by
		FROM setlists
		WHERE band_id = $1
			AND is_primary = TRUE
			AND EXISTS (
				SELECT 1
				FROM band_members bm
				WHERE bm.band_id = setlists.band_id
					AND bm.user_id = $2)
		LIMIT 1
	`

	setlist := models.Setlist{}

	err := DB.QueryRow(setlistQuery, bandID, userID).Scan(
		&setlist.ID,
		&setlist.SetlistID,
		&setlist.BandID,
		&setlist.Name,
		&setlist.Slug,
		&setlist.Explicit,
		&setlist.Notes,
		&setlist.ArtworkID,
		&setlist.ArtworkPath,
		&setlist.CreatedAt,
		&setlist.CreatedBy,
		&setlist.UpdatedAt,
		&setlist.UpdatedBy,
	)
	if err != nil {
		return models.Setlist{}, fmt.Errorf("SetlistsTableGetPrimarySetlistByIDAndUserID - query primary setlist:  %w", err)
	}

	itemQuery := `
		SELECT
			si.id,
			si.setlist_id,
			COALESCE(
				si.song_id,
				si.transition_id,
				si.break_id
			) AS item_id,
			si.item_type,
			si.position,
			si.pause_after_seconds,
			si.created_at,
			si.created_by,
			si.updated_at,
			si.updated_by
		FROM setlist_items si
		JOIN setlists s
			ON s.setlist_id = si.setlist_id
			AND s.band_id = $2
		JOIN band_members bm
			ON bm.band_id = s.band_id
			AND bm.user_id = $3
		WHERE si.setlist_id = $1
		ORDER BY si.position
	`

	rows, err := DB.Query(itemQuery, setlist.SetlistID, bandID, userID)
	if err != nil {
		return models.Setlist{}, fmt.Errorf("SetlistsTableGetSetlistByIDAndUserID - query setlist items:  %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		item := models.SetlistItem{}

		err := rows.Scan(
			&item.ID,
			&item.SetlistID,
			&item.ItemID,
			&item.ItemType,
			&item.Position,
			&item.PauseAfterSeconds,
			&item.CreatedAt,
			&item.CreatedBy,
			&item.UpdatedAt,
			&item.UpdatedBy,
		)
		if err != nil {
			return models.Setlist{}, fmt.Errorf("SetlistsTableGetSetlistByIDAndUserID - scan setlist item:  %w", err)
		}

		switch item.ItemType {

		case models.SetlistItemSong:
			songQuery := `
				SELECT
					id,
					song_id,
					band_id,
					title,
					title_slug,
					album_title,
					album_id,
					album_slug,
					artist_name,
					artist_id,
					artist_slug,
					artwork_id,
					artwork_path,
					release_date,
					genre,
					recording_bpm,
					live_bpm,
					time_signature,
					original_key,
					live_key,
					tuning,
					capo,
					length_seconds,
					status,
					explicit,
					is_cover,
					chords,
					COALESCE(chart_link, ''),
					spotify_link,
					apple_music_link,
					youtube_link,
					amazon_music_link,
					pandora_link,
					deezer_link,
					tidal_link,
					other_link,
					lyrics,
					description,
					notes,
					created_at,
					created_by,
					updated_at,
					updated_by,
					itunes_track_id
				FROM songs
				WHERE song_id = $1
					AND band_id = $2
			`

			song := models.Song{}

			err := DB.QueryRow(songQuery, item.ItemID, bandID).Scan(
				&song.ID,
				&song.SongID,
				&song.BandID,
				&song.Title,
				&song.TitleSlug,
				&song.AlbumTitle,
				&song.AlbumID,
				&song.AlbumSlug,
				&song.ArtistName,
				&song.ArtistID,
				&song.ArtistSlug,
				&song.ArtworkID,
				&song.ArtworkPath,
				&song.ReleaseDate,
				&song.Genre,
				&song.RecordingBPM,
				&song.LiveBPM,
				&song.TimeSignature,
				&song.OriginalKey,
				&song.LiveKey,
				&song.Tuning,
				&song.Capo,
				&song.LengthSeconds,
				&song.Status,
				&song.Explicit,
				&song.IsCover,
				&song.Chords,
				&song.ChartLink,
				&song.SpotifyLink,
				&song.AppleMusicLink,
				&song.YouTubeLink,
				&song.AmazonMusicLink,
				&song.PandoraLink,
				&song.DeezerLink,
				&song.TidalLink,
				&song.OtherLink,
				&song.Lyrics,
				&song.Description,
				&song.Notes,
				&song.CreatedAt,
				&song.CreatedBy,
				&song.UpdatedAt,
				&song.UpdatedBy,
				&song.ITunesTrackID,
			)
			if err != nil {
				return models.Setlist{}, fmt.Errorf("SetlistsTableGetSetlistByIDAndUserID - query song:  %w", err)
			}

			item.Song = &song

		case models.SetlistItemTransition:
			transitionQuery := `
				SELECT
					id,
					transition_id,
					band_id,
					title,
					title_slug,
					length_seconds,
					bpm,
					time_signature,
					musical_key,
					tuning,
					capo,
					explicit,
					chords,
					chart_link,
					lyrics,
					notes,
					link_one,
					link_two,
					link_three,
					created_at,
					created_by,
					updated_at,
					updated_by

				FROM transitions
				WHERE transition_id = $1
					AND band_id = $2
			`
			transition := models.Transition{}

			err := DB.QueryRow(transitionQuery, item.ItemID, bandID).Scan(
				&transition.ID,
				&transition.TransitionID,
				&transition.BandID,
				&transition.Title,
				&transition.Slug,
				&transition.LengthSeconds,
				&transition.BPM,
				&transition.TimeSignature,
				&transition.Key,
				&transition.Tuning,
				&transition.Capo,
				&transition.Explicit,
				&transition.Chords,
				&transition.ChartLink,
				&transition.Lyrics,
				&transition.Notes,
				&transition.LinkOne,
				&transition.LinkTwo,
				&transition.LinkThree,
				&transition.CreatedAt,
				&transition.CreatedBy,
				&transition.UpdatedAt,
				&transition.UpdatedBy,
			)
			if err != nil {
				return models.Setlist{}, fmt.Errorf("SetlistsTableGetSetlistByIDAndUserID - query transition:  %w", err)
			}

			item.Transition = &transition

		case models.SetlistItemBreak:
			breakQuery := `
				SELECT
					id,
					break_id,
					band_id,
					title,
					title_slug,
					notes,
					length_seconds,
					link_one,
					link_two,
					created_at,
					created_by,
					updated_at,
					updated_by

				FROM breaks
				WHERE break_id = $1
					AND band_id = $2
			`
			breakItem := models.Break{}
			err := DB.QueryRow(breakQuery, item.ItemID, bandID).Scan(
				&breakItem.ID,
				&breakItem.BreakID,
				&breakItem.BandID,
				&breakItem.Title,
				&breakItem.Slug,
				&breakItem.Notes,
				&breakItem.LengthSeconds,
				&breakItem.LinkOne,
				&breakItem.LinkTwo,
				&breakItem.CreatedAt,
				&breakItem.CreatedBy,
				&breakItem.UpdatedAt,
				&breakItem.UpdatedBy,
			)
			if err != nil {
				return models.Setlist{}, fmt.Errorf("SetlistsTableGetSetlistByIDAndUserID - query break:  %w", err)
			}

			item.Break = &breakItem
		default:
			return models.Setlist{}, fmt.Errorf(
				"unknown setlist item type: %s",
				item.ItemType,
			)
		}

		setlist.Items = append(setlist.Items, item)
	}

	if err := rows.Err(); err != nil {
		return models.Setlist{}, fmt.Errorf("SetlistsTableGetSetlistByIDAndUserID - iterate setlist items:  %w", err)
	}

	return setlist, nil
}

func SetlistsTableDeleteSetlist(setlistID, bandID, userID string) error {

	query := `
		DELETE FROM setlists
		WHERE setlist_id = $1
			AND band_id = $2
			AND EXISTS (
				SELECT 1
				FROM band_members bm
				WHERE bm.band_id = setlists.band_id
					AND bm.user_id = $3
			)
	`

	result, err := DB.Exec(query, setlistID, bandID, userID)
	if err != nil {
		return fmt.Errorf("SetlistsTableDeleteSetlist - delete setlist:  %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("SetlistsTableDeleteSetlist - confirm setlist deletion:  %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func SetlistsTableUpdateNotes(setlistID, newNotes, bandID, userID string) error {

	query := `
		UPDATE setlists
		SET
			notes = $1,
			updated_at = CURRENT_TIMESTAMP,
			updated_by = $4
		WHERE setlist_id = $2
			AND band_id = $3
			AND EXISTS (
				SELECT 1
				FROM band_members bm
				WHERE bm.band_id = setlists.band_id
					AND bm.user_id = $4
			)
	`

	result, err := DB.Exec(query, newNotes, setlistID, bandID, userID)
	if err != nil {
		return fmt.Errorf("SetlistsTableUpdateNotes - update setlist notes:  %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("SetlistsTableUpdateNotes - confirm setlist notes update:  %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func SetlistsTableSearchSetlistByBandIDAndUserID(bandID string, userID string, query string) ([]models.Setlist, error) {

	rows, err := DB.Query(`
		SELECT
			s.id,
			s.setlist_id,
			s.band_id,
			s.name,
			COALESCE(s.notes, ''),
			COALESCE(s.artwork_path, ''),
			COALESCE(s.slug, ''),
			s.explicit,
			s.created_at,
			s.created_by,
			s.updated_at,
			s.updated_by
		FROM setlists s
		WHERE s.band_id = $1
			AND EXISTS (
				SELECT 1
				FROM band_members bm
				WHERE bm.band_id = s.band_id
					AND bm.user_id = $2
			)
			AND (
				$3 = ''
				OR s.name ILIKE '%' || $3 || '%'
				OR s.notes ILIKE '%' || $3 || '%'
			)
		ORDER BY s.name ASC
	`, bandID, userID, query)

	if err != nil {
		return nil, fmt.Errorf("SetlistsTableSearchSetlistByBandIDAndUserID - query setlists:  %w", err)
	}
	defer rows.Close()

	var setlists []models.Setlist

	for rows.Next() {
		var setlist models.Setlist

		err := rows.Scan(
			&setlist.ID,
			&setlist.SetlistID,
			&setlist.BandID,
			&setlist.Name,
			&setlist.Notes,
			&setlist.ArtworkPath,
			&setlist.Slug,
			&setlist.Explicit,
			&setlist.CreatedAt,
			&setlist.CreatedBy,
			&setlist.UpdatedAt,
			&setlist.UpdatedBy,
		)
		if err != nil {
			return nil, fmt.Errorf("SetlistsTableSearchSetlistByBandIDAndUserID - scan setlist:  %w", err)
		}
		setlists = append(setlists, setlist)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("SetlistsTableSearchSetlistByBandIDAndUserID - iterate setlists:  %w", err)
	}

	return setlists, nil
}

func SetlistsTableGetSetlistNamesAndIDs(bandID, userID string) ([]models.Setlist, error) {

	query := `
		SELECT
			setlist_id,
			name
		FROM setlists
		WHERE band_id = $1
			AND EXISTS (
				SELECT 1
				FROM band_members bm
				WHERE bm.band_id = setlists.band_id
					AND bm.user_id = $2
			)
		ORDER BY name
	`
	rows, err := DB.Query(query, bandID, userID)
	if err != nil {
		return []models.Setlist{}, fmt.Errorf("SetlistsTableGetSetlistNamesAndIDs - query setlists:  %w", err)
	}

	defer rows.Close()

	var setlists []models.Setlist

	for rows.Next() {

		var setlist models.Setlist

		err = rows.Scan(
			&setlist.SetlistID,
			&setlist.Name,
		)
		if err != nil {
			return []models.Setlist{}, fmt.Errorf("SetlistsTableGetSetlistNamesAndIDs - scan setlist:  %w", err)
		}
		setlists = append(setlists, setlist)
	}

	return setlists, nil
}

func SetlistsTableSetlistBelongsToBandAndUser(setlistID, bandID, userID string) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM setlists s
			JOIN band_members bm
				ON bm.band_id = s.band_id
				AND bm.user_id = $3
			WHERE s.setlist_id = $1
				AND s.band_id = $2
		)
	`

	var exists bool
	if err := DB.QueryRow(query, setlistID, bandID, userID).Scan(&exists); err != nil {
		return false, fmt.Errorf("SetlistsTableSetlistBelongsToBandAndUser - validate setlist:  %w", err)
	}

	return exists, nil
}
