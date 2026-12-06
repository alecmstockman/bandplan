package handlers

import (
	"bandplan/src/models"
	"time"
)

func calendarHolidays(start, end time.Time) []models.CalendarEvent {
	var events []models.CalendarEvent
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
			events = append(events, models.CalendarEvent{
				ID:              "holiday:" + day + ":" + title,
				Title:           title,
				Start:           day,
				AllDay:          true,
				BackgroundColor: "transparent",
				BorderColor:     "transparent",
				TextColor:       "var(--text-primary)",
				ExtendedProps: models.CalendarExtendedProps{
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
