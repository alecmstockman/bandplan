package checklists

import (
	"bandplan/internal/notifications"
	"bandplan/src/realtime"
	"bandplan/src/services"
)

type Service struct {
	notifications *notifications.Service
	push          *services.Service
	hub           *realtime.Hub
}

func NewService(notifications *notifications.Service, push *services.Service, hub *realtime.Hub) *Service {
	return &Service{notifications: notifications, push: push, hub: hub}
}
