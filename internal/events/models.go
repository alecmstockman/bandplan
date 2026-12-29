package events

import (
	"bandplan/internal/models"
	"bandplan/internal/reminders"
	"time"
)

type EventsPageData struct {
	CSRFToken      string
	User           models.User
	Band           models.Band
	UpcomingEvents []models.Event
	PastEvents     []models.Event
	Notifications  []models.Notification
}

type EventPageData struct {
	EventChecklists          []models.Checklist
	SeriesChecklistTemplates []models.EventChecklistTemplate
	CSRFToken                string
	BackURL                  string
	User                     models.User
	Band                     models.Band
	Event                    models.Event
	Setlists                 []models.Setlist
	TodoLists                []models.ToDoList
	Checklists               []models.Checklist
	Time                     time.Time
	Notifications            []models.Notification
	GoogleCalendarURL        string
	Attendance               []models.EventAttendance
	CurrentAttendance        *models.EventAttendance
	ConfirmedCount           int
	AttendanceCount          int
}

type EventCreatePageData struct {
	CSRFToken     string
	BackURL       string
	User          models.User
	Band          models.Band
	Setlists      []models.Setlist
	TodoLists     []models.ToDoList
	Checklists    []models.Checklist
	Notifications []models.Notification
	Invitees      EventInviteFields
}

type EventEditPageData struct {
	EventPageData
	Invitees EventInviteFields
}

type EventNotesPageData struct {
	UserID    string
	CSRFToken string
	CanEdit   bool
	Editing   bool
	Event     models.Event
}

type EventEmailShareData struct {
	CSRFToken string
	User      models.User
	Band      models.Band
	Members   []models.User
	Event     models.Event
}

type EventInviteFields struct {
	BandName string
	Members  []EventInvitee
}

type EventInvitee struct {
	models.User
	Selected bool
}

func (fields EventInviteFields) AllSelected() bool {
	for _, member := range fields.Members {
		if !member.Selected {
			return false
		}
	}
	return len(fields.Members) > 0
}

type CreateEventInput struct {
	Name string

	ImageID   string
	ImagePath string

	EventDate string
	EndDate   string
	StartTime string
	EndTime   string
	Timezone  string

	RemindAt reminders.RemindAtInput

	EventType models.EventType
	Ages      models.EventAges

	Recurrence      models.EventRecurrence
	RecurrenceCount string

	SetlistID          string
	TodoListID         string
	ChecklistTemplates []models.EventChecklistTemplate

	SetLocation        string
	LoadUpDate         string
	LoadUpTime         string
	CallTime           string
	LoadInTime         string
	LoadInInstructions string
	SoundCheckTime     string
	DoorTime           string
	SetTime            string
	SetLength          string
	LoadOutDate        string
	LoadOutTime        string

	VenueName  string
	AddressOne string
	AddressTwo string
	City       string
	State      string
	ZipCode    string

	PresaleTicketPrice string
	TicketPrice        string
	TicketLink         string

	Notes string

	LinkOneName string
	LinkOne     string
	LinkTwoName string
	LinkTwo     string

	InviteeIDs []string
}

type UpdateEventInput struct {
	CreateEventInput
	EventStatus      models.EventStatus
	RecurrenceUpdate models.EventRecurrenceUpdate
	EditAttendance   bool
}

const (
	eventImageIDMaxLength            = 36
	eventImagePathMaxLength          = 2048
	eventVenueNameMaxLength          = 120
	eventAddressMaxLength            = 150
	eventZipCodeMaxLength            = 30
	eventSetLocationMaxLength        = 120
	eventLoadInInstructionsMaxLength = 500
	eventTicketLinkMaxLength         = 250
	eventLinkNameMaxLength           = 120
	eventLinkMaxLength               = 120
	eventNotesMaxLength              = 5000
)
