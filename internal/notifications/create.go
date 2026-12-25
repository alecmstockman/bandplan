package notifications

import (
	"bandplan/internal/database"
	"bandplan/internal/models"
	"context"

	"github.com/google/uuid"
)

func (s *Service) CreateBandNotification(ctx context.Context, notification models.Notification) ([]string, error) {

	notID := uuid.New().String()

	notification.NotificationID = notID

	userIDs, err := database.NotifTableCreateBandNotification(ctx, notification)
	if err != nil {
		return nil, err
	}

	return userIDs, nil
}

func (s *Service) CreateMemberNotifications(ctx context.Context, notification models.Notification, recipientIDs []string) ([]string, error) {
	return database.NotifTableCreateMemberNotifications(ctx, notification, recipientIDs)
}

func (s *Service) CreateReminderNotifications(ctx context.Context, notification models.Notification, recipientIDs []string) ([]models.ReminderNotificationResult, error) {
	return database.NotifTableCreateReminderNotifications(ctx, notification, recipientIDs)
}

func (s *Service) CreateUserNotification(ctx context.Context, notification models.Notification) (string, error) {

	notID := uuid.New().String()

	notification.NotificationID = notID

	userID, err := database.NotifTableCreateUserNotification(ctx, notification)
	if err != nil {
		return "", err
	}

	return userID, nil
}
