package notifications

import (
	"bandplan/internal/database"
	"bandplan/internal/models"
	"bandplan/internal/pushdiagnostics"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/SherClockHolmes/webpush-go"
)

var errPushSubscriptionExpired = errors.New("push provider returned HTTP 410: subscription no longer registered")

func (s *Service) SendPushToUser(ctx context.Context, bandID, userID string, pushType models.PushNotifType, itemID string) (time.Time, error) {
	return s.SendPushToUserWithBody(ctx, bandID, userID, pushType, itemID, "")
}

func (s *Service) SendPushToUserWithBody(ctx context.Context, bandID, userID string, pushType models.PushNotifType, itemID, message string) (time.Time, error) {
	return s.sendPushToUserWithContent(ctx, bandID, userID, pushType, itemID, "", message)
}

func (s *Service) SendPushToUserWithContent(ctx context.Context, bandID, userID string, pushType models.PushNotifType, itemID, title, message string) error {
	_, err := s.sendPushToUserWithContent(ctx, bandID, userID, pushType, itemID, title, message)
	return err
}

func (s *Service) sendPushToUserWithContent(ctx context.Context, bandID, userID string, pushType models.PushNotifType, itemID, title, message string) (time.Time, error) {
	var sentAt = time.Time{}

	if !database.UserNotificationsAllow(ctx, s.store.db, userID, "push") {
		slog.Info("push skipped", "user_id", userID, "reason", "preferences_disabled_or_unavailable")
		return sentAt, nil
	}
	title = strings.TrimSpace(title)
	if title == "" {
		title = "BandPlan"
	}
	logger := slog.With("user_id", userID, "push_type", pushType, "item_id", itemID)

	subscriptions, err := s.store.listPushSubscriptions(ctx, userID)
	if err != nil {
		slog.Error(
			"unable to load push subscriptions",
			"user_id", userID,
			"count", len(subscriptions),
			"error", err,
		)
		return sentAt, fmt.Errorf("list push subscriptions: %w", err)
	}

	logger.Info("push subscriptions loaded", "subscription_count", len(subscriptions))
	if len(subscriptions) == 0 {
		logger.Info("push skipped", "reason", "no_subscriptions")
		return sentAt, nil
	}

	body, notificationURL := PushBodyAndURL(pushType, itemID, bandID)
	if strings.TrimSpace(message) != "" {
		body = models.PushNotifBody(message)
	}

	var sendErr error
	accepted, skipped, failed := 0, 0, 0
	defer func() {
		logger.Info("push dispatch completed",
			"subscription_count", len(subscriptions),
			"accepted_count", accepted,
			"skipped_count", skipped,
			"failed_count", failed,
		)
	}()

	for i, sub := range subscriptions {
		subLogger := logger.With("subscription_index", i+1)
		if err := ctx.Err(); err != nil {
			logger.Warn(
				"push dispatch canceled",
				"reason", err.Error(),
			)
			return sentAt, errors.Join(sendErr, err)
		}

		if s.pushPresence != nil && s.pushPresence.IsActive(userID, sub.Endpoint) {
			skipped++
			subLogger.Info("push skipped", "reason", "device_active")
			continue
		}

		pushdiagnostics.Log("push presence send decision",
			"user_id", userID,
			"endpoint_id", pushdiagnostics.EndpointID(sub.Endpoint),
			"presence_checker_available", s.pushPresence != nil, "decision", "send")

		subLogger.Info("push delivery attempted")
		acceptedAt, err := sendPush(ctx, sub.Endpoint, sub.P256DH, sub.Auth, title, body, notificationURL)

		if errors.Is(err, errPushSubscriptionExpired) {
			cleanupErr := s.store.deleteExpiredPushSubscription(ctx, userID, sub)
			if cleanupErr == nil {
				skipped++
				subLogger.Info("expired push subscription discarded")
				continue
			}
			err = errors.Join(err, cleanupErr)
		}
		if sentAt.IsZero() && !acceptedAt.IsZero() {
			sentAt = acceptedAt
		}
		if err != nil {
			failed++
			subLogger.Warn("push delivery failed")
			sendErr = errors.Join(
				sendErr,
				fmt.Errorf("send to subscription %d: %w", i+1, err),
			)
		} else {
			accepted++
			subLogger.Info("push accepted by provider")
		}
	}

	return sentAt, sendErr
}

func sendPush(ctx context.Context, endpoint, p256dh, auth, title string, body models.PushNotifBody, urlPath string) (time.Time, error) {

	u, err := url.Parse(endpoint)
	if err != nil {
		return time.Time{}, errors.New("unsupported push endpoint")
	}
	host := strings.ToLower(u.Hostname())

	isFCM := host == "fcm.googleapis.com"
	isApplePush := host == "push.apple.com" ||
		strings.HasSuffix(host, ".push.apple.com")
	if u.Scheme != "https" ||
		u.User != nil ||
		(!isFCM && !isApplePush) {
		return time.Time{}, fmt.Errorf("unsupported push endpoint")
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	notificationURL := strings.TrimRight(os.Getenv("APP_BASE_URL"), "/") + urlPath

	payload, err := json.Marshal(struct {
		Title string `json:"title"`
		Body  string `json:"body"`
		URL   string `json:"url"`
	}{
		Title: title,
		Body:  string(body),
		URL:   notificationURL,
	})
	if err != nil {
		return time.Time{}, fmt.Errorf("marshal push payload: %w", err)
	}

	resp, err := webpush.SendNotificationWithContext(
		ctx,
		payload,
		&webpush.Subscription{
			Endpoint: endpoint,
			Keys:     webpush.Keys{P256dh: p256dh, Auth: auth},
		},
		&webpush.Options{
			HTTPClient:      client,
			Subscriber:      os.Getenv("VAPID_CONTACT_EMAIL"),
			VAPIDPublicKey:  os.Getenv("VAPID_PUBLIC_KEY"),
			VAPIDPrivateKey: os.Getenv("VAPID_PRIVATE_KEY"),
			TTL:             60,
		},
	)
	now := time.Now().UTC()
	if err != nil {
		if ctx.Err() != nil {
			return time.Time{}, ctx.Err()
		}
		var requestErr *url.Error
		if errors.As(err, &requestErr) && requestErr.Timeout() {
			return time.Time{}, errors.New("push provider request timed out")
		}
		return time.Time{}, errors.New("unable to send push notification")
	}
	defer resp.Body.Close()
	slog.Info("push provider response", "provider_host", host, "status_code", resp.StatusCode)

	// Drain small responses for connection reuse without retaining provider data.
	_, readErr := io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
	if resp.StatusCode == http.StatusGone {
		return time.Time{}, errPushSubscriptionExpired
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return time.Time{}, fmt.Errorf("push provider returned HTTP %d", resp.StatusCode)
	}
	if readErr != nil {
		return now, errors.New("unable to read push provider response")
	}
	return now, nil
}
