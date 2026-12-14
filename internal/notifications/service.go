package notifications

import (
	"bandplan/src/database"
	"context"
	"fmt"
)

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) Open(ctx context.Context, userID, bandID, notificationID string) (string, error) {
	notif, err := database.NotifTableMarkNotifAsRead(ctx, userID, bandID, notificationID)
	if err != nil {
		return "", fmt.Errorf("mark notification as read: %w", err)
	}

	destination, err := notificationDestination(notif, userID, bandID)
	if err != nil {
		return "", fmt.Errorf("resolve notification destination: %w", err)
	}
	return destination, nil
}
