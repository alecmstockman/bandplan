package todos

import (
	"bandplan/internal/notifications"
	"bandplan/internal/realtime"
	"database/sql"
)

type Service struct {
	store         *Store
	notifications *notifications.Service
	hub           *realtime.Hub
}

type Store struct {
	db *sql.DB
}

func NewService(store *Store, notifications *notifications.Service, hub *realtime.Hub) *Service {
	return &Service{store: store, notifications: notifications, hub: hub}
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}
