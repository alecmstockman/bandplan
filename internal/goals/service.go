package goals

import (
	"bandplan/internal/database"
	"bandplan/internal/models"
	"context"
	"database/sql"
	"fmt"
)

type Service struct {
	store *Store
}

type Store struct {
	db *sql.DB
}

func NewService(store *Store) *Service {
	return &Service{store: store}
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) notifications(ctx context.Context, bandID, userID string) ([]models.Notification, error) {
	return database.NotifTableGetNotificationsByUserID(ctx, s.db, bandID, userID)
}

func (s *Service) Page(ctx context.Context, user models.User, band models.Band) (models.MenuPageData, error) {
	notifications, err := s.store.notifications(ctx, band.BandID, user.UserID)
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
