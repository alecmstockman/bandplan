package goals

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
	notifications, err := database.NotifTableGetNotificationsByUserID(ctx, band.BandID, user.UserID)
	if err != nil {
		return models.MenuPageData{}, fmt.Errorf("load notifications: %w", err)
	}

	return models.MenuPageData{
		User:          user,
		Band:          band,
		Notifications: notifications,
	}, nil
}

func (s *Service) CreatePage(ctx context.Context, user models.User, band models.Band) (models.GoalsListCreatePageData, error) {
	data, err := s.Page(ctx, user, band)
	if err != nil {
		return models.GoalsListCreatePageData{}, err
	}

	return models.GoalsListCreatePageData{
		User:          data.User,
		Band:          data.Band,
		GoalsList:     models.GoalsList{},
		Notifications: data.Notifications,
	}, nil
}
