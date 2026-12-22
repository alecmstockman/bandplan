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
	id             int
	reminderID     string
	bandID         *string
	userID         string
	resourceType   ReminderType
	resourceID     string
	body           string
	remindAt       time.Time
	notificationID *string
	pushSentAt     *time.Time
	attemptCount   int
	lastAttemptAt  *time.Time
	lastError      *string
	claimedAt      *time.Time
	claimedBy      *string
	sentAt         *time.Time
	failedAt       *time.Time
	cancelledAt    *time.Time
	createdAt      time.Time
	createdBy      string
	updatedAt      time.Time
	updatedBy      *string
}

type ReminderInput struct {
	BandID       *string
	UserID       string
	ResourceType ReminderType
	ResourceID   string
	EventTime    time.Time
	Recipients   []string
	RemindAt     RemindAtInput
}

type RemindAtInput struct {
	TimeOf          bool
	FiveMinBefore   bool
	ThirtyMinBefore bool
	HourBefore      bool
	DayBefore       bool
}
