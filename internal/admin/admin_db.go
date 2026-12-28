package admin

import (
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

func (s *Store) updatePermissions(ctx context.Context, member models.UserPermissions, updatedBy string) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE band_members
		SET
			is_admin = $1,
			edit_band = $2,
			manage_members = $3,
			create_songs = $4,
			edit_songs = $5,
			delete_songs = $6,
			create_setlists = $7,
			edit_setlists = $8,
			delete_setlists = $9,
			create_events = $10,
			edit_events = $11,
			delete_events = $12,
			create_todos = $13,
			edit_todos = $14,
			delete_todos = $15,
			updated_by = $16,
			updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $17
			AND band_id = $18
	`,
		member.IsAdmin,
		member.EditBand,
		member.ManageMembers,
		member.CreateSongs,
		member.EditSongs,
		member.DeleteSongs,
		member.CreateSetlists,
		member.EditSetlists,
		member.DeleteSetlists,
		member.CreateEvents,
		member.EditEvents,
		member.DeleteEvents,
		member.CreateTodos,
		member.EditTodos,
		member.DeleteTodos,
		updatedBy,
		member.UserID,
		member.BandID,
	)
	if err != nil {
		return fmt.Errorf("BandMembersTableUpdatePermissions - update permissions: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("BandMembersTableUpdatePermissions - count updated members: %w", err)
	}
	if rowsAffected != 1 {
		return sql.ErrNoRows
	}

	return nil
}
