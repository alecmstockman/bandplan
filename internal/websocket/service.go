package websocket

import (
	"bandplan/internal/models"
	"bandplan/internal/realtime"
	"context"
	"database/sql"
	"fmt"
)

type pushSender func(
	ctx context.Context,
	bandID, userID string,
	pushType models.PushNotifType,
	itemID, title, message string,
) error

type Service struct {
	store    *Store
	hub      *realtime.Hub
	sendPush pushSender
}

type Store struct {
	db *sql.DB
}

func NewService(store *Store, hub *realtime.Hub, sendPush pushSender) *Service {
	return &Service{store: store, hub: hub, sendPush: sendPush}
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) chatIDsByUserID(ctx context.Context, bandID, userID string) (map[string]bool, error) {

	query := `
		SELECT cm.chat_id
		FROM chat_members cm
		JOIN chats c
			ON c.chat_id = cm.chat_id
		WHERE cm.user_id = $1
			AND c.band_id = $2
	`

	rows, err := s.db.QueryContext(ctx, query, userID, bandID)
	if err != nil {
		return nil, fmt.Errorf("ChatMembersTableGetChatIDsByUserID - get chat ids:  %w", err)
	}

	defer rows.Close()

	chatIDs := make(map[string]bool)

	for rows.Next() {
		var chatID string

		err = rows.Scan(
			&chatID,
		)
		if err != nil {
			return nil, fmt.Errorf("ChatMembersTableGetChatIDsByUserID - scan chat id:  %w", err)
		}
		chatIDs[chatID] = true
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("ChatMembersTableGetChatIDsByUserID - iterate chat ids:  %w", err)
	}

	return chatIDs, nil
}
