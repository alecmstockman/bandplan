package calendar

import (
	"bandplan/internal/database"
	"bandplan/internal/models"
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"
)

var (
	errLoadCalendarTasks     = errors.New("unable to load calendar tasks")
	errLoadCalendarTodoLists = errors.New("unable to load calendar todo lists")
)

func (s *Service) loadCalendarPage(ctx context.Context, bandID, userID string) (models.MenuPageData, error) {

	notifications, err := database.NotifTableGetNotificationsByUserID(ctx, s.store.db, bandID, userID)
	if err != nil {
		return models.MenuPageData{}, err
	}

	data := models.MenuPageData{
		Notifications: notifications,
	}

	return data, nil
}

func (s *Service) loadCalendarEvents(ctx context.Context, bandID, userID string) ([]CalendarEvent, error) {

	events, err := s.store.EventsTableGetAllCalendarEventsByBandIDAndUserID(ctx, bandID, userID)
	if err != nil {
		return nil, fmt.Errorf("unable to load calendar events: %w", err)
	}

	tasks, err := s.store.todoItemsByDueDate(ctx, bandID, userID)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errLoadCalendarTasks, err)
	}

	lists, err := s.store.todoListsByDueDate(ctx, bandID, userID)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errLoadCalendarTodoLists, err)
	}

	calendarEvents := make([]CalendarEvent, 0, len(events)+len(tasks)+len(lists))

	for _, event := range events {
		ce := CalendarEvent{
			ID:    event.EventID,
			Title: event.Name,
		}

		location, err := time.LoadLocation(event.Timezone)
		if err != nil {
			location = time.UTC
		}

		if event.StartTime != nil {
			ce.Start = event.StartTime.Format(time.RFC3339)
		} else if event.EndTime != nil {
			startOfDay, _ := time.ParseInLocation("2006-01-02", event.EventDate.Format("2006-01-02"), location)
			ce.Start = startOfDay.Format(time.RFC3339)
		} else {
			ce.Start = event.EventDate.Format("2006-01-02")
			ce.AllDay = true
		}

		if event.EndTime != nil {
			ce.End = event.EndTime.Format(time.RFC3339)
		} else if event.EndDate != nil {
			exclusiveEnd := event.EndDate.AddDate(0, 0, 1)
			if ce.AllDay {
				ce.End = exclusiveEnd.Format("2006-01-02")
			} else {
				endOfRange, _ := time.ParseInLocation("2006-01-02", exclusiveEnd.Format("2006-01-02"), location)
				ce.End = endOfRange.Format(time.RFC3339)
			}
		}

		switch event.EventType {
		case models.EventTypeShow, models.EventTypeGig, models.EventTypeFestival:
			ce.BackgroundColor = "#166534"
		case models.EventTypeRehearsal, models.EventTypePractice:
			ce.BackgroundColor = "#0F766E"
		case models.EventTypeUnavailable:
			ce.BackgroundColor = "#B91C1C"
		case models.EventTypeOther:
			ce.BackgroundColor = "#854D0E"
		case models.EventTypeWriting:
			ce.BackgroundColor = "#6D28D9"
		case models.EventTypeRecording:
			ce.BackgroundColor = "#C2410C"
		case models.EventTypePhotos, models.EventTypeMeeting, models.EventTypePress:
			ce.BackgroundColor = "#A21CAF"
		default:
			ce.BackgroundColor = "#475569"
		}
		ce.BorderColor = ce.BackgroundColor
		ce.TextColor = "#fcfcfc"

		ce.URL = fmt.Sprintf(
			"/event?event-id=%s&return=calendar",
			event.EventID,
		)
		ce.ExtendedProps = CalendarExtendedProps{
			MultidayPriority: "1",
			EventType:        event.EventType,
			EventStatus:      event.EventStatus,
		}

		calendarEvents = append(calendarEvents, ce)

	}

	for _, task := range tasks {
		calendarEvents = append(calendarEvents, calendarEventFromTodoItem(task))
	}

	for _, list := range lists {
		entry := calendarEventFromTodoItem(models.ToDoItem{
			ItemID:      "todo-list:" + list.ToDoListID,
			Name:        list.Name,
			DueDate:     list.DueDate,
			DueTime:     list.DueTime,
			DueTimezone: list.DueTimezone,
		})
		entry.Title = "List: " + list.Name
		entry.URL = "/todo?todo-id=" + url.QueryEscape(list.ToDoListID)
		if list.IsComplete {
			entry.ExtendedProps.EventStatus = "completed"
		}
		calendarEvents = append(calendarEvents, entry)
	}

	return calendarEvents, nil
}
