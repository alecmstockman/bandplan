package checklists

import (
	"bandplan/internal/notifications"
	"bandplan/internal/realtime"
)

type Service struct {
	notifications *notifications.Service
	hub           *realtime.Hub
}

func NewService(notifications *notifications.Service, hub *realtime.Hub) *Service {
	return &Service{notifications: notifications, hub: hub}
}
