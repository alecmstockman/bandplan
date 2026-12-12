package database

import (
	"bandplan/src/models"
	"context"
	"fmt"
)

func CalendarFeedsTableCreateFeed(ctx context.Context, calendarFeedID, userID, bandID, tokenHash string, filters models.CalendarFeedFilters) error {
	query := `
		INSERT INTO calendar_feeds (
			calendar_feed_id,
			user_id,
			band_id,
			token_hash,
			include_shows,
			include_rehearsals,
			include_other,
			include_tasks
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8
		)
	`

	_, err := DB.ExecContext(ctx, query, calendarFeedID, userID, bandID, tokenHash,
		filters.IncludeShows, filters.IncludeRehearsals, filters.IncludeOther, filters.IncludeTasks)
	if err != nil {
		return fmt.Errorf("CalendarFeedsTableCreateFeed - create feed: %w", err)
	}

	return nil
}

// An active feed is accessible only while its owner is still a band member.
func CalendarFeedsTableGetByTokenHash(ctx context.Context, tokenHash string) (models.CalendarFeed, error) {
	var feed models.CalendarFeed
	err := DB.QueryRowContext(ctx, `
		SELECT f.calendar_feed_id, f.user_id, f.band_id, b.name,
			f.include_shows, f.include_rehearsals, f.include_other, f.include_tasks,
			f.created_at
		FROM calendar_feeds f
		JOIN bands b ON b.band_id = f.band_id
		JOIN band_members bm ON bm.band_id = f.band_id AND bm.user_id = f.user_id
		WHERE f.token_hash = $1 AND f.revoked_at IS NULL
	`, tokenHash).Scan(
		&feed.CalendarFeedID, &feed.UserID, &feed.BandID, &feed.BandName,
		&feed.IncludeShows, &feed.IncludeRehearsals, &feed.IncludeOther, &feed.IncludeTasks,
		&feed.CreatedAt,
	)
	if err != nil {
		return models.CalendarFeed{}, fmt.Errorf("CalendarFeedsTableGetByTokenHash: %w", err)
	}
	return feed, nil
}

func CalendarFeedsTableGetEvents(ctx context.Context, feed models.CalendarFeed) ([]models.Event, error) {
	rows, err := DB.QueryContext(ctx, `
		SELECT e.event_id, e.name, e.event_type, e.event_status,
			e.event_date, e.end_date, e.start_time, e.end_time, e.time_zone,
			COALESCE(NULLIF(e.venue_name, ''), e.location, ''),
			COALESCE(NULLIF(concat_ws(', ', NULLIF(e.address_one, ''), NULLIF(e.address_two, ''),
				NULLIF(e.city, ''), NULLIF(e.state, ''), NULLIF(e.zip_code, '')), ''), e.address, ''),
			e.created_at, e.updated_at
		FROM events e
		WHERE e.band_id = $1
			AND EXISTS (SELECT 1 FROM band_members WHERE band_id = e.band_id AND user_id = $2)
		ORDER BY e.event_date, e.event_id
	`, feed.BandID, feed.UserID)
	if err != nil {
		return nil, fmt.Errorf("CalendarFeedsTableGetEvents - query: %w", err)
	}
	defer rows.Close()

	var events []models.Event
	for rows.Next() {
		var event models.Event
		if err := rows.Scan(
			&event.EventID, &event.Name, &event.EventType, &event.EventStatus,
			&event.EventDate, &event.EndDate, &event.StartTime, &event.EndTime, &event.Timezone,
			&event.Location, &event.Address, &event.CreatedAt, &event.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("CalendarFeedsTableGetEvents - scan: %w", err)
		}
		events = append(events, event)
	}
	return events, rows.Err()
}

// Match the calendar page: incomplete, dated tasks from the owner's lists or this band's lists.
func CalendarFeedsTableGetTasks(ctx context.Context, feed models.CalendarFeed) ([]models.ToDoItem, error) {
	rows, err := DB.QueryContext(ctx, `
		SELECT i.item_id, i.name, i.due_date, i.due_time, i.due_timezone,
			i.created_at, i.updated_at
		FROM todo_items i
		JOIN todo_lists l ON l.todo_list_id = i.todo_list_id
		WHERE (l.user_id = $1 OR l.band_id = $2)
			AND i.is_complete = FALSE AND i.due_date IS NOT NULL
			AND EXISTS (SELECT 1 FROM band_members WHERE band_id = $2 AND user_id = $1)
		ORDER BY i.due_date, i.item_id
	`, feed.UserID, feed.BandID)
	if err != nil {
		return nil, fmt.Errorf("CalendarFeedsTableGetTasks - query: %w", err)
	}
	defer rows.Close()

	var tasks []models.ToDoItem
	for rows.Next() {
		var task models.ToDoItem
		if err := rows.Scan(&task.ItemID, &task.Name, &task.DueDate, &task.DueTime,
			&task.DueTimezone, &task.CreatedAt, &task.UpdatedAt); err != nil {
			return nil, fmt.Errorf("CalendarFeedsTableGetTasks - scan: %w", err)
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}
