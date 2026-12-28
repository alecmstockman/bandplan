package chats

import (
	"bandplan/internal/models"
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (s *Store) getPrimaryChatPreview(ctx context.Context, bandID, userID string) (models.ChatPreview, error) {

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

	err := s.db.QueryRowContext(ctx, query, bandID, userID).Scan(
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
		return models.ChatPreview{}, fmt.Errorf("getPrimaryChatPreview - get primary chat preview:  %w", err)
	}

	return chat, nil
}

func (s *Store) addChatMember(ctx context.Context, chatID string, userID string) error {

	query := `
		INSERT INTO chat_members(
			chat_id,
			user_id
		) VALUES (
			$1, $2
		)
	`

	_, err := s.db.ExecContext(ctx, query, chatID, userID)
	if err != nil {
		return fmt.Errorf("addChatMember - add member:  %w", err)
	}

	return nil
}

func (s *Store) removeChatMember(ctx context.Context, chatID string, userID string) (bool, error) {

	result, err := s.db.ExecContext(ctx, `
		DELETE FROM chat_members
		WHERE chat_id = $1 AND user_id = $2
	`, chatID, userID)
	if err != nil {
		return false, fmt.Errorf("removeChatMember - remove member:  %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("removeChatMember - confirm member removal:  %w", err)
	}

	return rowsAffected == 1, nil
}

func (s *Store) getChatPreviews(ctx context.Context, bandID, userID string) ([]models.ChatPreview, error) {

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

	rows, err := s.db.QueryContext(ctx, query, userID, bandID)
	if err != nil {
		return nil, fmt.Errorf("getChatPreviews - get chat previews:  %w", err)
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
			return nil, fmt.Errorf("getChatPreviews - scan chat preview:  %w", err)
		}

		chats = append(chats, chat)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("getChatPreviews - iterate chat previews:  %w", err)
	}

	return chats, nil
}

func (s *Store) createChat(ctx context.Context, chat models.Chat, memberIDs []string) (string, error) {

	chatID := uuid.New().String()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("createChat - begin transaction:  %w", err)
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

	_, err = tx.ExecContext(
		ctx,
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
		return "", fmt.Errorf("createChat - create chat:  %w", err)
	}

	uniqueMemberIDs := make(map[string]struct{}, len(memberIDs)+1)
	uniqueMemberIDs[chat.CreatedBy] = struct{}{}
	for _, memberID := range memberIDs {
		uniqueMemberIDs[memberID] = struct{}{}
	}

	for memberID := range uniqueMemberIDs {
		result, err := tx.ExecContext(ctx, `
			INSERT INTO chat_members (chat_id, user_id)
			SELECT $1, user_id
			FROM band_members
			WHERE band_id = $2 AND user_id = $3
		`, chatID, chat.BandID, memberID)
		if err != nil {
			return "", fmt.Errorf("createChat - add chat member:  %w", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			return "", fmt.Errorf("createChat - confirm chat member addition:  %w", err)
		}
		if rowsAffected != 1 {
			return "", fmt.Errorf("user %q is not a member of band %q", memberID, chat.BandID)
		}
	}

	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("createChat - commit transaction:  %w", err)
	}

	return chatID, nil
}

func (s *Store) deleteChat(ctx context.Context, chatID string) (bool, error) {

	query := `
		DELETE FROM chats
		WHERE chat_id = $1
	`

	result, err := s.db.ExecContext(ctx, query, chatID)

	if err != nil {
		return false, fmt.Errorf("deleteChat - delete chat:  %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("deleteChat - confirm chat deletion:  %w", err)
	}

	return rowsAffected == 1, nil
}

func (s *Store) updateChatArtwork(ctx context.Context, chat models.Chat) (bool, error) {

	query := `
		UPDATE chats
		SET
			image_id = $1,
			image_path = $2
		WHERE
			chat_id = $3
	`

	result, err := s.db.ExecContext(
		ctx,
		query,
		chat.ImageID,
		chat.ImagePath,
		chat.ChatID,
	)

	if err != nil {
		return false, fmt.Errorf("updateChatArtwork - update chat:  %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("updateChatArtwork - confirm chat update:  %w", err)
	}

	return rowsAffected == 1, nil
}

func (s *Store) isChatMember(ctx context.Context, chatID string, userID string) (bool, error) {

	query := `
		SELECT EXISTS (
			SELECT 1
			FROM chat_members
			WHERE chat_id = $1
			  AND user_id = $2
		)
	`

	var exists bool

	err := s.db.QueryRowContext(
		ctx,
		query,
		chatID,
		userID,
	).Scan(&exists)

	if err != nil {
		return false, fmt.Errorf("isChatMember - check user membership:  %w", err)
	}

	return exists, nil
}

func (s *Store) usersByBand(ctx context.Context, bandID string) ([]models.User, error) {

	query := `
		SELECT
			u.id,
			u.user_id,
			COALESCE(u.name, ''),
			COALESCE(u.first_name, ''),
			COALESCE(u.last_name, ''),
			u.display_name,
			u.email,
			COALESCE(u.slug, ''),
			u.is_admin,
			COALESCE(u.profile_image_id, ''),
			COALESCE(u.profile_image_path, ''),
			COALESCE(u.timezone, ''),
			u.is_email_verified,
			u.legal_accepted,
			u.legal_accepted_at,
			COALESCE(u.terms_version, ''),
			COALESCE(u.privacy_version, ''),
			u.last_login,
			u.created_at,
			u.updated_at
		FROM users u
		LEFT JOIN band_members bm
			ON u.user_id = bm.user_id
		WHERE bm.band_id = $1
	`

	rows, err := s.db.QueryContext(ctx, query, bandID)
	if err != nil {
		return []models.User{}, fmt.Errorf("UsersTableGetUsersByBand - query users by band:  %w", err)
	}

	defer rows.Close()

	var members []models.User

	for rows.Next() {
		var user models.User

		err := rows.Scan(
			&user.ID,
			&user.UserID,
			&user.Name,
			&user.FirstName,
			&user.LastName,
			&user.DisplayName,
			&user.Email,
			&user.Slug,
			&user.IsAdmin,
			&user.ProfileImageID,
			&user.ProfileImagePath,
			&user.TimeZone,
			&user.IsEmailVerified,
			&user.LegalAccepted,
			&user.LegalAcceptedAt,
			&user.TermsVersion,
			&user.PrivacyVersion,
			&user.LastLogin,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return []models.User{}, fmt.Errorf("UsersTableGetUsersByBand - scan user:  %w", err)
		}

		members = append(members, user)
	}
	return members, nil
}
