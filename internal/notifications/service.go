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

func (s *Service) Open(ctx context.Context, bandID, userID, notificationID string) (string, error) {
	notif, err := database.NotifTableMarkNotifAsRead(ctx, bandID, userID, notificationID)
	if err != nil {
		return "", fmt.Errorf("mark notification as read: %w", err)
	}

	destination, err := notificationDestination(notif, bandID, userID)
	if err != nil {
		return "", fmt.Errorf("resolve notification destination: %w", err)
	}
	return destination, nil
}
