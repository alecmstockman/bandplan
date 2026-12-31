package setlists

import (
	"bandplan/internal/models"
	"time"
)

type SetlistData struct {
	CSRFToken      string
	User           models.User
	Band           models.Band
	PrimarySetlist models.Setlist
	Setlists       []SetlistSummary
	Notifications  []models.Notification
}

type SetlistSummary struct {
	SetlistID   string
	BandID      string
	Name        string
	Slug        string
	SongCount   string
	Length      int
	IsPrimary   bool
	ArtworkID   string
	ArtworkPath string
	CreatedAt   time.Time
	CreatedBy   string
	UpdatedAt   time.Time
	UpdatedBy   string
}

type SetlistSongsAddPage struct {
	CSRFToken string
	User      models.User
	Band      models.Band
	Songs     []models.SongSummary
	Setlist   models.Setlist
	BackURL   string
}

type SetlistItemPage struct {
	User          models.User
	Band          models.Band
	Item          models.SetlistItem
	Title         string
	Length        int
	Type          models.SetlistItemType
	Notifications []models.Notification
}

type TransitionCreateData struct {
	CSRFToken string
	User      models.User
	Band      models.Band
	SetlistID string
}

type ReorderItem struct {
	ItemID   string `json:"itemID"`
	Position int    `json:"position"`
}

type SetlistPDFOptions struct {
	Numbered    bool
	Songs       bool
	Transitions bool
	Breaks      bool
	Length      bool
	Tempo       bool
	Key         bool
	Tuning      bool
	Capo        bool
}
