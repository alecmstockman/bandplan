package promotion

import (
	"bandplan/internal/database"
	"bandplan/internal/models"
	"context"
	"fmt"
)

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) Page(ctx context.Context, user models.User, band models.Band) (models.MenuPageData, error) {
	notifications, err := database.NotifTableGetNotificationsByUserID(ctx, user.UserID, band.BandID)
	if err != nil {
		return models.MenuPageData{}, fmt.Errorf("load notifications: %w", err)
	}

	return models.MenuPageData{
		User:          user,
		Band:          band,
		Notifications: notifications,
	}, nil
}
