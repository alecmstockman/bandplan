package models

import "time"

type SongDownloadData struct {
	CSRFToken     string
	User          User
	Band          Band
	Notifications []Notification
}

type SongImportFormData struct {
	Song
	ITunesTrackID int64
}

type TransitionCreateData struct {
	CSRFToken string
	User      User
	Band      Band
	SetlistID string
}

type SongPageData struct {
	CSRFToken     string
	BackURL       string
	User          User
	Band          Band
	Song          Song
	Setlists      []Setlist
	Notifications []Notification
}

type TransitionPageData struct {
	CSRFToken     string
	SetlistID     string
	BackURL       string
	User          User
	Band          Band
	Transition    Transition
	Notifications []Notification
}

type BreakPageData struct {
	CSRFToken     string
	SetlistID     string
	BackURL       string
	User          User
	Band          Band
	Break         Break
	Notifications []Notification
}

type SongTextPageData struct {
	Editing   bool
	CanEdit   bool
	CSRFToken string
	SongID    string
	SongTitle string
	Field     string
	Label     string
	Value     string
}

type ReorderRequest struct {
	SetlistID string        `json:"setlistID"`
	Order     []ReorderItem `json:"order"`
}

type ReorderItem struct {
	ItemID   string `json:"itemID"`
	Position int    `json:"position"`
}

type SetlistData struct {
	CSRFToken      string
	User           User
	Band           Band
	PrimarySetlist Setlist
	Setlists       []SetlistSummary
	Notifications  []Notification
}

type SetlistEmailData struct {
	User    User
	Band    Band
	Emails  []string
	Setlist Setlist
}

type ArtworkPreviewData struct {
	ArtworkID  string
	PreviewURL string
	IsEdit     bool
}

type SongSummary struct {
	ID            int
	SongID        string
	BandID        string
	ITunesTrackID *int64

	Title string

	AlbumTitle string
	AlbumID    string
	AlbumSlug  string

	ArtistName string
	ArtistID   string
	ArtistSlug string

	ArtworkID   string
	ArtworkPath string

	RecordingBPM  int
	LiveBPM       int
	OriginalKey   string
	LiveKey       string
	LengthSeconds int
}

type Song struct {
	ID            int
	SongID        string
	BandID        string
	ITunesTrackID *int64

	Title     string
	TitleSlug string

	AlbumTitle string
	AlbumID    string
	AlbumSlug  string

	ArtistName string
	ArtistID   string
	ArtistSlug string

	ArtworkID   string
	ArtworkPath string
	ReleaseDate time.Time
	Genre       string

	RecordingBPM  int
	LiveBPM       int
	TimeSignature string
	OriginalKey   string
	LiveKey       string
	Tuning        string
	Capo          string
	LengthSeconds int

	Status    string
	Explicit  bool
	IsCover   bool
	Chords    string
	ChartLink string

	SpotifyLink     string
	AppleMusicLink  string
	YouTubeLink     string
	AmazonMusicLink string
	PandoraLink     string
	DeezerLink      string
	TidalLink       string
	OtherLink       string

	Lyrics      string
	Description string
	Notes       string

	CreatedAt time.Time
	CreatedBy string
	UpdatedAt time.Time
	UpdatedBy string
}

type Transition struct {
	ID           int
	TransitionID string
	BandID       string

	Title string
	Slug  string

	LengthSeconds int
	BPM           int
	TimeSignature string
	Key           string
	Tuning        string
	Capo          string

	Explicit  bool
	Chords    string
	ChartLink string

	LinkOne   string
	LinkTwo   string
	LinkThree string

	Lyrics string
	Notes  string

	CreatedAt time.Time
	CreatedBy string
	UpdatedAt time.Time
	UpdatedBy string
}

type Break struct {
	ID      int
	BreakID string
	BandID  string
	Title   string
	Slug    string

	Notes         string
	LengthSeconds int

	LinkOne string
	LinkTwo string

	CreatedAt time.Time
	CreatedBy string
	UpdatedAt time.Time
	UpdatedBy string
}
