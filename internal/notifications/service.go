package notifications

import (
	"context"
	"database/sql"
	"fmt"
)

type PushPresenceChecker interface {
	IsActive(userID, endpoint string) bool
}

type Service struct {
	pushPresence PushPresenceChecker
	store        *Store
}

type Store struct {
	db *sql.DB
}

func NewService(pushPresence PushPresenceChecker, store *Store) *Service {
	return &Service{pushPresence: pushPresence, store: store}
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Service) Open(ctx context.Context, bandID, userID, notificationID string) (string, error) {
	notif, err := s.store.markAsRead(ctx, bandID, userID, notificationID)
	if err != nil {
		return "", fmt.Errorf("mark notification as read: %w", err)
	}

	destination, err := s.notificationDestination(ctx, notif, bandID, userID)
	if err != nil {
		return "", fmt.Errorf("resolve notification destination: %w", err)
	}
	return destination, nil
}
