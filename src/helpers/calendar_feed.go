package helpers

import (
	"bandplan/src/models"
	"bytes"
	"fmt"
	"strings"
	"time"

	ics "github.com/arran4/golang-ical"
)

// Recurring events are already materialized as individual rows in Bandplan.
// Export each occurrence with its persistent ID instead of adding an RRULE.
func BuildCalendarFeed(feed models.CalendarFeed, events []models.Event, tasks []models.ToDoItem) ([]byte, error) {
	calendar := ics.NewCalendar()
	calendar.SetProductId("-//Bandplan//Calendar Subscription//EN")
	calendar.SetCalscale("GREGORIAN")
	calendar.SetXWRCalName(feed.BandName + " — Bandplan")

	for _, event := range events {
		include := feed.IncludeOther
		switch event.EventType {
		case models.EventTypeShow, models.EventTypeGig, models.EventTypeFestival:
			include = feed.IncludeShows
		case models.EventTypeRehearsal, models.EventTypePractice:
			include = feed.IncludeRehearsals
		}
		if !include {
			continue
		}
		entry := calendar.AddEvent("event-" + event.EventID + "@bandplan")
		setCalendarFeedMetadata(entry, event.Name, event.CreatedAt, event.UpdatedAt)
		location := strings.Trim(strings.Join([]string{event.Location, event.Address}, ", "), ", ")
		if location != "" {
			entry.SetLocation(location)
		}
		if event.EventStatus == models.EventStatusCancelled {
			entry.SetStatus(ics.ObjectStatusCancelled)
		} else {
			entry.SetStatus(ics.ObjectStatusConfirmed)
		}

		if event.StartTime == nil && event.EndTime == nil {
			entry.SetAllDayStartAt(event.EventDate)
			end := event.EventDate.AddDate(0, 0, 1)
			if event.EndDate != nil && !event.EndDate.Before(event.EventDate) {
				end = event.EndDate.AddDate(0, 0, 1)
			}
			entry.SetAllDayEndAt(end)
			continue
		}

		start := event.StartTime
		if start == nil {
			location, err := time.LoadLocation(event.Timezone)
			if err != nil {
				return nil, fmt.Errorf("event %s has an invalid timezone: %w", event.EventID, err)
			}
			midnight := time.Date(event.EventDate.Year(), event.EventDate.Month(), event.EventDate.Day(), 0, 0, 0, 0, location)
			start = &midnight
		}
		entry.SetStartAt(start.UTC())
		if event.EndTime != nil && event.EndTime.After(*start) {
			entry.SetEndAt(event.EndTime.UTC())
		} else if event.EndTime == nil && event.EndDate != nil {
			location, err := time.LoadLocation(event.Timezone)
			if err != nil {
				return nil, fmt.Errorf("event %s has an invalid timezone: %w", event.EventID, err)
			}
			end := time.Date(event.EndDate.Year(), event.EndDate.Month(), event.EndDate.Day()+1, 0, 0, 0, 0, location)
			if end.After(*start) {
				entry.SetEndAt(end.UTC())
			}
		}
	}

	if feed.IncludeTasks {
		for _, task := range tasks {
			if task.DueDate == nil {
				continue
			}
			entry := calendar.AddEvent("task-" + task.ItemID + "@bandplan")
			setCalendarFeedMetadata(entry, task.Name, task.CreatedAt, task.UpdatedAt)
			entry.SetStatus(ics.ObjectStatusConfirmed)
			if task.DueTime == nil {
				entry.SetAllDayStartAt(*task.DueDate)
				entry.SetAllDayEndAt(task.DueDate.AddDate(0, 0, 1))
				continue
			}
			location := time.UTC
			if task.DueTimezone != nil && *task.DueTimezone != "" {
				var err error
				location, err = time.LoadLocation(*task.DueTimezone)
				if err != nil {
					return nil, fmt.Errorf("task %s has an invalid timezone: %w", task.ItemID, err)
				}
			}
			dueAt := time.Date(task.DueDate.Year(), task.DueDate.Month(), task.DueDate.Day(),
				task.DueTime.Hour(), task.DueTime.Minute(), task.DueTime.Second(), 0, location)
			entry.SetStartAt(dueAt.UTC())
		}
	}

	var result bytes.Buffer
	if err := calendar.SerializeTo(&result); err != nil {
		return nil, fmt.Errorf("serialize calendar feed: %w", err)
	}
	return result.Bytes(), nil
}

func setCalendarFeedMetadata(event *ics.VEvent, name string, createdAt, updatedAt time.Time) {
	event.SetSummary(name)
	event.SetCreatedTime(createdAt.UTC())
	event.SetDtStampTime(updatedAt.UTC())
	event.SetLastModifiedAt(updatedAt.UTC())
}
