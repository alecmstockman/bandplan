package reminders

import (
	"bandplan/internal/notifications"
	"bandplan/internal/realtime"
	"context"
	"database/sql"

	"github.com/google/uuid"
)

type Service struct {
	store         *Store
	hub           *realtime.Hub
	notifications *notifications.Service
}

type Store struct {
	db *sql.DB
}

func NewService(store *Store, hub *realtime.Hub, notifications *notifications.Service) *Service {
	return &Service{store: store, hub: hub, notifications: notifications}
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Service) CreateReminder(ctx context.Context, reminder ReminderInput) error {

	data := Reminder{
		ReminderID:   uuid.NewString(),
		BandID:       reminder.BandID,
		UserID:       reminder.UserID,
		ResourceType: reminder.ResourceType,
		ResourceID:   uuid.NewString(),
		Body:         reminder.ResourceName,
	}

	err := s.RemindersTableCreateReminder(ctx, data)
	if err != nil {
		return err
	}

	return nil
}
