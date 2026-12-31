package database

import (
	"bandplan/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var ErrAccessCodeExpired = errors.New("access code expired")

const InsertBandMemberWithFullPermissions = `
	INSERT INTO band_members (
		band_id,
		user_id,
		is_admin,
		edit_band,
		manage_members,
		create_songs,
		edit_songs,
		delete_songs,
		create_setlists,
		edit_setlists,
		delete_setlists,
		create_events,
		edit_events,
		delete_events,
		create_todos,
		edit_todos,
		delete_todos,
		updated_by
	) VALUES (
		$1, $2,
		$3, TRUE, TRUE,
		TRUE, TRUE, TRUE,
		TRUE, TRUE, TRUE,
		TRUE, TRUE, TRUE,
		TRUE, TRUE, TRUE,
		$4
	)
`

const InsertBandMemberWithBasicPermissions = `
	INSERT INTO band_members (
		band_id, user_id,
		create_songs, edit_songs,
		create_setlists, edit_setlists,
		create_events, edit_events,
		create_todos, edit_todos
	) VALUES ($1, $2, TRUE, TRUE, TRUE, TRUE, TRUE, TRUE, TRUE, TRUE)
	ON CONFLICT (band_id, user_id) DO NOTHING
`

func BandMembersGetMembersByBandID(ctx context.Context, db *sql.DB, bandID string) ([]models.User, error) {

	query := `
	SELECT
		u.id,
		u.user_id,
		u.name,
		u.display_name,
		u.email,
		u.slug,
		b.is_admin,
		COALESCE(u.profile_image_id, ''),
		COALESCE(u.profile_image_path, ''),
		COALESCE(u.timezone, ''),
		u.is_email_verified,
		u.last_login,
		u.created_at,
		u.updated_at

		FROM band_members b
		JOIN users u
			ON u.user_id = b.user_id
		WHERE b.band_id = $1
	`

	rows, err := db.QueryContext(ctx, query, bandID)
	if err != nil {
		return nil, fmt.Errorf("BandMembersGetMembersByBandID - query band members:  %w", err)
	}
	defer rows.Close()

	var users []models.User

	for rows.Next() {
		var user models.User

		err := rows.Scan(
			&user.ID,
			&user.UserID,
			&user.Name,
			&user.DisplayName,
			&user.Email,
			&user.Slug,
			&user.IsAdmin,
			&user.ProfileImageID,
			&user.ProfileImagePath,
			&user.TimeZone,
			&user.IsEmailVerified,
			&user.LastLogin,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return []models.User{}, fmt.Errorf("BandMembersGetMembersByBandID - scan band member:  %w", err)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("BandMembersGetMembersByBandID - iterate band members:  %w", err)
	}
	return users, nil
}

func BandMembersGetMemberNameAndID(ctx context.Context, db *sql.DB, bandID, userID string) ([]models.User, error) {
	query := `
		SELECT
			u.user_id,
			u.display_name
		FROM band_members bm
		JOIN users u
			ON u.user_id = bm.user_id
		WHERE bm.band_id = $1
			AND EXISTS (
				SELECT 1
				FROM band_members requester
				WHERE requester.band_id = bm.band_id
					AND requester.user_id = $2
			)
		ORDER BY u.display_name
	`

	rows, err := db.QueryContext(ctx, query, bandID, userID)
	if err != nil {
		return nil, fmt.Errorf("BandMembersGetMemberNameAndID - query band member names and ids:  %w", err)
	}
	defer rows.Close()

	var members []models.User
	for rows.Next() {
		var member models.User
		if err := rows.Scan(&member.UserID, &member.DisplayName); err != nil {
			return nil, fmt.Errorf("BandMembersGetMemberNameAndID - scan band member name and id:  %w", err)
		}
		members = append(members, member)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("BandMembersGetMemberNameAndID - iterate band member names and ids:  %w", err)
	}

	return members, nil
}

func BandMembersTableGetMemberByID(ctx context.Context, db *sql.DB, bandID, userID string) (models.UserPermissions, error) {
	query := `
		SELECT
			bm.id,
			bm.user_id,
			bm.band_id,
			u.display_name,
			u.first_name,
			COALESCE(u.last_name, ''),
			u.email,
			COALESCE(u.profile_image_path, ''),
			bm.is_admin,
			bm.edit_band,
			bm.manage_members,
			bm.create_songs,
			bm.edit_songs,
			bm.delete_songs,
			bm.create_setlists,
			bm.edit_setlists,
			bm.delete_setlists,
			bm.create_events,
			bm.edit_events,
			bm.delete_events,
			bm.create_todos,
			bm.edit_todos,
			bm.delete_todos,
			bm.created_at,
			bm.updated_at,
			COALESCE(bm.updated_by, '')
		FROM band_members bm
		JOIN users u
			ON u.user_id = bm.user_id
		WHERE bm.user_id = $1
			AND bm.band_id = $2
	`

	var member models.UserPermissions
	err := db.QueryRowContext(ctx, query, userID, bandID).Scan(
		&member.ID,
		&member.UserID,
		&member.BandID,
		&member.DisplayName,
		&member.FirstName,
		&member.LastName,
		&member.Email,
		&member.ProfileImagePath,
		&member.IsAdmin,
		&member.EditBand,
		&member.ManageMembers,
		&member.CreateSongs,
		&member.EditSongs,
		&member.DeleteSongs,
		&member.CreateSetlists,
		&member.EditSetlists,
		&member.DeleteSetlists,
		&member.CreateEvents,
		&member.EditEvents,
		&member.DeleteEvents,
		&member.CreateTodos,
		&member.EditTodos,
		&member.DeleteTodos,
		&member.CreatedAt,
		&member.UpdatedAt,
		&member.UpdatedBy,
	)
	if err != nil {
		return models.UserPermissions{}, fmt.Errorf("BandMembersTableGetMemberByID - get band member: %w", err)
	}

	return member, nil
}
