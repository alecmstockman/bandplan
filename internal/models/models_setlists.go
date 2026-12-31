package models

import "time"

type SetlistPage struct {
	CSRFToken     string
	User          User
	Band          Band
	Members       []User
	Setlist       Setlist
	BackURL       string
	Notifications []Notification
}

type Setlist struct {
	ID          int
	SetlistID   string
	BandID      string
	Name        string
	Slug        string
	Explicit    bool
	Notes       string
	ArtworkID   string
	ArtworkPath string
	IsPrimary   bool
	Items       []SetlistItem
	SongIDs     []string
	CreatedAt   time.Time
	CreatedBy   string
	UpdatedAt   time.Time
	UpdatedBy   string
}

type SetlistItemType string

const (
	SetlistItemSong       SetlistItemType = "song"
	SetlistItemTransition SetlistItemType = "transition"
	SetlistItemBreak      SetlistItemType = "break"
)

type SetlistItem struct {
	ID        string
	SetlistID string
	ItemType  SetlistItemType
	ItemID    string
	Position  int

	PauseAfterSeconds int

	Song       *Song
	Transition *Transition
	Break      *Break

	CreatedAt time.Time
	CreatedBy string
	UpdatedAt time.Time
	UpdatedBy string
}
