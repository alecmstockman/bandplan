package websocket

import (
	"bandplan/internal/models"
	"bandplan/internal/realtime"
	"context"
)

type pushSender func(
	ctx context.Context,
	bandID, userID string,
	pushType models.PushNotifType,
	itemID, title, message string,
) error

type Service struct {
	hub      *realtime.Hub
	sendPush pushSender
}

func NewService(hub *realtime.Hub, sendPush pushSender) *Service {
	return &Service{hub: hub, sendPush: sendPush}
}
