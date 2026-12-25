package reminders

import "time"

type ReminderType string

const (
	ReminderEvent         ReminderType = "event"
	ReminderTodoList      ReminderType = "todo_list"
	ReminderTodoItem      ReminderType = "todo_item"
	ReminderChecklist     ReminderType = "checklist"
	ReminderChecklistItem ReminderType = "checklist_item"
	ReminderSong          ReminderType = "song"
	ReminderSetlist       ReminderType = "setlist"
)

type Reminder struct {
	ID             int
	ReminderID     string
	BandID         *string
	UserID         string
	ResourceType   ReminderType
	ResourceID     string
	Body           string
	RemindAt       time.Time
	NotificationID *string
	PushSentAt     *time.Time
	AttemptCount   int
	LastAttemptAt  *time.Time
	LastError      *string
	ClaimedAt      *time.Time
	ClaimedBy      *string
	SentAt         *time.Time
	FailedAt       *time.Time
	CancelledAt    *time.Time
	CreatedAt      time.Time
	CreatedBy      string
	UpdatedAt      time.Time
	UpdatedBy      *string
}

type ReminderInput struct {
	BandID       *string
	UserID       string
	ResourceType ReminderType
	ResourceID   string
	ResourceName string
}

type RemindAtInput struct {
	TimeOf          bool
	FiveMinBefore   bool
	ThirtyMinBefore bool
	HourBefore      bool
	DayBefore       bool
}
