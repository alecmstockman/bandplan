package database

import (
	"bandplan/src/models"
	"context"
	"fmt"

	"github.com/google/uuid"
)

func ChatsTableCreatePrimaryBandChat(bandID string, name string, slug string, userID string) (string, error) {

	chatID := uuid.New().String()

	query := `
		INSERT INTO chats (
			chat_id,
			band_id,
			name,
			slug,
			is_primary,
			created_by,
			updated_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7
		)
	`

	_, err := DB.Exec(
		query,
		chatID,
		bandID,
		name,
		slug,
		true,
		userID,
		userID,
	)
	if err != nil {
		return "", fmt.Errorf("ChatsTableCreatePrimaryBandChat - create primary band chat:  %w", err)
	}

	return chatID, nil
}

func ChatsTableGetPrimaryChatIDByBandID(bandID string) (string, error) {

	query := `
		SELECT chat_id
		FROM chats
		WHERE chats.band_id = $1
			AND chats.is_primary = TRUE;
	`

	var chatID string

	err := DB.QueryRow(query, bandID).Scan(
		&chatID,
	)
	if err != nil {
		return "", fmt.Errorf("ChatsTableGetPrimaryChatIDByBandID - get primary chat id:  %w", err)
	}

	return chatID, nil
}

func ChatsTableGetPrimaryChatPreviewByBandID(bandID, userID string) (models.ChatPreview, error) {

	query := `
		SELECT
			c.chat_id,
			c.name,
			c.is_primary,
			COALESCE(C.image_id, ''),
			COALESCE(c.image_path, ''),

			COALESCE(lm.message_id, '') AS latest_message_id,
			COALESCE(lm.user_id, '') AS latest_sender_id,
			COALESCE(u.display_name, '') AS latest_sender_name,
			COALESCE(lm.body, '') AS latest_message,
			COALESCE(lm.created_at, c.created_at) AS latest_message_time,

			c.created_at,
			c.updated_at

		FROM chats c
		JOIN chat_members cm
			ON cm.chat_id = c.chat_id
			AND cm.user_id = $2

		LEFT JOIN LATERAL (
			SELECT
				msg.message_id,
				msg.user_id,
				msg.body,
				msg.created_at
			FROM messages msg
			WHERE msg.chat_id = c.chat_id
			ORDER BY msg.created_at DESC
			LIMIT 1
		) lm ON true

		LEFT JOIN users u
			ON u.user_id = lm.user_id

		WHERE c.band_id = $1
			AND c.is_primary = TRUE

		LIMIT 1
	`

	var chat models.ChatPreview

	err := DB.QueryRow(query, bandID, userID).Scan(
		&chat.ChatID,
		&chat.Name,
		&chat.IsPrimary,
		&chat.ImageID,
		&chat.ImagePath,

		&chat.LatestMessageID,
		&chat.LatestSenderID,
		&chat.LatestSenderName,
		&chat.LatestMessage,
		&chat.LatestMessageTime,

		&chat.CreatedAt,
		&chat.UpdatedAt,
	)

	if err != nil {
		return models.ChatPreview{}, fmt.Errorf("ChatsTableGetPrimaryChatPreviewByBandID - get primary chat preview:  %w", err)
	}

	return chat, nil
}

func ChatsTableGetChatByChatID(chatID string) (models.Chat, error) {

	query := `
		SELECT
			id,
			chat_id,
			band_id,
			name,
			slug,
			is_primary,
			COALESCE(image_id, ''),
			COALESCE(image_path, ''),
			created_at,
			created_by,
			updated_at,
			updated_by
		FROM chats
		WHERE chat_id = $1
	`

	var chat models.Chat

	err := DB.QueryRow(query, chatID).Scan(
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
		return models.Chat{}, fmt.Errorf("ChatsTableGetChatByChatID - get chat:  %w", err)
	}

	return chat, nil
}

func ChatsTableGetChatByChatIDForMember(chatID, bandID, userID string) (models.Chat, error) {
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
	err := DB.QueryRow(query, chatID, bandID, userID).Scan(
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

func ChatMembersTableAddMember(chatID string, userID string) error {

	query := `
		INSERT INTO chat_members(
			chat_id,
			user_id
		) VALUES (
			$1, $2
		)
	`

	_, err := DB.Exec(query, chatID, userID)
	if err != nil {
		return fmt.Errorf("ChatMembersTableAddMember - add member:  %w", err)
	}

	return nil
}

func ChatMembersTableRemoveMember(chatID string, userID string) (bool, error) {

	result, err := DB.Exec(`
		DELETE FROM chat_members
		WHERE chat_id = $1 AND user_id = $2
	`, chatID, userID)
	if err != nil {
		return false, fmt.Errorf("ChatMembersTableRemoveMember - remove member:  %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("ChatMembersTableRemoveMember - confirm member removal:  %w", err)
	}

	return rowsAffected == 1, nil
}

func ChatMembersTableGetMembersByChatID(chatID string) ([]models.User, error) {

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

	rows, err := DB.Query(query, chatID)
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

func ChatMembersTableGetChatIDsByUserID(userID, bandID string) (map[string]bool, error) {

	query := `
		SELECT cm.chat_id
		FROM chat_members cm
		JOIN chats c
			ON c.chat_id = cm.chat_id
		WHERE cm.user_id = $1
			AND c.band_id = $2
	`

	rows, err := DB.Query(query, userID, bandID)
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

func ChatsTableGetChatPreviewsByUserID(userID, bandID string) ([]models.ChatPreview, error) {

	query := `
		SELECT
			c.chat_id,
			m.user_id,
			c.name,
			c.is_primary,
			COALESCE(c.image_id, ''),
			COALESCE(c.image_path, ''),

			COALESCE(lm.message_id, '') AS latest_message_id,
			COALESCE(lm.user_id, '') AS latest_sender_id,
			COALESCE(u.display_name, '') AS latest_sender_name,
			COALESCE(lm.body, '') AS latest_message,
			COALESCE(lm.created_at, c.created_at) AS latest_message_time,

			c.created_at,
			c.updated_at

		FROM chat_members m

		JOIN chats c
			ON c.chat_id = m.chat_id

		LEFT JOIN LATERAL (
			SELECT
				msg.message_id,
				msg.user_id,
				msg.body,
				msg.created_at
			FROM messages msg
			WHERE msg.chat_id = c.chat_id
			ORDER BY msg.created_at DESC
			LIMIT 1
		) lm ON true

		LEFT JOIN users u
			ON u.user_id = lm.user_id

		WHERE m.user_id = $1
			AND c.band_id = $2

		ORDER BY
			COALESCE(lm.created_at, c.updated_at) DESC
	`

	rows, err := DB.Query(query, userID, bandID)
	if err != nil {
		return nil, fmt.Errorf("ChatsTableGetChatPreviewsByUserID - get chat previews:  %w", err)
	}
	defer rows.Close()

	var chats []models.ChatPreview

	for rows.Next() {
		var chat models.ChatPreview

		err := rows.Scan(
			&chat.ChatID,
			&chat.UserID,
			&chat.Name,
			&chat.IsPrimary,
			&chat.ImageID,
			&chat.ImagePath,

			&chat.LatestMessageID,
			&chat.LatestSenderID,
			&chat.LatestSenderName,
			&chat.LatestMessage,
			&chat.LatestMessageTime,

			&chat.CreatedAt,
			&chat.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("ChatsTableGetChatPreviewsByUserID - scan chat preview:  %w", err)
		}

		chats = append(chats, chat)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ChatsTableGetChatPreviewsByUserID - iterate chat previews:  %w", err)
	}

	return chats, nil
}

func ChatsTableCreateChat(chat models.Chat, memberIDs []string) (string, error) {

	chatID := uuid.New().String()

	tx, err := DB.Begin()
	if err != nil {
		return "", fmt.Errorf("ChatsTableCreateChat - begin transaction:  %w", err)
	}
	defer tx.Rollback()

	query := `
		INSERT INTO chats (
			chat_id,
			band_id,
			name,
			slug,
			is_primary,
			created_by,
			updated_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7
		)
	`

	_, err = tx.Exec(
		query,
		chatID,
		chat.BandID,
		chat.Name,
		chat.Slug,
		chat.IsPrimary,
		chat.CreatedBy,
		chat.UpdatedBy,
	)
	if err != nil {
		return "", fmt.Errorf("ChatsTableCreateChat - create chat:  %w", err)
	}

	uniqueMemberIDs := make(map[string]struct{}, len(memberIDs)+1)
	uniqueMemberIDs[chat.CreatedBy] = struct{}{}
	for _, memberID := range memberIDs {
		uniqueMemberIDs[memberID] = struct{}{}
	}

	for memberID := range uniqueMemberIDs {
		result, err := tx.Exec(`
			INSERT INTO chat_members (chat_id, user_id)
			SELECT $1, user_id
			FROM band_members
			WHERE band_id = $2 AND user_id = $3
		`, chatID, chat.BandID, memberID)
		if err != nil {
			return "", fmt.Errorf("ChatsTableCreateChat - add chat member:  %w", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			return "", fmt.Errorf("ChatsTableCreateChat - confirm chat member addition:  %w", err)
		}
		if rowsAffected != 1 {
			return "", fmt.Errorf("user %q is not a member of band %q", memberID, chat.BandID)
		}
	}

	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("ChatsTableCreateChat - commit transaction:  %w", err)
	}

	return chatID, nil
}

func ChatsTableDeleteChatByChatID(chatID string) (bool, error) {

	query := `
		DELETE FROM chats
		WHERE chat_id = $1
	`

	result, err := DB.Exec(query, chatID)

	if err != nil {
		return false, fmt.Errorf("ChatsTableDeleteChatByChatID - delete chat:  %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("ChatsTableDeleteChatByChatID - confirm chat deletion:  %w", err)
	}

	return rowsAffected == 1, nil
}

func ChatsTableUpdateChat(chat models.Chat) (bool, error) {

	query := `
		UPDATE chats
		SET
			image_id = $1, 
			image_path = $2
		WHERE
			chat_id = $3
	`

	result, err := DB.Exec(
		query,
		chat.ImageID,
		chat.ImagePath,
		chat.ChatID,
	)

	if err != nil {
		return false, fmt.Errorf("ChatsTableUpdateChat - update chat:  %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("ChatsTableUpdateChat - confirm chat update:  %w", err)
	}

	return rowsAffected == 1, nil
}

func ChatMembersTableUserIsMember(chatID string, userID string) (bool, error) {

	query := `
		SELECT EXISTS (
			SELECT 1
			FROM chat_members
			WHERE chat_id = $1
			  AND user_id = $2
		)
	`

	var exists bool

	err := DB.QueryRow(
		query,
		chatID,
		userID,
	).Scan(&exists)

	if err != nil {
		return false, fmt.Errorf("ChatMembersTableUserIsMember - check user membership:  %w", err)
	}

	return exists, nil
}

func ChatMembersTableUserIsMemberOfBand(chatID, userID, bandID string) (bool, error) {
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
	err := DB.QueryRow(query, chatID, userID, bandID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("ChatMembersTableUserIsMemberOfBand - check user band membership:  %w", err)
	}

	return exists, nil
}

func ChatsTableGetThreeRecentChats(ctx context.Context, userID, bandID string) ([]models.Message, error) {

	query := `
		SELECT *
		FROM (
			SELECT DISTINCT ON (m.chat_id)
				m.id,
				m.message_id,
				m.band_id,
				m.user_id,
				COALESCE(u.profile_image_path, ''),
				u.display_name AS user_name,
				m.chat_id,
				c.name AS chat_name,
				m.body,
				m.is_pinned,
				m.pinned_at,
				m.pinned_by,
				m.created_at,
				m.edited_at
			FROM messages m
			INNER JOIN chat_members cm
				ON cm.chat_id = m.chat_id
			INNER JOIN users u
				ON u.user_id = m.user_id
			INNER JOIN chats c
				ON c.chat_id = m.chat_id
			WHERE cm.user_id = $1
				AND c.band_id = $2
			ORDER BY m.chat_id, m.created_at DESC
		) AS recent_chats
		ORDER BY created_at DESC
		LIMIT 3
	`

	rows, err := DB.QueryContext(ctx, query, userID, bandID)
	if err != nil {
		return []models.Message{}, fmt.Errorf("ChatsTableGetThreeRecentChats - get recent chats:  %w", err)
	}

	defer rows.Close()

	var messages []models.Message

	for rows.Next() {
		var message models.Message

		err := rows.Scan(
			&message.ID,
			&message.MessageID,
			&message.BandID,
			&message.UserID,
			&message.ProfileImagePath,
			&message.UserName,
			&message.ChatID,
			&message.ChatName,
			&message.Body,
			&message.IsPinned,
			&message.PinnedAt,
			&message.PinnedBy,
			&message.CreatedAt,
			&message.EditedAt,
		)
		if err != nil {
			return []models.Message{}, fmt.Errorf("ChatsTableGetThreeRecentChats - scan recent chat message:  %w", err)
		}
		messages = append(messages, message)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate recent chats: %w", err)
	}

	return messages, nil
}
