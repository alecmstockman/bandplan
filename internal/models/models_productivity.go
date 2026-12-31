package models

import (
	"time"
)

type ToDoItem struct {
	ID         int
	ItemID     string
	ToDoListID string
	UserID     string
	BandID     string

	Name     string
	Position int
	Body     string

	SongID    *string
	SetlistID *string
	EventID   *string

	AssignedTo    *string
	AssigneeIDs   map[string]bool
	AssigneeLabel string
	DueDate       *time.Time
	DueTime       *time.Time
	DueTimezone   *string
	IsComplete    bool
	CompletedAt   *time.Time
	CompletedBy   *string

	CreatedAt time.Time
	CreatedBy string
	UpdatedAt time.Time
	UpdatedBy string
}

type ToDoList struct {
	ID         int
	ToDoListID string
	UserID     *string
	BandID     *string

	Name            string
	Description     *string
	IsPrimaryBand   bool
	IsPrimaryUser   bool
	Items           []ToDoItem
	IncompleteCount int
	OverdueCount    int

	SongID    *string
	SetlistID *string
	EventID   *string

	AssignedTo  *string
	DueDate     *time.Time
	DueTime     *time.Time
	DueTimezone *string
	IsComplete  bool
	CompletedAt *time.Time
	CompletedBy *string

	CreatedAt time.Time
	CreatedBy string
	UpdatedAt time.Time
	UpdatedBy string
}

type ChecklistItem struct {
	ID          int
	ItemID      string
	ChecklistID string

	Name     string
	Position int
	Body     string

	SongID    *string
	SetlistID *string
	EventID   *string

	AssignedTo  *string
	DueDate     *time.Time
	DueTime     *time.Time
	DueTimezone *string
	IsComplete  bool
	CompletedAt *time.Time
	CompletedBy *string

	CreatedAt time.Time
	CreatedBy string
	UpdatedAt time.Time
	UpdatedBy string
}

type Checklist struct {
	ID               int
	ChecklistID      string
	UserID           *string
	BandID           *string
	IsTemplate       bool
	SourceTemplateID *string

	Name           string
	Description    string
	Items          []ChecklistItem
	ItemCount      int
	CompletedCount int

	SongID    *string
	SetlistID *string
	EventID   *string

	AssignedTo  *string
	DueDate     *time.Time
	DueTime     *time.Time
	DueTimezone *string
	IsComplete  bool
	CompletedAt *time.Time
	CompletedBy *string

	CreatedAt time.Time
	CreatedBy string
	UpdatedAt time.Time
	UpdatedBy string
}
