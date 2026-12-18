package notifications

import (
	"bandplan/internal/pushdiagnostics"
	"bandplan/src/database"
	"bandplan/src/helpers"
	"bandplan/src/models"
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

func (s *Service) SendPushToUser(ctx context.Context, userID string, pushType models.PushNotifType, itemID, bandID string) error {
	return s.SendPushToUserWithBody(ctx, userID, pushType, itemID, bandID, "")
}

func (s *Service) SendPushToUserWithBody(ctx context.Context, userID string, pushType models.PushNotifType, itemID, bandID, message string) error {
	return s.SendPushToUserWithContent(ctx, userID, pushType, itemID, bandID, "", message)
}

func (s *Service) SendPushToUserWithContent(ctx context.Context, userID string, pushType models.PushNotifType, itemID, bandID, title, message string) error {
	if !database.UserNotificationsAllow(ctx, userID, "push") {
		slog.Info("push skipped", "user_id", userID, "reason", "preferences_disabled_or_unavailable")
		return nil
	}
	title = strings.TrimSpace(title)
	if title == "" {
		title = "BandPlan"
	}
	logger := slog.With("user_id", userID, "push_type", pushType, "item_id", itemID)

	subscriptions, err := database.PushSubscriptionsTableListPushSubscriptions(ctx, userID)
	if err != nil {
		slog.Error(
			"unable to load push subscriptions",
			"user_id", userID,
			"count", len(subscriptions),
			"error", err,
		)
		return fmt.Errorf("list push subscriptions: %w", err)
	}

	logger.Info("push subscriptions loaded", "subscription_count", len(subscriptions))
	if len(subscriptions) == 0 {
		logger.Info("push skipped", "reason", "no_subscriptions")
		return nil
	}

	body, notificationURL := helpers.PushNotificationsGetNotifBodyAndURL(pushType, itemID, bandID)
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
			logger.Warn("push dispatch canceled", "reason", err.Error())
			return errors.Join(sendErr, err)
		}

		if s.pushPresence != nil && s.pushPresence.IsActive(userID, sub.Endpoint) {
			skipped++
			subLogger.Info("push skipped", "reason", "device_active")
			continue
		}

		pushdiagnostics.Log("push presence send decision",
			"user_id", userID, "endpoint_id", pushdiagnostics.EndpointID(sub.Endpoint),
			"presence_checker_available", s.pushPresence != nil, "decision", "send")
		subLogger.Info("push delivery attempted")
		if err := sendPush(ctx, sub.Endpoint, sub.P256DH, sub.Auth, title, body, notificationURL); err != nil {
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

	return sendErr
}

func sendPush(ctx context.Context, endpoint, p256dh, auth, title string, body models.PushNotifBody, urlPath string) error {

	u, err := url.Parse(endpoint)
	if err != nil {
		return errors.New("unsupported push endpoint")
	}
	host := strings.ToLower(u.Hostname())

	isFCM := host == "fcm.googleapis.com"
	isApplePush := host == "push.apple.com" ||
		strings.HasSuffix(host, ".push.apple.com")
	if u.Scheme != "https" ||
		u.User != nil ||
		(!isFCM && !isApplePush) {
		return fmt.Errorf("unsupported push endpoint")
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
		return fmt.Errorf("marshal push payload: %w", err)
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
	if err != nil {
		// HTTP client errors can include the full subscription URL.
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var requestErr *url.Error
		if errors.As(err, &requestErr) && requestErr.Timeout() {
			return errors.New("push provider request timed out")
		}
		return errors.New("unable to send push notification")
	}
	defer resp.Body.Close()
	slog.Info("push provider response", "provider_host", host, "status_code", resp.StatusCode)

	// Drain small responses for connection reuse without retaining provider data.
	_, readErr := io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
	if resp.StatusCode == http.StatusGone {
		return fmt.Errorf("push provider returned HTTP %d: subscription no longer registered", resp.StatusCode)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("push provider returned HTTP %d", resp.StatusCode)
	}
	if readErr != nil {
		return errors.New("unable to read push provider response")
	}
	return nil
}
