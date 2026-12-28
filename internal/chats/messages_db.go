package chats

import (
	"bandplan/internal/models"
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
)

func (s *Store) getChatMessages(ctx context.Context, chatID, bandID, userID string) ([]models.Message, error) {

	query := `
		WITH latest_messages AS (
			SELECT *
			FROM messages
			WHERE chat_id = $1
			AND band_id = $2
			ORDER BY created_at DESC, id DESC
			LIMIT 200
		)
		SELECT
			m.id,
			m.message_id,
			m.band_id,
			m.user_id,
			COALESCE(users.profile_image_path, ''),
			users.name,
			m.body,
			m.created_at,
			m.reply_to_message_id,
			COALESCE(reply_user.name, ''),
			COALESCE(reply_message.body, ''),
			COALESCE(r.reactions, '[]'::json) AS reactions
		FROM latest_messages m
		JOIN users
			ON m.user_id = users.user_id
		JOIN chats c
			ON c.chat_id = m.chat_id
			AND c.band_id = m.band_id
		JOIN chat_members cm
			ON cm.chat_id = c.chat_id
			AND cm.user_id = $3
		LEFT JOIN messages reply_message
			ON reply_message.message_id = m.reply_to_message_id
			AND reply_message.chat_id = m.chat_id
			AND reply_message.band_id = m.band_id
		LEFT JOIN users reply_user
			ON reply_user.user_id = reply_message.user_id
		LEFT JOIN LATERAL (
			SELECT json_agg(
				json_build_object(
					'reaction_id', mr.reaction_id,
					'user_id', mr.user_id,
					'reaction', mr.reaction,
					'created_at', mr.created_at
				)
				ORDER BY mr.created_at
			) AS reactions
			FROM message_reactions mr
			WHERE mr.message_id = m.message_id
		) r ON true
		ORDER BY m.created_at ASC, m.id ASC
	`

	rows, err := s.db.QueryContext(ctx, query, chatID, bandID, userID)
	if err != nil {
		return nil, fmt.Errorf("getChatMessages - query:  %w", err)
	}
	defer rows.Close()

	var messages []models.Message
	var message models.Message
	var reactionsJSON []byte

	for rows.Next() {
		err := rows.Scan(
			&message.ID,
			&message.MessageID,
			&message.BandID,
			&message.UserID,
			&message.ProfileImagePath,
			&message.UserName,
			&message.Body,
			&message.CreatedAt,
			&message.ReplyToMessageID,
			&message.ReplyToUserName,
			&message.ReplyToBody,
			&reactionsJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("getChatMessages - scan:  %w", err)
		}
		err = json.Unmarshal(reactionsJSON, &message.Reactions)
		if err != nil {
			return nil, fmt.Errorf("getChatMessages - unmarshal:  %w", err)
		}
		messages = append(messages, message)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("getChatMessages - rows:  %w", err)
	}

	return messages, nil
}

func (s *Store) toggleMessageReaction(ctx context.Context, messageID, bandID, userID, reaction string) (string, error) {

	reactionID := uuid.New().String()

	query := `
		WITH authorized_message AS (
			SELECT m.message_id
			FROM messages m
			JOIN chats c
				ON c.chat_id = m.chat_id
				AND c.band_id = m.band_id
			JOIN chat_members cm
				ON cm.chat_id = c.chat_id
				AND cm.user_id = $2
			WHERE m.message_id = $1
				AND m.band_id = $3
				AND c.band_id = $3
		),
		deleted AS (
			DELETE FROM message_reactions AS mr
			WHERE mr.message_id = $1
				AND mr.user_id = $2
				AND mr.reaction = $4
				AND EXISTS (SELECT 1 FROM authorized_message)
			RETURNING 1
		),
		updated AS (
			UPDATE message_reactions AS mr
			SET reaction = $4
			WHERE mr.message_id = $1
				AND mr.user_id = $2
				AND mr.reaction <> $4
				AND EXISTS (SELECT 1 FROM authorized_message)
			RETURNING 1
		),
		inserted AS (
			INSERT INTO message_reactions (
				reaction_id,
				message_id,
				user_id,
				reaction
			)
			SELECT $5, am.message_id, $2, $4
			FROM authorized_message am
			WHERE NOT EXISTS (
				SELECT 1 FROM deleted
			)
			AND NOT EXISTS (
				SELECT 1 FROM updated
			)
			RETURNING 1
		)
		SELECT 'removed' AS action FROM deleted
		UNION ALL
		SELECT 'updated' AS action FROM updated
		UNION ALL
		SELECT 'added' AS action FROM inserted
	`

	var action string
	err := s.db.QueryRowContext(
		ctx,
		query,
		messageID,
		userID,
		bandID,
		reaction,
		reactionID,
	).Scan(&action)

	if err != nil {
		return "", fmt.Errorf("toggleMessageReaction - add:  %w", err)
	}

	return action, nil
}

func (s *Store) getMessageReactions(ctx context.Context, messageID, bandID, userID string) ([]models.MessageReaction, error) {

	query := `
		SELECT
			m.id,
			m.reaction_id,
			m.message_id,
			u.display_name,
			m.user_id,
			m.reaction,
			m.created_at
		FROM
			message_reactions m
		JOIN messages msg
			ON msg.message_id = m.message_id
		JOIN chats c
			ON c.chat_id = msg.chat_id
			AND c.band_id = msg.band_id
		JOIN chat_members cm
			ON cm.chat_id = c.chat_id
			AND cm.user_id = $2
		LEFT JOIN users u
			ON m.user_id = u.user_id
		WHERE
			m.message_id = $1
			AND msg.band_id = $3
			AND c.band_id = $3
	`

	rows, err := s.db.QueryContext(ctx, query, messageID, userID, bandID)
	if err != nil {
		return []models.MessageReaction{}, fmt.Errorf("getMessageReactions - query:  %w", err)
	}

	defer rows.Close()

	var reactions []models.MessageReaction

	for rows.Next() {
		var reaction models.MessageReaction

		err := rows.Scan(
			&reaction.ID,
			&reaction.ReactionID,
			&reaction.MessageID,
			&reaction.UserName,
			&reaction.UserID,
			&reaction.Reaction,
			&reaction.CreatedAt,
		)
		if err != nil {
			return []models.MessageReaction{}, fmt.Errorf("getMessageReactions - scan:  %w", err)
		}

		reactions = append(reactions, reaction)
	}

	if err := rows.Err(); err != nil {
		return []models.MessageReaction{}, fmt.Errorf("getMessageReactions - rows:  %w", err)
	}

	return reactions, nil
}

func (s *Store) pinMessage(ctx context.Context, messageID, chatID, bandID, userID string) (bool, error) {

	query := `
		UPDATE messages AS m
		SET
			is_pinned = TRUE,
			pinned_at = CURRENT_TIMESTAMP,
			pinned_by = $4
		FROM chats c
		JOIN chat_members cm
			ON cm.chat_id = c.chat_id
			AND cm.user_id = $4
		WHERE m.message_id = $1
			AND m.chat_id = $2
			AND m.band_id = $3
			AND c.chat_id = m.chat_id
			AND c.band_id = $3
			AND m.band_id = c.band_id
	`

	result, err := s.db.ExecContext(ctx, query, messageID, chatID, bandID, userID)
	if err != nil {
		return false, fmt.Errorf("pinMessage - update:  %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("pinMessage - rows affected:  %w", err)
	}
	return rowsAffected == 1, nil
}

func (s *Store) unpinMessage(ctx context.Context, messageID, chatID, bandID, userID string) (bool, error) {

	query := `
		UPDATE messages AS m
		SET
			is_pinned = FALSE,
			pinned_at = NULL,
			pinned_by = NULL
		FROM chats c
		JOIN chat_members cm
			ON cm.chat_id = c.chat_id
			AND cm.user_id = $4
		WHERE m.message_id = $1
			AND m.chat_id = $2
			AND m.band_id = $3
			AND c.chat_id = m.chat_id
			AND c.band_id = $3
			AND m.band_id = c.band_id
	`
	result, err := s.db.ExecContext(ctx, query, messageID, chatID, bandID, userID)
	if err != nil {
		return false, fmt.Errorf("unpinMessage - update:  %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("unpinMessage - rows affected:  %w", err)
	}
	return rowsAffected == 1, nil
}

func (s *Store) getPinnedMessages(ctx context.Context, chatID, bandID, userID string) ([]models.Message, error) {

	query := `
        SELECT
            m.id,
            m.message_id,
            m.band_id,
            m.user_id,
            COALESCE(u.profile_image_path, ''),
            u.display_name,
            m.body,
            m.is_pinned,
            m.pinned_at,
            COALESCE(m.pinned_by, ''),
            m.created_at,
            m.edited_at
		FROM messages m
		JOIN chats c
			ON c.chat_id = m.chat_id
			AND c.band_id = m.band_id
		JOIN chat_members cm
			ON cm.chat_id = c.chat_id
			AND cm.user_id = $3
		JOIN users u ON m.user_id = u.user_id
		WHERE m.chat_id = $1
			AND m.band_id = $2
			AND c.band_id = $2
			AND m.is_pinned = TRUE
		ORDER BY m.pinned_at DESC
	`

	rows, err := s.db.QueryContext(ctx, query, chatID, bandID, userID)
	if err != nil {
		return nil, fmt.Errorf("getPinnedMessages - query:  %w", err)
	}
	defer rows.Close()

	var pinnedMessages []models.Message

	for rows.Next() {
		var message models.Message

		err := rows.Scan(
			&message.ID,
			&message.MessageID,
			&message.BandID,
			&message.UserID,
			&message.ProfileImagePath,
			&message.UserName,
			&message.Body,
			&message.IsPinned,
			&message.PinnedAt,
			&message.PinnedBy,
			&message.CreatedAt,
			&message.EditedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("getPinnedMessages - scan:  %w", err)
		}

		pinnedMessages = append(pinnedMessages, message)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("getPinnedMessages - rows:  %w", err)
	}

	return pinnedMessages, nil
}
