package calendar

import (
	"bandplan/internal/models"
	"time"
)

type CalendarFeed struct {
	CalendarFeedFilters
	CalendarFeedID string
	UserID         string
	BandID         string
	BandName       string
	CreatedAt      time.Time
}

type CalendarFeedFilters struct {
	IncludeShows      bool `json:"include_shows"`
	IncludeRehearsals bool `json:"include_rehearsals"`
	IncludeOther      bool `json:"include_other"`
	IncludeTasks      bool `json:"include_tasks"`
}

type CalendarExtendedProps struct {
	MultidayPriority string             `json:"multidayPriority"`
	EventType        models.EventType   `json:"eventType"`
	EventStatus      models.EventStatus `json:"eventStatus"`
}

type CalendarEvent struct {
	ID              string                `json:"id"`
	Title           string                `json:"title"`
	Start           string                `json:"start"`
	End             string                `json:"end,omitempty"`
	URL             string                `json:"url"`
	AllDay          bool                  `json:"allDay"`
	ExtendedProps   CalendarExtendedProps `json:"extendedProps"`
	BackgroundColor string                `json:"backgroundColor,omitempty"`
	BorderColor     string                `json:"borderColor,omitempty"`
	TextColor       string                `json:"textColor,omitempty"`
}
