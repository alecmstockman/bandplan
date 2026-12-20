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

type Service struct{}

func NewService() *Service {
	return &Service{}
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
		result, err := database.ChatsTableGetThreeRecentChats(groupCTX, band.BandID, user.UserID)
		if err != nil {
			return fmt.Errorf("load recent chats: %w", err)
		}

		messages = result
		return nil
	})

	group.Go(func() error {
		result, err := database.EventsTableGetNextEvent(groupCTX, band.BandID, user.UserID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("load next event: %w", err)
		}

		event = result
		return nil
	})

	group.Go(func() error {
		result, err := database.TodoItemsTableGetNextItemsByUser(groupCTX, band.BandID, user.UserID)
		if err != nil {
			return fmt.Errorf("load next tasks: %w", err)
		}

		todoItems = result
		return nil
	})

	group.Go(func() error {
		result, err := database.NotifTableGetNotificationsByUserID(groupCTX, band.BandID, user.UserID)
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
