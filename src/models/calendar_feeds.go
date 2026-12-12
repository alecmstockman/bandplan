package models

import "time"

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
