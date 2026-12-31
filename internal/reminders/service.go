package reminders

import (
	"bandplan/internal/notifications"
	"bandplan/internal/realtime"
	"database/sql"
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
