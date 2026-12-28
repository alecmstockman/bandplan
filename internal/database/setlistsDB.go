package database

import (
	"bandplan/internal/models"
	"context"
	"database/sql"
	"fmt"
)

func SetlistsTableGetSetlistByIDAndUserID(ctx context.Context, db *sql.DB, setlistID string, bandID, userID string) (models.Setlist, error) {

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

	err := db.QueryRowContext(ctx, setlistQuery, setlistID, bandID, userID).Scan(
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

	rows, err := db.QueryContext(ctx, itemQuery, setlistID, bandID, userID)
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

func SetlistsTableGetSetlistNamesAndIDs(ctx context.Context, db *sql.DB, bandID, userID string) ([]models.Setlist, error) {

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
	rows, err := db.QueryContext(ctx, query, bandID, userID)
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
	if err := rows.Err(); err != nil {
		return []models.Setlist{}, fmt.Errorf("SetlistsTableGetSetlistNamesAndIDs - iterate setlists: %w", err)
	}

	return setlists, nil
}
