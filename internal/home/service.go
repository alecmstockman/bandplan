package home

import (
	"bandplan/internal/database"
	"bandplan/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"

	"golang.org/x/sync/errgroup"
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

func (s *Service) nextTasks(ctx context.Context, user models.User, band models.Band) ([]models.ToDoItem, error) {
	return s.store.nextTasks(ctx, band.BandID, user.UserID)
}

func (s *Service) Page(ctx context.Context, user models.User, band models.Band) (models.HomePageData, error) {

	var (
		messages      []models.Message
		event         models.Event
		todoItems     []models.ToDoItem
		notifications []models.Notification
	)

	group, groupCTX := errgroup.WithContext(ctx)

	group.Go(func() error {
		result, err := s.store.recentChats(groupCTX, band.BandID, user.UserID)
		if err != nil {
			return fmt.Errorf("load recent chats: %w", err)
		}

		messages = result
		return nil
	})

	group.Go(func() error {
		result, err := s.store.nextEvent(groupCTX, band.BandID, user.UserID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("load next event: %w", err)
		}

		event = result
		return nil
	})

	group.Go(func() error {
		result, err := s.nextTasks(groupCTX, user, band)
		if err != nil {
			return fmt.Errorf("load next tasks: %w", err)
		}

		todoItems = result
		return nil
	})

	group.Go(func() error {
		result, err := s.store.notifications(groupCTX, band.BandID, user.UserID)
		if err != nil {
			return fmt.Errorf("load notifications: %w", err)
		}

		notifications = result
		return nil
	})

	if err := group.Wait(); err != nil {
		return models.HomePageData{}, err
	}

	data := models.HomePageData{
		User:          user,
		Band:          band,
		Event:         event,
		Messages:      messages,
		ToDoItems:     todoItems,
		Notifications: notifications,
	}

	return data, nil
}
