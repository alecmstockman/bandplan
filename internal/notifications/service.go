package notifications

import (
	"bandplan/internal/database"
	"context"
	"fmt"
)

type PushPresenceChecker interface {
	IsActive(userID, endpoint string) bool
}

type Service struct {
	pushPresence PushPresenceChecker
}

func NewService(pushPresence PushPresenceChecker) *Service {
	return &Service{pushPresence: pushPresence}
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
