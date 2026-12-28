package database

import (
	"bandplan/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var ErrTodoListNotFound = errors.New("todo list not found")

func TodoListsTableGetListByIDWithDB(ctx context.Context, db *sql.DB, listID, bandID, userID string) (models.ToDoList, error) {

	query := `
			SELECT
				id,
				todo_list_id,
				user_id,
				band_id,
				name,
				description,
				is_primary,
				song_id,
				setlist_id,
				event_id,
				assigned_to,
				due_date,
				due_time,
				due_timezone,
				is_complete,
				completed_at,
				completed_by,
				created_at,
				created_by,
				updated_at,
				COALESCE(updated_by, ''),
				(
					SELECT COUNT(*)
					FROM todo_items ti
					WHERE ti.todo_list_id = todo_lists.todo_list_id
						AND ti.is_complete = FALSE
				)
			FROM todo_lists
			WHERE todo_list_id = $1
				AND (
					user_id = $2
					OR band_id = $3
				)
		`

	var todoList models.ToDoList
	var isPrimary bool

	err := db.QueryRowContext(
		ctx,
		query,
		listID,
		userID,
		bandID,
	).Scan(
		&todoList.ID,
		&todoList.ToDoListID,
		&todoList.UserID,
		&todoList.BandID,
		&todoList.Name,
		&todoList.Description,
		&isPrimary,
		&todoList.SongID,
		&todoList.SetlistID,
		&todoList.EventID,
		&todoList.AssignedTo,
		&todoList.DueDate,
		&todoList.DueTime,
		&todoList.DueTimezone,
		&todoList.IsComplete,
		&todoList.CompletedAt,
		&todoList.CompletedBy,
		&todoList.CreatedAt,
		&todoList.CreatedBy,
		&todoList.UpdatedAt,
		&todoList.UpdatedBy,
		&todoList.IncompleteCount,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return models.ToDoList{}, ErrTodoListNotFound
	}
	if err != nil {
		return models.ToDoList{}, fmt.Errorf("TodoListsTableGetListByID - scan:  %w", err)
	}
	todoList.IsPrimaryUser = isPrimary && todoList.UserID != nil
	todoList.IsPrimaryBand = isPrimary && todoList.BandID != nil

	return todoList, nil
}
