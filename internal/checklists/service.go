package checklists

import (
	"bandplan/internal/notifications"
	"bandplan/internal/realtime"
	"database/sql"
)

type Service struct {
	notifications *notifications.Service
	hub           *realtime.Hub
	store         *Store
}

type Store struct {
	db *sql.DB
}

func NewService(notifications *notifications.Service, hub *realtime.Hub, store *Store) *Service {
	return &Service{notifications: notifications, hub: hub, store: store}
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}
