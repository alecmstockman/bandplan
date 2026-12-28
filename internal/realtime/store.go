package realtime

import (
	"bandplan/internal/models"
	"context"
	"database/sql"
	"fmt"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) isChatMember(ctx context.Context, chatID, bandID, userID string) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM chat_members cm
			JOIN chats c
				ON c.chat_id = cm.chat_id
			WHERE cm.chat_id = $1
				AND cm.user_id = $2
				AND c.band_id = $3
		)
	`

	var exists bool
	err := s.db.QueryRowContext(ctx, query, chatID, userID, bandID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("ChatMembersTableUserIsMemberOfBand - check user band membership:  %w", err)
	}

	return exists, nil
}

func (s *Store) updateLastRead(ctx context.Context, chatID, messageID, bandID, userID string) error {

	query := `
		UPDATE chat_members AS cm
		SET last_read_message_id = incoming.message_id,
			last_read_at = CURRENT_TIMESTAMP
		FROM messages AS incoming
		JOIN chats AS c ON c.chat_id = incoming.chat_id AND c.band_id = incoming.band_id
		WHERE cm.chat_id = $1
			AND incoming.message_id = $2
			AND c.band_id = $3
			AND cm.user_id = $4
			AND incoming.chat_id = cm.chat_id
			AND (
				cm.last_read_message_id IS NULL
				OR EXISTS (
					SELECT 1
					FROM messages AS previous
					WHERE previous.message_id = cm.last_read_message_id
						AND (previous.created_at, previous.id) < (incoming.created_at, incoming.id)
				)
			)
	`

	_, err := s.db.ExecContext(ctx, query, chatID, messageID, bandID, userID)
	if err != nil {
		return fmt.Errorf("ChatMembersTableUpdateLastRead - update last read message: %w", err)
	}
	return nil
}

func (s *Store) createMessage(ctx context.Context, bandID, userID, userName, chatID, messageID, body, replyToMessageID, timeZone string) (models.Message, error) {

	var message models.Message

	query := `
		WITH reply_target AS (
			SELECT message_id
			FROM messages
			WHERE message_id = NULLIF($6, '')
				AND chat_id = $3
				AND band_id = $1
		),
		inserted AS (
			INSERT INTO messages(
				band_id,
				user_id,
				chat_id,
				message_id,
				body,
				reply_to_message_id
			)
			SELECT $1, $2, $3, $4, $5, NULLIF($6, '')
			WHERE $6 = ''
				OR EXISTS (SELECT 1 FROM reply_target)
			RETURNING id, message_id, band_id, user_id, chat_id, body,
				reply_to_message_id, created_at
		)
		SELECT
			i.id,
			i.message_id,
			i.band_id,
			i.user_id,
			i.chat_id,
			i.body,
			i.reply_to_message_id,
			COALESCE(reply_user.name, ''),
			COALESCE(reply_message.body, ''),
			i.created_at
		FROM inserted i
		LEFT JOIN messages reply_message
			ON reply_message.message_id = i.reply_to_message_id
		LEFT JOIN users reply_user
			ON reply_user.user_id = reply_message.user_id
	`
	err := s.db.QueryRowContext(
		ctx,
		query,
		bandID,
		userID,
		chatID,
		messageID,
		body,
		replyToMessageID,
	).Scan(
		&message.ID,
		&message.MessageID,
		&message.BandID,
		&message.UserID,
		&message.ChatID,
		&message.Body,
		&message.ReplyToMessageID,
		&message.ReplyToUserName,
		&message.ReplyToBody,
		&message.CreatedAt,
	)
	if err != nil {
		return models.Message{}, fmt.Errorf("MessagesTableCreateMessage - create:  %w", err)
	}
	message.UserName = userName

	return message, nil
}
