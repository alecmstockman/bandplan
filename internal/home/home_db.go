package home

import (
	"bandplan/internal/models"
	"context"
	"fmt"
)

func (s *Store) recentChats(ctx context.Context, bandID, userID string) ([]models.Message, error) {

	query := `
		SELECT *
		FROM (
			SELECT DISTINCT ON (m.chat_id)
				m.id,
				m.message_id,
				m.band_id,
				m.user_id,
				COALESCE(u.profile_image_path, ''),
				u.display_name AS user_name,
				m.chat_id,
				c.name AS chat_name,
				m.body,
				m.is_pinned,
				m.pinned_at,
				m.pinned_by,
				m.created_at,
				m.edited_at,
				COALESCE((m.created_at, m.id) > (last_read.created_at, last_read.id), TRUE) AS is_unread
			FROM messages m
			INNER JOIN chat_members cm
				ON cm.chat_id = m.chat_id
			LEFT JOIN messages last_read
				ON last_read.message_id = cm.last_read_message_id
				AND last_read.chat_id = cm.chat_id
			INNER JOIN users u
				ON u.user_id = m.user_id
			INNER JOIN chats c
				ON c.chat_id = m.chat_id
			WHERE cm.user_id = $1
				AND c.band_id = $2
			ORDER BY m.chat_id, m.created_at DESC, m.id DESC
		) AS recent_chats
		ORDER BY created_at DESC, id DESC
		LIMIT 3
	`

	rows, err := s.db.QueryContext(ctx, query, userID, bandID)
	if err != nil {
		return []models.Message{}, fmt.Errorf("ChatsTableGetThreeRecentChats - get recent chats:  %w", err)
	}

	defer rows.Close()

	var messages []models.Message

	for rows.Next() {
		var message models.Message

		err := rows.Scan(
			&message.ID,
			&message.MessageID,
			&message.BandID,
			&message.UserID,
			&message.ProfileImagePath,
			&message.UserName,
			&message.ChatID,
			&message.ChatName,
			&message.Body,
			&message.IsPinned,
			&message.PinnedAt,
			&message.PinnedBy,
			&message.CreatedAt,
			&message.EditedAt,
			&message.IsUnread,
		)
		if err != nil {
			return []models.Message{}, fmt.Errorf("ChatsTableGetThreeRecentChats - scan recent chat message:  %w", err)
		}
		messages = append(messages, message)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate recent chats: %w", err)
	}

	return messages, nil
}

func (s *Store) nextEvent(ctx context.Context, bandID, userID string) (models.Event, error) {

	query := `
		SELECT
			e.id,
			e.event_id,
			e.band_id,
			e.name,
			e.slug,
			e.image_id,
			e.image_path,
			e.event_date,
			e.end_date,
			e.event_type,
			e.event_ages,
			e.recurrence,
			COALESCE(er.recurrence_id, ''),
			COALESCE(er.series_id, ''),
			COALESCE(er.recurrence_count, 0),
			e.event_status,
			COALESCE(e.location, ''),
			COALESCE(e.address, ''),
			e.start_time,
			e.end_time,
			e.time_zone,
			COALESCE(e.set_location, ''),
			e.load_in_time,
			e.load_up_time,
			e.door_time,
			e.load_out_time,
			e.call_time,
			COALESCE(e.load_in_instructions, ''),
			e.sound_check_time,
			e.set_time,
			COALESCE(e.set_length_seconds, 0),
			COALESCE(e.venue_name, ''),
			COALESCE(e.address_one, ''),
			COALESCE(e.address_two, ''),
			COALESCE(e.city, ''),
			COALESCE(e.state, ''),
			COALESCE(e.zip_code, ''),
			COALESCE(e.presale_ticket_price, 0),
			COALESCE(e.ticket_price, 0),
			COALESCE(e.ticket_link, ''),
			COALESCE(e.setlist_id, ''),
			COALESCE(s.name, ''),
			COALESCE(e.notes, ''),
			COALESCE(e.link_one_name, ''),
			COALESCE(e.link_one, ''),
			COALESCE(e.link_two_name, ''),
			COALESCE(e.link_two, ''),
			e.created_at,
			e.created_by,
			e.updated_at,
			COALESCE(e.updated_by, '')
		FROM events e
		LEFT JOIN event_recurrence er
			ON er.event_id = e.event_id
			AND er.band_id = e.band_id
		LEFT JOIN setlists s
			ON s.setlist_id = e.setlist_id
			AND s.band_id = e.band_id
		WHERE e.band_id = $1
			AND (e.event_date >= CURRENT_DATE OR e.end_date >= CURRENT_DATE)
			AND EXISTS (
				SELECT 1
				FROM band_members bm
				WHERE bm.band_id = e.band_id
				AND bm.user_id = $2
		)
		ORDER BY e.event_date ASC, e.start_time ASC NULLS LAST
		LIMIT 1
	`

	var event models.Event

	err := s.db.QueryRowContext(ctx, query, bandID, userID).Scan(
		&event.ID,
		&event.EventID,
		&event.BandID,
		&event.Name,
		&event.Slug,
		&event.ImageID,
		&event.ImagePath,
		&event.EventDate,
		&event.EndDate,
		&event.EventType,
		&event.Ages,
		&event.Recurrence,
		&event.RecurrenceID,
		&event.SeriesID,
		&event.RecurrenceCount,
		&event.EventStatus,
		&event.Location,
		&event.Address,
		&event.StartTime,
		&event.EndTime,
		&event.Timezone,
		&event.SetLocation,
		&event.LoadInTime,
		&event.LoadUpTime,
		&event.DoorTime,
		&event.LoadOutTime,
		&event.CallTime,
		&event.LoadInInstructions,
		&event.SoundCheckTime,
		&event.SetTime,
		&event.SetLengthSeconds,
		&event.VenueName,
		&event.AddressOne,
		&event.AddressTwo,
		&event.City,
		&event.State,
		&event.ZipCode,
		&event.PresaleTicketPrice,
		&event.TicketPrice,
		&event.TicketLink,
		&event.SetlistID,
		&event.SetlistName,
		&event.Notes,
		&event.LinkOneName,
		&event.LinkOne,
		&event.LinkTwoName,
		&event.LinkTwo,
		&event.CreatedAt,
		&event.CreatedBy,
		&event.UpdatedAt,
		&event.UpdatedBy,
	)
	if err != nil {
		return models.Event{}, fmt.Errorf("EventsTableGetNextEvent - scan:  %w", err)
	}
	return event, nil
}

func (s *Store) nextTasks(ctx context.Context, bandID, userID string) ([]models.ToDoItem, error) {

	query := `
		SELECT
			i.id,
			i.item_id,
			i.todo_list_id,
			COALESCE(l.band_id::text, ''),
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

	rows, err := s.db.QueryContext(ctx, query, userID, bandID)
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
			&item.BandID,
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
