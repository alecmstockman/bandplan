package calendar

import (
	"bandplan/internal/models"
	"net/url"
	"strings"
	"time"
)

func datePart(value string) string {
	date, _, _ := strings.Cut(value, "T")
	return date
}

func calendarEventFromTodoItem(task models.ToDoItem) CalendarEvent {

	ce := CalendarEvent{
		ID:              task.ItemID,
		Title:           "Task: " + task.Name,
		BackgroundColor: "#1D4ED8",
		BorderColor:     "#93C5FD",
		TextColor:       "#FCFCFC",
		ExtendedProps: CalendarExtendedProps{
			MultidayPriority: "1",
			EventType:        "task",
			EventStatus:      "active",
		},
	}

	location := time.UTC
	if task.DueTimezone != nil {
		if taskLocation, err := time.LoadLocation(*task.DueTimezone); err == nil {
			location = taskLocation
		}
	}

	if task.DueDate != nil {
		if task.DueTime != nil {
			dueAt := time.Date(
				task.DueDate.Year(),
				task.DueDate.Month(),
				task.DueDate.Day(),
				task.DueTime.Hour(),
				task.DueTime.Minute(),
				task.DueTime.Second(),
				task.DueTime.Nanosecond(),
				location,
			)
			ce.Start = dueAt.Format(time.RFC3339)
		} else {
			ce.Start = task.DueDate.Format("2006-01-02")
			ce.AllDay = true
		}
	}

	query := url.Values{}
	query.Set("item-id", task.ItemID)
	query.Set("list-id", task.ToDoListID)
	query.Set("return", "calendar")
	ce.URL = "/todo/item/page?" + query.Encode()

	return ce
}

func calendarEventFromTodoList(list models.ToDoList) CalendarEvent {

	ce := CalendarEvent{
		ID:              list.ToDoListID,
		Title:           "List: " + list.Name,
		BackgroundColor: "#1D4ED8",
		BorderColor:     "#93C5FD",
		TextColor:       "#FCFCFC",
		ExtendedProps: CalendarExtendedProps{
			MultidayPriority: "1",
			EventType:        "todo-list",
			EventStatus:      "active",
		},
	}

	location := time.UTC
	if list.DueTimezone != nil {
		if taskLocation, err := time.LoadLocation(*list.DueTimezone); err == nil {
			location = taskLocation
		}
	}

	if list.DueDate != nil {
		if list.DueTime != nil {
			dueAt := time.Date(
				list.DueDate.Year(),
				list.DueDate.Month(),
				list.DueDate.Day(),
				list.DueTime.Hour(),
				list.DueTime.Minute(),
				list.DueTime.Second(),
				list.DueTime.Nanosecond(),
				location,
			)
			ce.Start = dueAt.Format(time.RFC3339)
		} else {
			ce.Start = list.DueDate.Format("2006-01-02")
			ce.AllDay = true
		}
	}

	query := url.Values{}
	query.Set("item-id", list.ToDoListID)
	query.Set("list-id", list.ToDoListID)
	query.Set("return", "calendar")
	ce.URL = "/todo/item/page?" + query.Encode()

	return ce
}

func calendarHolidays(start, end time.Time) []CalendarEvent {
	var events []CalendarEvent

	for year := start.Year() - 1; year <= end.Year()+1; year++ {
		fixed := func(month time.Month, day int) time.Time {
			return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
		}
		nth := func(month time.Month, weekday time.Weekday, week int) time.Time {
			first := fixed(month, 1)
			offset := (int(weekday) - int(first.Weekday()) + 7) % 7
			return first.AddDate(0, 0, offset+7*(week-1))
		}
		add := func(title string, date time.Time) {
			if date.Before(start) || !date.Before(end) {
				return
			}
			day := date.Format(time.DateOnly)
			events = append(events, CalendarEvent{
				ID:              "holiday:" + day + ":" + title,
				Title:           title,
				Start:           day,
				AllDay:          true,
				BackgroundColor: "transparent",
				BorderColor:     "transparent",
				TextColor:       "var(--text-primary)",
				ExtendedProps: CalendarExtendedProps{
					EventType: "holiday",
				},
			})
		}
		addFixed := func(title string, month time.Month, day int) {
			date := fixed(month, day)
			add(title, date)
			switch date.Weekday() {
			case time.Saturday:
				add(title+" (Observed)", date.AddDate(0, 0, -1))
			case time.Sunday:
				add(title+" (Observed)", date.AddDate(0, 0, 1))
			}
		}

		addFixed("New Year's Day", time.January, 1)
		if year >= 1986 {
			add("Martin Luther King Jr. Day", nth(time.January, time.Monday, 3))
		}
		add("Washington's Birthday", nth(time.February, time.Monday, 3))
		mayEnd := fixed(time.May, 31)
		add("Memorial Day", mayEnd.AddDate(0, 0, -(int(mayEnd.Weekday())+6)%7))
		if year >= 2021 {
			addFixed("Juneteenth", time.June, 19)
		}
		addFixed("Independence Day", time.July, 4)
		add("Labor Day", nth(time.September, time.Monday, 1))
		add("Columbus Day", nth(time.October, time.Monday, 2))
		addFixed("Veterans Day", time.November, 11)
		add("Thanksgiving Day", nth(time.November, time.Thursday, 4))
		addFixed("Christmas Day", time.December, 25)
		add("New Year's Eve", fixed(time.December, 31))
	}
	return events
}
