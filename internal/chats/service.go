package chats

import (
	"bandplan/internal/database"
	"bandplan/internal/images"
	"bandplan/internal/models"
	"context"
	"database/sql"
)

type Service struct {
	store   *Store
	artwork *images.Service
}

type Store struct {
	db *sql.DB
}

func NewService(store *Store, artwork *images.Service) *Service {
	return &Service{store: store, artwork: artwork}
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) chatForMember(ctx context.Context, chatID, bandID, userID string) (models.Chat, error) {
	return database.ChatsTableGetChatByChatIDForMember(ctx, s.db, chatID, bandID, userID)
}

func (s *Store) chatMembers(ctx context.Context, chatID string) ([]models.User, error) {
	return database.ChatMembersTableGetMembersByChatID(ctx, s.db, chatID)
}

func (s *Store) bandMembers(ctx context.Context, bandID string) ([]models.User, error) {
	return database.BandMembersGetMembersByBandID(ctx, s.db, bandID)
}

func (s *Store) notifications(ctx context.Context, bandID, userID string) ([]models.Notification, error) {
	return database.NotifTableGetNotificationsByUserID(ctx, s.db, bandID, userID)
}
