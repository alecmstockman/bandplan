package database

import (
	"bandplan/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

var ErrInvalidTodoListReferences = errors.New("invalid todo list references")
var ErrInvalidTodoItemReferences = errors.New("invalid todo item references")
var ErrTodoListNotFound = errors.New("todo list not found")
var ErrTodoItemNotFound = errors.New("todo item not found")
var ErrPrimaryTodoList = errors.New("primary todo list cannot be deleted")
var ErrPrimaryTodoListOwnerChange = errors.New("primary todo list owner cannot be changed")

func nullableStringsEqual(left, right *string) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}

	return *left == *right
}

func TodoListsTableCreateTodoList(
	ctx context.Context,
	todoList models.ToDoList,
	currentBandID, requesterUserID string,
	assigneeIDs []string,
) error {
	tx, err := DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("TodoListsTableCreateTodoList - begin transaction: %w", err)
	}
	defer tx.Rollback()

	query := `
		INSERT INTO todo_lists (
			todo_list_id,
			user_id,
			band_id,
			name,
			description,
			song_id,
			setlist_id,
			event_id,
			assigned_to,
			due_date,
			due_time,
			due_timezone,
			created_by,
			updated_by
		)
		SELECT
			$1,
			$2,
			$3,
			$4,
			NULLIF($5, ''),
			NULLIF($6::text, ''),
			NULLIF($7::text, ''),
			NULLIF($8::text, ''),
			NULLIF($9::text, ''),
			NULLIF($10::text, '')::date,
			NULLIF($11::text, '')::time,
			NULLIF($12::text, ''),
			$13,
			$13
		WHERE EXISTS (
			SELECT 1
			FROM band_members requester
			WHERE requester.band_id = $14
				AND requester.user_id = $13
		)
			AND (
				($2::text = $13 AND $3::text IS NULL)
				OR ($2::text IS NULL AND $3::text = $14)
			)
			AND (
				NULLIF($6::text, '') IS NULL
				OR EXISTS (
					SELECT 1
					FROM songs s
					WHERE s.song_id = $6
						AND s.band_id = $14
				)
			)
			AND (
				NULLIF($7::text, '') IS NULL
				OR EXISTS (
					SELECT 1
					FROM setlists sl
					WHERE sl.setlist_id = $7
						AND sl.band_id = $14
				)
			)
			AND (
				NULLIF($8::text, '') IS NULL
				OR EXISTS (
					SELECT 1
					FROM events e
					WHERE e.event_id = $8
						AND e.band_id = $14
				)
			)
			AND (
				NULLIF($9::text, '') IS NULL
				OR EXISTS (
					SELECT 1
					FROM band_members assignee
					WHERE assignee.user_id = $9
						AND assignee.band_id = $14
				)
			)
	`

	dueDate := ""
	if todoList.DueDate != nil {
		dueDate = todoList.DueDate.Format("2006-01-02")
	}
	dueTime := ""
	if todoList.DueTime != nil {
		dueTime = todoList.DueTime.Format("15:04:05")
	}

	result, err := tx.ExecContext(
		ctx,
		query,
		todoList.ToDoListID,
		todoList.UserID,
		todoList.BandID,
		todoList.Name,
		todoList.Description,
		todoList.SongID,
		todoList.SetlistID,
		todoList.EventID,
		todoList.AssignedTo,
		dueDate,
		dueTime,
		todoList.DueTimezone,
		requesterUserID,
		currentBandID,
	)
	if err != nil {
		return fmt.Errorf("TodoListsTableCreateTodoList - exec:  %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("TodoListsTableCreateTodoList - rows affected:  %w", err)
	}
	if rowsAffected != 1 {
		return fmt.Errorf("TodoListsTableCreateTodoList - rows affected not equal to 1:  %w", ErrInvalidTodoListReferences)
	}

	if todoList.BandID != nil && len(assigneeIDs) > 0 {
		if err := todoListAssigneesCreateInTransaction(
			ctx,
			tx,
			todoList.ToDoListID,
			currentBandID,
			requesterUserID,
			assigneeIDs,
		); err != nil {
			return fmt.Errorf("TodoListsTableCreateTodoList - create assignees: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("TodoListsTableCreateTodoList - commit: %w", err)
	}

	return nil
}

func TodoListsTableUpdateTodoList(
	ctx context.Context,
	todoList models.ToDoList,
	currentBandID, requesterUserID string,
	assigneeIDs []string,
) error {

	tx, err := DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("TodoListsTableUpdateTodoList - begin transaction:  %w", err)
	}
	defer tx.Rollback()

	lockQuery := `
		SELECT 
			user_id,
			band_id,
			is_primary
		FROM todo_lists tl
		WHERE tl.todo_list_id = $1
			AND (
				tl.user_id = $2
				OR (
					tl.band_id = $3
					AND EXISTS (
						SELECT 1
						FROM band_members bm
						WHERE bm.band_id = tl.band_id
							AND bm.user_id = $2
					)
				)
			)
		FOR UPDATE
	`

	var existingUserID, existingBandID *string
	var isPrimary bool
	err = tx.QueryRowContext(ctx, lockQuery, todoList.ToDoListID, requesterUserID, currentBandID).Scan(
		&existingUserID,
		&existingBandID,
		&isPrimary,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrTodoListNotFound
	}
	if err != nil {
		return fmt.Errorf("TodoListsTableUpdateTodoList - authorize update:  %w", err)
	}

	if isPrimary && (!nullableStringsEqual(todoList.UserID, existingUserID) || !nullableStringsEqual(todoList.BandID, existingBandID)) {
		return ErrPrimaryTodoListOwnerChange
	}

	dueDate := ""
	if todoList.DueDate != nil {
		dueDate = todoList.DueDate.Format("2006-01-02")
	}
	dueTime := ""
	if todoList.DueTime != nil {
		dueTime = todoList.DueTime.Format("15:04:05")
	}

	updateQuery := `
		UPDATE todo_lists
		SET user_id = NULLIF($2, ''),
			band_id = NULLIF($3, ''),
			name = $4,
			description = NULLIF($5, ''),
			song_id = NULLIF($6::text, ''),
			setlist_id = NULLIF($7::text, ''),
			event_id = NULLIF($8::text, ''),
			assigned_to = NULLIF($9::text, ''),
			due_date = NULLIF($10::text, '')::date,
			due_time = NULLIF($11::text, '')::time,
			due_timezone = NULLIF($12::text, ''),
			updated_at = CURRENT_TIMESTAMP,
			updated_by = $13
		WHERE todo_list_id = $1
			AND (
				($2::text = $13 AND $3::text IS NULL)
				OR ($2::text IS NULL AND $3::text = $14)
			)
			AND (
				NULLIF($6::text, '') IS NULL
				OR EXISTS (
					SELECT 1 FROM songs
					WHERE song_id = $6 AND band_id = $14
				)
			)
			AND (
				NULLIF($7::text, '') IS NULL
				OR EXISTS (
					SELECT 1 FROM setlists
					WHERE setlist_id = $7 AND band_id = $14
				)
			)
			AND (
				NULLIF($8::text, '') IS NULL
				OR EXISTS (
					SELECT 1 FROM events
					WHERE event_id = $8 AND band_id = $14
				)
			)
			AND (
				NULLIF($9::text, '') IS NULL
				OR EXISTS (
					SELECT 1 FROM band_members
					WHERE user_id = $9 AND band_id = $14
				)
			)
	`

	result, err := tx.ExecContext(
		ctx,
		updateQuery,
		todoList.ToDoListID,
		todoList.UserID,
		todoList.BandID,
		todoList.Name,
		todoList.Description,
		todoList.SongID,
		todoList.SetlistID,
		todoList.EventID,
		todoList.AssignedTo,
		dueDate,
		dueTime,
		todoList.DueTimezone,
		requesterUserID,
		currentBandID,
	)
	if err != nil {
		return fmt.Errorf("TodoListsTableUpdateTodoList - update:  %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("TodoListsTableUpdateTodoList - rows affected:  %w", err)
	}
	if rowsAffected != 1 {
		return fmt.Errorf("TodoListsTableUpdateTodoList - rows affected not 1: %w", ErrInvalidTodoListReferences)
	}

	// Personal items inherit their owner; band items default to the whole band.
	if !nullableStringsEqual(existingBandID, todoList.BandID) {
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM todo_item_assignees a USING todo_items i
			WHERE a.item_id = i.item_id AND i.todo_list_id = $1
		`, todoList.ToDoListID); err != nil {
			return fmt.Errorf("reset to-do item assignees: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE todo_items SET assigned_to = NULL
			WHERE todo_list_id = $1 AND assigned_to IS NOT NULL
		`, todoList.ToDoListID); err != nil {
			return fmt.Errorf("reset legacy to-do item assignments: %w", err)
		}
	}

	if err := todoListAssigneesReplaceInTransaction(
		ctx,
		tx,
		todoList.ToDoListID,
		currentBandID,
		requesterUserID,
		assigneeIDs,
	); err != nil {
		return fmt.Errorf("TodoListsTableUpdateTodoList - replace assignees: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("TodoListsTableUpdateTodoList - commit transaction:  %w", err)
	}

	return nil
}

func TodoListsTableUpdatePrimaryUserTodoList(ctx context.Context, todoList models.ToDoList, currentBandID, requesterUserID string) error {
	dueDate := ""
	if todoList.DueDate != nil {
		dueDate = todoList.DueDate.Format("2006-01-02")
	}
	dueTime := ""
	if todoList.DueTime != nil {
		dueTime = todoList.DueTime.Format("15:04:05")
	}

	query := `
		UPDATE todo_lists
		SET name = $3,
			description = NULLIF($4, ''),
			song_id = NULLIF($5::text, ''),
			setlist_id = NULLIF($6::text, ''),
			event_id = NULLIF($7::text, ''),
			assigned_to = NULLIF($8::text, ''),
			due_date = NULLIF($9::text, '')::date,
			due_time = NULLIF($10::text, '')::time,
			due_timezone = NULLIF($11::text, ''),
			updated_at = CURRENT_TIMESTAMP,
			updated_by = $2
		WHERE todo_list_id = $1
			AND user_id = $2
			AND band_id IS NULL
			AND is_primary = TRUE
			AND EXISTS (
				SELECT 1
				FROM band_members requester
				WHERE requester.user_id = $2
					AND requester.band_id = $12
			)
			AND (
				NULLIF($5::text, '') IS NULL
				OR EXISTS (
					SELECT 1 FROM songs
					WHERE song_id = $5 AND band_id = $12
				)
			)
			AND (
				NULLIF($6::text, '') IS NULL
				OR EXISTS (
					SELECT 1 FROM setlists
					WHERE setlist_id = $6 AND band_id = $12
				)
			)
			AND (
				NULLIF($7::text, '') IS NULL
				OR EXISTS (
					SELECT 1 FROM events
					WHERE event_id = $7 AND band_id = $12
				)
			)
			AND (
				NULLIF($8::text, '') IS NULL
				OR EXISTS (
					SELECT 1 FROM band_members
					WHERE user_id = $8 AND band_id = $12
				)
			)
	`

	result, err := DB.ExecContext(
		ctx,
		query,
		todoList.ToDoListID,
		requesterUserID,
		todoList.Name,
		todoList.Description,
		todoList.SongID,
		todoList.SetlistID,
		todoList.EventID,
		todoList.AssignedTo,
		dueDate,
		dueTime,
		todoList.DueTimezone,
		currentBandID,
	)
	if err != nil {
		return fmt.Errorf("TodoListsTableUpdatePrimaryUserTodoList - update: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("TodoListsTableUpdatePrimaryUserTodoList - rows affected: %w", err)
	}
	if rowsAffected != 1 {
		return fmt.Errorf("TodoListsTableUpdatePrimaryUserTodoList - rows affected not 1: %w", ErrInvalidTodoListReferences)
	}

	return nil
}

func TodoListsTableDeleteList(listID, currentBandID, requesterUserID string) error {
	tx, err := DB.Begin()
	if err != nil {
		return fmt.Errorf("TodoListsTableDeleteList - begin transaction:  %w", err)
	}
	defer tx.Rollback()

	query := `
		SELECT is_primary
		FROM todo_lists tl
		WHERE tl.todo_list_id = $1
			AND (
				tl.user_id = $2
				OR (
					tl.band_id = $3
					AND EXISTS (
						SELECT 1
						FROM band_members bm
						WHERE bm.band_id = tl.band_id
							AND bm.user_id = $2
					)
				)
			)
		FOR UPDATE
	`

	var isPrimary bool
	err = tx.QueryRow(query, listID, requesterUserID, currentBandID).Scan(&isPrimary)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrTodoListNotFound
	}
	if err != nil {
		return fmt.Errorf("TodoListsTableDeleteList - authorize deletion:  %w", err)
	}
	if isPrimary {
		return ErrPrimaryTodoList
	}

	result, err := tx.Exec(`
		DELETE FROM todo_lists
		WHERE todo_list_id = $1
			AND is_primary = FALSE
	`, listID)
	if err != nil {
		return fmt.Errorf("TodoListsTableDeleteList - delete:  %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("TodoListsTableDeleteList - rows affected:  %w", err)
	}
	if rowsAffected != 1 {
		return ErrTodoListNotFound
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("TodoListsTableDeleteList - commit transaction:  %w", err)
	}

	return nil
}

func TodoListsTableGetListsByUserID(bandID, userID string) ([]models.ToDoList, error) {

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
			WHERE user_id = $1
				OR band_id = $2
		`

	rows, err := DB.Query(query, userID, bandID)
	if err != nil {
		return []models.ToDoList{}, fmt.Errorf("TodoListsTableGetListsByUserID - query:  %w", err)
	}

	defer rows.Close()

	var lists []models.ToDoList

	for rows.Next() {
		var list models.ToDoList
		var isPrimary bool

		err := rows.Scan(
			&list.ID,
			&list.ToDoListID,
			&list.UserID,
			&list.BandID,
			&list.Name,
			&list.Description,
			&isPrimary,
			&list.SongID,
			&list.SetlistID,
			&list.EventID,
			&list.AssignedTo,
			&list.DueDate,
			&list.DueTime,
			&list.DueTimezone,
			&list.IsComplete,
			&list.CompletedAt,
			&list.CompletedBy,
			&list.CreatedAt,
			&list.CreatedBy,
			&list.UpdatedAt,
			&list.UpdatedBy,
			&list.IncompleteCount,
		)
		if err != nil {
			return []models.ToDoList{}, fmt.Errorf("TodoListsTableGetListsByUserID - scan:  %w", err)
		}
		list.IsPrimaryUser = isPrimary && list.UserID != nil
		list.IsPrimaryBand = isPrimary && list.BandID != nil
		lists = append(lists, list)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("TodoListsTableGetListsByUserID - rows:  %w", err)
	}

	return lists, nil
}

func TodoListsTableGetListSummariesByDueDate(ctx context.Context, bandID, userID string) ([]models.ToDoList, error) {
	query := `
		SELECT todo_list_id, name, due_date, due_time, due_timezone, is_complete
		FROM todo_lists
		WHERE (band_id = $1 OR user_id = $2)
			AND due_date IS NOT NULL
		ORDER BY due_date, due_time NULLS LAST, id
	`

	rows, err := DB.QueryContext(ctx, query, bandID, userID)
	if err != nil {
		return nil, fmt.Errorf("TodoListsTableGetListSummariesByDueDate - query: %w", err)
	}
	defer rows.Close()

	var lists []models.ToDoList
	for rows.Next() {
		var list models.ToDoList
		if err := rows.Scan(
			&list.ToDoListID,
			&list.Name,
			&list.DueDate,
			&list.DueTime,
			&list.DueTimezone,
			&list.IsComplete,
		); err != nil {
			return nil, fmt.Errorf("TodoListsTableGetListSummariesByDueDate - scan: %w", err)
		}
		lists = append(lists, list)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("TodoListsTableGetListSummariesByDueDate - rows: %w", err)
	}

	return lists, nil
}

func TodoListsTableGetListByID(listID, bandID, userID string) (models.ToDoList, error) {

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

	err := DB.QueryRow(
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

func TodoListsTableGetPrimaryUserListByUserID(userID string) (models.ToDoList, error) {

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
			WHERE user_id = $1
				AND is_primary = TRUE
		`

	var todoList models.ToDoList
	var isPrimary bool

	err := DB.QueryRow(
		query,
		userID,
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
	if err != nil {
		return models.ToDoList{}, fmt.Errorf("TodoListsTableGetPrimaryUserListByUserID - scan:  %w", err)
	}
	todoList.IsPrimaryUser = isPrimary && todoList.UserID != nil
	todoList.IsPrimaryBand = isPrimary && todoList.BandID != nil

	return todoList, nil
}

func TodoListsTableGetPrimaryBandListByBandID(bandID string) (models.ToDoList, error) {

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
					WHERE ti.todo_list_id = t.todo_list_id
						AND ti.is_complete = FALSE
				)
			FROM todo_lists t
			WHERE band_id = $1
				AND is_primary = TRUE
		`

	var todoList models.ToDoList
	var isPrimary bool

	err := DB.QueryRow(
		query,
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
	if err != nil {
		return models.ToDoList{}, fmt.Errorf("TodoListsTableGetPrimaryBandListByBandID - scan:  %w", err)
	}
	todoList.IsPrimaryUser = isPrimary && todoList.UserID != nil
	todoList.IsPrimaryBand = isPrimary && todoList.BandID != nil

	return todoList, nil
}

func TodoItemsTableGetItemsByListID(listID string) ([]models.ToDoItem, error) {
	query := `
		SELECT
			id,
			item_id,
			todo_list_id,
			name,
			position,
			COALESCE(body, ''),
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
			COALESCE(updated_by, '')
		FROM todo_items
		WHERE todo_list_id = $1
		ORDER BY position
	`

	rows, err := DB.Query(query, listID)
	if err != nil {
		return []models.ToDoItem{}, fmt.Errorf("TodoItemsTableGetItemsByListID - query:  %w", err)
	}
	defer rows.Close()

	var items []models.ToDoItem

	for rows.Next() {
		var item models.ToDoItem

		err := rows.Scan(
			&item.ID,
			&item.ItemID,
			&item.ToDoListID,
			&item.Name,
			&item.Position,
			&item.Body,
			&item.SongID,
			&item.SetlistID,
			&item.EventID,
			&item.AssignedTo,
			&item.DueDate,
			&item.DueTime,
			&item.DueTimezone,
			&item.IsComplete,
			&item.CompletedAt,
			&item.CompletedBy,
			&item.CreatedAt,
			&item.CreatedBy,
			&item.UpdatedAt,
			&item.UpdatedBy,
		)
		if err != nil {
			return []models.ToDoItem{}, fmt.Errorf("TodoItemsTableGetItemsByListID - scan:  %w", err)
		}

		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("TodoItemsTableGetItemsByListID - rows:  %w", err)
	}

	return items, nil
}

func TodoItemsTableGetActiveItemsByListID(listID string) ([]models.ToDoItem, error) {
	query := `
		SELECT
			id,
			item_id,
			todo_list_id,
			name,
			position,
			COALESCE(body, ''),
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
			COALESCE(updated_by, '')
		FROM todo_items
		WHERE todo_list_id = $1
			AND is_complete = FALSE
		ORDER BY position
	`

	rows, err := DB.Query(query, listID)
	if err != nil {
		return []models.ToDoItem{}, fmt.Errorf("TodoItemsTableGetActiveItemsByListID - query:  %w", err)
	}
	defer rows.Close()

	var items []models.ToDoItem

	for rows.Next() {
		var item models.ToDoItem

		err := rows.Scan(
			&item.ID,
			&item.ItemID,
			&item.ToDoListID,
			&item.Name,
			&item.Position,
			&item.Body,
			&item.SongID,
			&item.SetlistID,
			&item.EventID,
			&item.AssignedTo,
			&item.DueDate,
			&item.DueTime,
			&item.DueTimezone,
			&item.IsComplete,
			&item.CompletedAt,
			&item.CompletedBy,
			&item.CreatedAt,
			&item.CreatedBy,
			&item.UpdatedAt,
			&item.UpdatedBy,
		)
		if err != nil {
			return []models.ToDoItem{}, fmt.Errorf("TodoItemsTableGetActiveItemsByListID - scan:  %w", err)
		}

		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("TodoItemsTableGetActiveItemsByListID - rows:  %w", err)
	}

	return items, nil
}

func TodoItemsTableGetCompletedItemsByListID(listID string) ([]models.ToDoItem, error) {
	query := `
		SELECT
			id,
			item_id,
			todo_list_id,
			name,
			position,
			COALESCE(body, ''),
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
			COALESCE(updated_by, '')
		FROM todo_items
		WHERE todo_list_id = $1
			AND is_complete = TRUE
		ORDER BY position
	`

	rows, err := DB.Query(query, listID)
	if err != nil {
		return []models.ToDoItem{}, fmt.Errorf("TodoItemsTableGetCompletedItemsByListID - query:  %w", err)
	}
	defer rows.Close()

	var items []models.ToDoItem

	for rows.Next() {
		var item models.ToDoItem

		err := rows.Scan(
			&item.ID,
			&item.ItemID,
			&item.ToDoListID,
			&item.Name,
			&item.Position,
			&item.Body,
			&item.SongID,
			&item.SetlistID,
			&item.EventID,
			&item.AssignedTo,
			&item.DueDate,
			&item.DueTime,
			&item.DueTimezone,
			&item.IsComplete,
			&item.CompletedAt,
			&item.CompletedBy,
			&item.CreatedAt,
			&item.CreatedBy,
			&item.UpdatedAt,
			&item.UpdatedBy,
		)
		if err != nil {
			return []models.ToDoItem{}, fmt.Errorf("TodoItemsTableGetCompletedItemsByListID - scan:  %w", err)
		}

		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("TodoItemsTableGetCompletedItemsByListID - rows:  %w", err)
	}

	return items, nil
}

func TodoItemsTableCreateItem(
	ctx context.Context,
	item models.ToDoItem,
	currentBandID, requesterUserID string,
	assigneeIDs []string,
) (string, error) {
	tx, err := DB.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("TodoItemsTableCreateItem - begin transaction:  %w", err)
	}
	defer tx.Rollback()

	lockQuery := `
		SELECT todo_list_id, user_id IS NOT NULL
		FROM todo_lists
		WHERE todo_list_id = $1
			AND (
				user_id = $2
				OR (
					band_id = $3
					AND EXISTS (
						SELECT 1
						FROM band_members
						WHERE band_id = $3
							AND user_id = $2
					)
				)
			)
		FOR UPDATE
	`

	var listID string
	var personal bool
	err = tx.QueryRowContext(ctx, lockQuery, item.ToDoListID, requesterUserID, currentBandID).Scan(&listID, &personal)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrInvalidTodoItemReferences
	}
	if err != nil {
		return "", fmt.Errorf("TodoItemsTableCreateItem - authorize creation:  %w", err)
	}
	if personal {
		item.AssignedTo = nil
		assigneeIDs = nil
	}

	query := `
		INSERT INTO todo_items (
			item_id,
			todo_list_id,
			name,
			position,
			body,
			song_id,
			setlist_id,
			event_id,
			assigned_to,
			due_date,
			due_time,
			due_timezone,
			created_by,
			updated_by
		)
		SELECT
			$1,
			$2,
			$3,
			COALESCE(
				(
					SELECT MAX(position) + 1
					FROM todo_items
					WHERE todo_list_id = $2
				),
				0
			),
			NULLIF($4, ''),
			NULLIF($5::text, ''),
			NULLIF($6::text, ''),
			NULLIF($7::text, ''),
			NULLIF($8::text, ''),
			NULLIF($9::text, '')::date,
			NULLIF($10::text, '')::time,
			NULLIF($11::text, ''),
			$12,
			$12
		WHERE (
			NULLIF($5::text, '') IS NULL
			OR EXISTS (
				SELECT 1
				FROM songs
				WHERE song_id = $5
					AND band_id = $13
			)
		)
			AND (
				NULLIF($6::text, '') IS NULL
				OR EXISTS (
					SELECT 1
					FROM setlists
					WHERE setlist_id = $6
						AND band_id = $13
				)
			)
			AND (
				NULLIF($7::text, '') IS NULL
				OR EXISTS (
					SELECT 1
					FROM events
					WHERE event_id = $7
						AND band_id = $13
				)
			)
			AND (
				NULLIF($8::text, '') IS NULL
				OR EXISTS (
					SELECT 1
					FROM band_members
					WHERE user_id = $8
						AND band_id = $13
				)
			)
	`

	dueDate := ""
	if item.DueDate != nil {
		dueDate = item.DueDate.Format("2006-01-02")
	}
	dueTime := ""
	if item.DueTime != nil {
		dueTime = item.DueTime.Format("15:04:05")
	}

	itemID := uuid.NewString()
	result, err := tx.ExecContext(
		ctx,
		query,
		itemID,
		listID,
		item.Name,
		item.Body,
		item.SongID,
		item.SetlistID,
		item.EventID,
		item.AssignedTo,
		dueDate,
		dueTime,
		item.DueTimezone,
		requesterUserID,
		currentBandID,
	)
	if err != nil {
		return "", fmt.Errorf("TodoItemsTableCreateItem - exec:  %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return "", fmt.Errorf("TodoItemsTableCreateItem - rows affected:  %w", err)
	}
	if rowsAffected != 1 {
		return "", ErrInvalidTodoItemReferences
	}

	if len(assigneeIDs) > 0 {
		if err := todoItemAssigneesCreateInTransaction(
			ctx,
			tx,
			itemID,
			currentBandID,
			requesterUserID,
			assigneeIDs,
		); err != nil {
			return "", fmt.Errorf("TodoItemsTableCreateItem - create assignees: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("TodoItemsTableCreateItem - commit transaction:  %w", err)
	}

	return itemID, nil
}

func TodoItemsTableDeleteItem(itemID, listID, bandID, userID string) error {
	tx, err := DB.Begin()
	if err != nil {
		return fmt.Errorf("TodoItemsTableDeleteItem - begin transaction:  %w", err)
	}
	defer tx.Rollback()

	deleteQuery := `
		DELETE FROM todo_items AS ti
		USING todo_lists AS tl
		WHERE ti.item_id = $1
			AND ti.todo_list_id = $2
			AND tl.todo_list_id = ti.todo_list_id
			AND (
				tl.user_id = $3
				OR (
					tl.band_id = $4
					AND EXISTS (
						SELECT 1
						FROM band_members bm
						WHERE bm.band_id = tl.band_id
							AND bm.user_id = $3
					)
				)
			)
		RETURNING ti.item_id
	`

	var deletedItemID string
	err = tx.QueryRow(deleteQuery, itemID, listID, userID, bandID).Scan(&deletedItemID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrTodoItemNotFound
	}
	if err != nil {
		return fmt.Errorf("TodoItemsTableDeleteItem - delete:  %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("TodoItemsTableDeleteItem - commit transaction:  %w", err)
	}

	return nil
}

func TodoItemsTableSetItemCompletion(itemID, listID, bandID, userID string, complete bool) error {
	query := `
		UPDATE todo_items AS ti
		SET is_complete = $5,
			completed_at = CASE WHEN $5 THEN CURRENT_TIMESTAMP END,
			completed_by = CASE WHEN $5 THEN $3 END,
			updated_at = CURRENT_TIMESTAMP,
			updated_by = $3
		FROM todo_lists AS tl
		WHERE ti.item_id = $1
			AND ti.todo_list_id = $2
			AND tl.todo_list_id = ti.todo_list_id
			AND (
				tl.user_id = $3
				OR (
					tl.band_id = $4
					AND EXISTS (
						SELECT 1
						FROM band_members bm
						WHERE bm.band_id = tl.band_id
							AND bm.user_id = $3
					)
				)
			)
	`

	result, err := DB.Exec(query, itemID, listID, userID, bandID, complete)
	if err != nil {
		return fmt.Errorf("set to-do item completion: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get to-do item completion rows affected: %w", err)
	}
	if affected == 0 {
		return ErrTodoItemNotFound
	}

	return nil
}

func TodoItemsTableGetNextItemsByUser(ctx context.Context, bandID, userID string) ([]models.ToDoItem, error) {

	query := `
		SELECT
			i.id,
			i.item_id,
			i.todo_list_id,
			i.name,
			i.position,
			COALESCE(i.body, ''),
			i.song_id,
			i.setlist_id,
			i.event_id,
			i.assigned_to,
			i.due_date,
			i.due_time,
			i.due_timezone,
			i.is_complete,
			i.completed_at,
			i.completed_by,
			i.created_at,
			i.created_by,
			i.updated_at,
			COALESCE(i.updated_by, '')
		FROM todo_items i
		LEFT JOIN todo_lists l
			ON i.todo_list_id = l.todo_list_id
		WHERE (l.user_id = $1
			OR l.band_id = $2)
			AND i.is_complete = FALSE
		ORDER BY i.due_date ASC NULLS LAST, i.due_time ASC NULLS LAST, i.id ASC
		LIMIT 3
	`

	rows, err := DB.QueryContext(ctx, query, userID, bandID)
	if err != nil {
		return []models.ToDoItem{}, fmt.Errorf("TodoItemsTableGetNextItemsByUser - query:  %w", err)
	}
	defer rows.Close()

	var list []models.ToDoItem

	for rows.Next() {

		var item models.ToDoItem

		err := rows.Scan(
			&item.ID,
			&item.ItemID,
			&item.ToDoListID,
			&item.Name,
			&item.Position,
			&item.Body,
			&item.SongID,
			&item.SetlistID,
			&item.EventID,
			&item.AssignedTo,
			&item.DueDate,
			&item.DueTime,
			&item.DueTimezone,
			&item.IsComplete,
			&item.CompletedAt,
			&item.CompletedBy,
			&item.CreatedAt,
			&item.CreatedBy,
			&item.UpdatedAt,
			&item.UpdatedBy,
		)
		if err != nil {
			return []models.ToDoItem{}, fmt.Errorf("TodoItemsTableGetNextItemsByUser - scan:  %w", err)
		}

		list = append(list, item)

	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("TodoItemsTableGetNextItemsByUser - rows:  %w", err)
	}

	return list, nil
}

func TodoItemsTableGetItemByID(itemID, listID, bandID, userID string) (models.ToDoItem, error) {

	query := `
		SELECT
			ti.id,
			ti.item_id,
			ti.todo_list_id,
			ti.name,
			ti.position,
			COALESCE(ti.body, ''),
			ti.song_id,
			ti.setlist_id,
			ti.event_id,
			ti.assigned_to,
			ti.due_date,
			ti.due_time,
			ti.due_timezone,
			ti.is_complete,
			ti.completed_at,
			ti.completed_by,
			ti.created_at,
			ti.created_by,
			ti.updated_at,
			COALESCE(ti.updated_by, '')
		FROM todo_items ti
		INNER JOIN todo_lists tl
			ON tl.todo_list_id = ti.todo_list_id
		WHERE ti.item_id = $1
			AND ti.todo_list_id = $2
			AND (
				tl.user_id = $3
				OR (
					tl.band_id = $4
					AND EXISTS (
						SELECT 1
						FROM band_members bm
						WHERE bm.band_id = tl.band_id
							AND bm.user_id = $3
					)
				)
			)
	`

	var item models.ToDoItem

	err := DB.QueryRow(query, itemID, listID, userID, bandID).Scan(
		&item.ID,
		&item.ItemID,
		&item.ToDoListID,
		&item.Name,
		&item.Position,
		&item.Body,
		&item.SongID,
		&item.SetlistID,
		&item.EventID,
		&item.AssignedTo,
		&item.DueDate,
		&item.DueTime,
		&item.DueTimezone,
		&item.IsComplete,
		&item.CompletedAt,
		&item.CompletedBy,
		&item.CreatedAt,
		&item.CreatedBy,
		&item.UpdatedAt,
		&item.UpdatedBy,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return models.ToDoItem{}, ErrTodoItemNotFound
	}
	if err != nil {
		return models.ToDoItem{}, fmt.Errorf("TodoItemsTableGetItemByID - scan:  %w", err)
	}

	return item, nil
}

func TodoItemsTableUpdateItem(
	ctx context.Context,
	item models.ToDoItem,
	currentBandID, requesterUserID string,
	completion *bool,
	assigneeIDs []string,
) (models.ToDoItem, error) {
	tx, err := DB.BeginTx(ctx, nil)
	if err != nil {
		return models.ToDoItem{}, fmt.Errorf("TodoItemsTableUpdateItem - begin transaction:  %w", err)
	}
	defer tx.Rollback()

	lockQuery := `
		SELECT ti.item_id, tl.user_id IS NOT NULL
		FROM todo_items ti
		INNER JOIN todo_lists tl
			ON tl.todo_list_id = ti.todo_list_id
		WHERE ti.item_id = $1
			AND ti.todo_list_id = $2
			AND (
				tl.user_id = $3
				OR (
					tl.band_id = $4
					AND EXISTS (
						SELECT 1
						FROM band_members bm
						WHERE bm.band_id = tl.band_id
							AND bm.user_id = $3
					)
				)
			)
		FOR UPDATE OF tl, ti
	`

	var itemID string
	var personal bool
	err = tx.QueryRowContext(
		ctx,
		lockQuery,
		item.ItemID,
		item.ToDoListID,
		requesterUserID,
		currentBandID,
	).Scan(&itemID, &personal)
	if errors.Is(err, sql.ErrNoRows) {
		return models.ToDoItem{}, ErrTodoItemNotFound
	}
	if err != nil {
		return models.ToDoItem{}, fmt.Errorf("TodoItemsTableUpdateItem - authorize update:  %w", err)
	}
	if personal {
		item.AssignedTo = nil
		assigneeIDs = nil
	}

	dueDate := ""
	if item.DueDate != nil {
		dueDate = item.DueDate.Format("2006-01-02")
	}
	dueTime := ""
	if item.DueTime != nil {
		dueTime = item.DueTime.Format("15:04:05")
	}

	updateQuery := `
		UPDATE todo_items
		SET name = $3,
			body = NULLIF($4, ''),
			song_id = NULLIF($5::text, ''),
			setlist_id = NULLIF($6::text, ''),
			event_id = NULLIF($7::text, ''),
			assigned_to = NULLIF($8::text, ''),
			due_date = NULLIF($9::text, '')::date,
			due_time = NULLIF($10::text, '')::time,
			due_timezone = NULLIF($11::text, ''),
			is_complete = COALESCE($14::boolean, is_complete),
			completed_at = CASE
				WHEN $14 IS NULL OR $14 = is_complete THEN completed_at
				WHEN $14 THEN CURRENT_TIMESTAMP
			END,
			completed_by = CASE
				WHEN $14 IS NULL OR $14 = is_complete THEN completed_by
				WHEN $14 THEN $12
			END,
			updated_at = CURRENT_TIMESTAMP,
			updated_by = $12
		WHERE item_id = $1
			AND todo_list_id = $2
			AND (
				NULLIF($5::text, '') IS NULL
				OR EXISTS (
					SELECT 1
					FROM songs
					WHERE song_id = $5
						AND band_id = $13
				)
			)
			AND (
				NULLIF($6::text, '') IS NULL
				OR EXISTS (
					SELECT 1
					FROM setlists
					WHERE setlist_id = $6
						AND band_id = $13
				)
			)
			AND (
				NULLIF($7::text, '') IS NULL
				OR EXISTS (
					SELECT 1
					FROM events
					WHERE event_id = $7
						AND band_id = $13
				)
			)
			AND (
				NULLIF($8::text, '') IS NULL
				OR EXISTS (
					SELECT 1
					FROM band_members
					WHERE user_id = $8
						AND band_id = $13
				)
			)
		RETURNING
			id,
			item_id,
			todo_list_id,
			name,
			position,
			COALESCE(body, ''),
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
			COALESCE(updated_by, '')
	`

	var updated models.ToDoItem
	err = tx.QueryRowContext(
		ctx,
		updateQuery,
		itemID,
		item.ToDoListID,
		item.Name,
		item.Body,
		item.SongID,
		item.SetlistID,
		item.EventID,
		item.AssignedTo,
		dueDate,
		dueTime,
		item.DueTimezone,
		requesterUserID,
		currentBandID,
		completion,
	).Scan(
		&updated.ID,
		&updated.ItemID,
		&updated.ToDoListID,
		&updated.Name,
		&updated.Position,
		&updated.Body,
		&updated.SongID,
		&updated.SetlistID,
		&updated.EventID,
		&updated.AssignedTo,
		&updated.DueDate,
		&updated.DueTime,
		&updated.DueTimezone,
		&updated.IsComplete,
		&updated.CompletedAt,
		&updated.CompletedBy,
		&updated.CreatedAt,
		&updated.CreatedBy,
		&updated.UpdatedAt,
		&updated.UpdatedBy,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return models.ToDoItem{}, ErrInvalidTodoItemReferences
	}
	if err != nil {
		return models.ToDoItem{}, fmt.Errorf("TodoItemsTableUpdateItem - update:  %w", err)
	}

	if err := todoItemAssigneesReplaceInTransaction(
		ctx,
		tx,
		itemID,
		currentBandID,
		requesterUserID,
		assigneeIDs,
	); err != nil {
		return models.ToDoItem{}, fmt.Errorf("TodoItemsTableUpdateItem - replace assignees: %w", err)
	}
	updated.AssigneeIDs = make(map[string]bool, len(assigneeIDs))
	if personal {
		updated.AssigneeIDs[requesterUserID] = true
	}
	for _, assigneeID := range assigneeIDs {
		updated.AssigneeIDs[assigneeID] = true
	}

	if err := tx.Commit(); err != nil {
		return models.ToDoItem{}, fmt.Errorf("TodoItemsTableUpdateItem - commit transaction:  %w", err)
	}

	return updated, nil
}

func TodoItemsTableGetItemsByDueDate(bandID, userID string) ([]models.ToDoItem, error) {

	query := `
		SELECT
			i.id,
			i.item_id,
			i.todo_list_id,
			i.name,
			i.position,
			COALESCE(i.body, ''),
			i.song_id,
			i.setlist_id,
			i.event_id,
			i.assigned_to,
			i.due_date,
			i.due_time,
			i.due_timezone,
			i.is_complete,
			i.completed_at,
			i.completed_by,
			i.created_at,
			i.created_by,
			i.updated_at,
			COALESCE(i.updated_by, '')
		FROM todo_items i
		LEFT JOIN todo_lists l
			ON i.todo_list_id = l.todo_list_id
		WHERE (l.user_id = $1
			OR l.band_id = $2)
			AND i.is_complete = FALSE
			AND i.due_date IS NOT NULL
		ORDER BY i.due_date ASC NULLS LAST, i.due_time ASC NULLS LAST, i.id ASC
	`

	rows, err := DB.Query(query, userID, bandID)
	if err != nil {
		return []models.ToDoItem{}, fmt.Errorf("TodoItemsTableGetItemsByDueDate - query: %w", err)
	}
	defer rows.Close()

	var list []models.ToDoItem

	for rows.Next() {

		var item models.ToDoItem

		err := rows.Scan(
			&item.ID,
			&item.ItemID,
			&item.ToDoListID,
			&item.Name,
			&item.Position,
			&item.Body,
			&item.SongID,
			&item.SetlistID,
			&item.EventID,
			&item.AssignedTo,
			&item.DueDate,
			&item.DueTime,
			&item.DueTimezone,
			&item.IsComplete,
			&item.CompletedAt,
			&item.CompletedBy,
			&item.CreatedAt,
			&item.CreatedBy,
			&item.UpdatedAt,
			&item.UpdatedBy,
		)
		if err != nil {
			return []models.ToDoItem{}, fmt.Errorf("TodoItemsTableGetItemsByDueDate - scan: %w", err)
		}

		list = append(list, item)

	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("TodoItemsTableGetItemsByDueDate - rows: %w", err)
	}

	return list, nil
}
