package members

import (
	"bandplan/internal/database"
	"bandplan/internal/models"
	"context"
	"database/sql"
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

func (s *Store) bandMembers(ctx context.Context, bandID string) ([]models.User, error) {
	return database.BandMembersGetMembersByBandID(ctx, s.db, bandID)
}

func (s *Store) notifications(ctx context.Context, bandID, userID string) ([]models.Notification, error) {
	return database.NotifTableGetNotificationsByUserID(ctx, s.db, bandID, userID)
}
