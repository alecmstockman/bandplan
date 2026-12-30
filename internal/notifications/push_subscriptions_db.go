package notifications

import (
	"bandplan/internal/models"
	"context"
	"errors"
	"fmt"
)

var errPushSubscriptionOwnedByAnotherUser = errors.New("push subscription belongs to another user")

func (s *Store) createPushSubscription(ctx context.Context, userID string, endpoint string, p256dh string, auth string) error {

	query := `
		INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (endpoint) DO UPDATE
		SET p256dh = EXCLUDED.p256dh,
			auth = EXCLUDED.auth
		WHERE push_subscriptions.user_id = EXCLUDED.user_id;
	`

	result, err := s.db.ExecContext(
		ctx,
		query,
		userID,
		endpoint,
		p256dh,
		auth,
	)
	if err != nil {
		return fmt.Errorf("PushSubscriptionsTableCreateSubscription - create subscription: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("PushSubscriptionsTableCreateSubscription - count saved subscriptions: %w", err)
	}
	if affected == 0 {
		return errPushSubscriptionOwnedByAnotherUser
	}

	return nil
}

func (s *Store) listPushSubscriptions(ctx context.Context, userID string) ([]models.PushSubscription, error) {

	query := `
		SELECT
			endpoint,
			p256dh,
			auth
		FROM push_subscriptions
		WHERE user_id = $1
	`

	rows, err := s.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subscriptions []models.PushSubscription

	for rows.Next() {
		var sub models.PushSubscription
		err := rows.Scan(
			&sub.Endpoint,
			&sub.P256DH,
			&sub.Auth,
		)

		if err != nil {
			return nil, err
		}

		subscriptions = append(subscriptions, sub)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return subscriptions, nil
}

func (s *Store) deleteExpiredPushSubscription(ctx context.Context, userID string, sub models.PushSubscription) error {
	// Match the keys used for delivery in case registration refreshed them during the send.
	query := `
		DELETE FROM push_subscriptions
		WHERE user_id = $1 AND endpoint = $2 AND p256dh = $3 AND auth = $4
	`
	_, err := s.db.ExecContext(ctx, query, userID, sub.Endpoint, sub.P256DH, sub.Auth)
	if err != nil {
		return fmt.Errorf("delete expired push subscription: %w", err)
	}
	return nil
}

func (s *Store) PushSubscriptionBelongsToUser(ctx context.Context, userID, endpoint string) (bool, error) {

	query := `
		SELECT EXISTS(
			SELECT 1
			FROM push_subscriptions
			WHERE user_id = $1 AND endpoint = $2
		)
	`
	var belongsToUser bool
	err := s.db.QueryRowContext(ctx, query, userID, endpoint).Scan(&belongsToUser)
	if err != nil {
		return false, fmt.Errorf("PushSubscriptionsTableBelongsToUser - query: %w", err)
	}

	return belongsToUser, nil
}
