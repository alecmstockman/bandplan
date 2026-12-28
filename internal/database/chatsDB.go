package database

import (
	"bandplan/internal/models"
	"context"
	"database/sql"
	"fmt"
)

func ChatsTableGetChatByChatIDForMember(ctx context.Context, db *sql.DB, chatID, bandID, userID string) (models.Chat, error) {
	query := `
		SELECT
			c.id,
			c.chat_id,
			c.band_id,
			c.name,
			c.slug,
			c.is_primary,
			COALESCE(c.image_id, ''),
			COALESCE(c.image_path, ''),
			c.created_at,
			c.created_by,
			c.updated_at,
			c.updated_by
		FROM chats c
		JOIN chat_members cm
			ON cm.chat_id = c.chat_id
		WHERE c.chat_id = $1
			AND c.band_id = $2
			AND cm.user_id = $3
	`

	var chat models.Chat
	err := db.QueryRowContext(ctx, query, chatID, bandID, userID).Scan(
		&chat.ID,
		&chat.ChatID,
		&chat.BandID,
		&chat.Name,
		&chat.Slug,
		&chat.IsPrimary,
		&chat.ImageID,
		&chat.ImagePath,
		&chat.CreatedAt,
		&chat.CreatedBy,
		&chat.UpdatedAt,
		&chat.UpdatedBy,
	)
	if err != nil {
		return models.Chat{}, fmt.Errorf("ChatsTableGetChatByChatIDForMember - get chat for member:  %w", err)
	}

	return chat, nil
}

func ChatMembersTableGetMembersByChatID(ctx context.Context, db *sql.DB, chatID string) ([]models.User, error) {

	query := `
		SELECT
			u.user_id,
			u.display_name,
			COALESCE(u.profile_image_path, '')
		FROM chat_members cm
		JOIN users u
			ON u.user_id = cm.user_id
		WHERE cm.chat_id = $1
		ORDER BY LOWER(u.display_name), u.user_id
	`

	rows, err := db.QueryContext(ctx, query, chatID)
	if err != nil {
		return nil, fmt.Errorf("ChatMembersTableGetMembersByChatID - get members:  %w", err)
	}
	defer rows.Close()

	members := make([]models.User, 0)
	for rows.Next() {
		var member models.User
		if err := rows.Scan(
			&member.UserID,
			&member.DisplayName,
			&member.ProfileImagePath,
		); err != nil {
			return nil, fmt.Errorf("ChatMembersTableGetMembersByChatID - scan member:  %w", err)
		}
		members = append(members, member)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ChatMembersTableGetMembersByChatID - iterate members:  %w", err)
	}

	return members, nil
}
