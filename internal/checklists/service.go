package checklists

import (
	"bandplan/src/realtime"
	"bandplan/src/services"
)

type Service struct {
	notifications *services.Service
	hub           *realtime.Hub
}

func NewService(notifications *services.Service, hub *realtime.Hub) *Service {
	return &Service{notifications: notifications, hub: hub}
}
