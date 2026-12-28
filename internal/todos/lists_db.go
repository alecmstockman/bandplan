package todos

import (
	"bandplan/internal/models"
	"context"
	"fmt"
)

func (s Store) getTodoListOverview(ctx context.Context, band models.Band, user models.User) ([]models.ToDoList, error) {
	query := `
		WITH visible_lists AS (
			SELECT id, todo_list_id, name, description, user_id, band_id, is_primary
			FROM todo_lists
			WHERE user_id = $1 OR band_id = $2
		),
		task_counts AS (
			SELECT item.todo_list_id,
				COUNT(*) AS active_count,
				COUNT(*) FILTER (
					WHERE (
						CASE WHEN item.due_time IS NULL
							THEN (item.due_date + 1)::timestamp
							ELSE item.due_date + item.due_time
						END AT TIME ZONE COALESCE(due_zone.name, 'UTC')
					) <= CURRENT_TIMESTAMP
				) AS overdue_count
			FROM visible_lists list
			JOIN todo_items item ON item.todo_list_id = list.todo_list_id
				AND NOT item.is_complete
			LEFT JOIN pg_timezone_names due_zone ON due_zone.name = COALESCE(
				NULLIF(item.due_timezone, ''),
				CASE WHEN list.band_id IS NULL THEN $3 ELSE $4 END
			)
			GROUP BY item.todo_list_id
		)
		SELECT list.todo_list_id, list.name, list.description, list.user_id, list.band_id, list.is_primary,
			COALESCE(counts.active_count, 0), COALESCE(counts.overdue_count, 0)
		FROM visible_lists list
		LEFT JOIN task_counts counts ON counts.todo_list_id = list.todo_list_id
		ORDER BY list.id
	`

	rows, err := s.db.QueryContext(ctx, query, user.UserID, band.BandID, user.TimeZone, band.Timezone)
	if err != nil {
		return nil, fmt.Errorf("query to-do list overview: %w", err)
	}
	defer rows.Close()

	var lists []models.ToDoList
	for rows.Next() {
		var list models.ToDoList
		var isPrimary bool
		if err := rows.Scan(
			&list.ToDoListID,
			&list.Name,
			&list.Description,
			&list.UserID,
			&list.BandID,
			&isPrimary,
			&list.IncompleteCount,
			&list.OverdueCount,
		); err != nil {
			return nil, fmt.Errorf("scan to-do list overview: %w", err)
		}
		list.IsPrimaryUser = isPrimary && list.UserID != nil
		list.IsPrimaryBand = isPrimary && list.BandID != nil
		lists = append(lists, list)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read to-do list overview: %w", err)
	}
	return lists, nil
}
