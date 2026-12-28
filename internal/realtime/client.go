package realtime

import (
	"bandplan/internal/analytics"
	"bandplan/internal/database"
	"bandplan/internal/models"
	"bandplan/internal/pushdiagnostics"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 4096
)

type IncomingMessage struct {
	Type             string   `json:"type"`
	TimeZone         string   `json:"time_zone"`
	ChatID           string   `json:"chat_id"`
	Body             string   `json:"body"`
	ReplyToMessageID string   `json:"reply_to_message_id"`
	MentionedUserIDs []string `json:"mentioned_user_ids"`
	MessageID        string   `json:"message_id"`
}

type OutgoingMessage struct {
	Type             string `json:"type"`
	ChatID           string `json:"chat_id"`
	MessageID        string `json:"message_id"`
	UserID           string `json:"user_id"`
	UserName         string `json:"user_name"`
	ProfileImagePath string `json:"profile_image_path"`
	Body             string `json:"body"`
	ReplyToMessageID string `json:"reply_to_message_id,omitempty"`
	ReplyToUserName  string `json:"reply_to_user_name,omitempty"`
	ReplyToBody      string `json:"reply_to_body,omitempty"`
	CreatedAt        string `json:"created_at"`
	DisplayTime      string `json:"display_time"`
}

type ClientType string

const (
	chatClient         ClientType = "chat"
	notificationClient ClientType = "notification"
)

type Client struct {
	hub              *Hub
	conn             *websocket.Conn
	send             chan []byte
	clientType       ClientType
	bandID           string
	userID           string
	userName         string
	profileImagePath string
	chatIDs          map[string]bool
	pushEndpoint     string
	connectionID     string
	sendPush         func(context.Context, string, string, models.PushNotifType, string, string, string) error
}

func NewClient(
	hub *Hub,
	conn *websocket.Conn,
	clientType ClientType,
	bandID string,
	userID string,
	userName string,
	profileImagePath string,
	chatIDs map[string]bool,
) *Client {
	return &Client{
		hub:              hub,
		conn:             conn,
		send:             make(chan []byte, 256),
		clientType:       clientType,
		bandID:           bandID,
		userID:           userID,
		userName:         userName,
		profileImagePath: profileImagePath,
		chatIDs:          chatIDs,
		connectionID:     uuid.NewString(),
	}
}

func (c *Client) ReadPump(ctx context.Context) {
	if c.clientType == notificationClient {
		pushdiagnostics.Log("push presence connection opened",
			"user_id", c.userID, "connection_id", c.connectionID)
	}
	defer func() {
		if c.clientType == notificationClient {
			pushdiagnostics.Log("push presence connection closed",
				"user_id", c.userID, "connection_id", c.connectionID)
		}
		c.hub.PushPresence.remove(c)
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)

	err := c.conn.SetReadDeadline(time.Now().Add(pongWait))
	if err != nil {
		slog.Error(
			"unable to set WebSocket read deadline",
			"user_id", c.userID,
			"band_id", c.bandID,
			"error", err,
		)
	}

	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		messageType, message, err := c.conn.ReadMessage()
		if err != nil {
			c.logReadError(ctx, err)
			break
		}

		if messageType != websocket.TextMessage {
			continue
		}
		if c.clientType == notificationClient {
			c.handlePushPresence(ctx, message)
			continue
		}

		if c.clientType != chatClient {
			continue
		}

		message = bytes.TrimSpace(message)

		if len(message) == 0 {
			continue
		}

		var incoming IncomingMessage

		err = json.Unmarshal(message, &incoming)
		if err != nil {
			slog.Warn(
				"unable to decode WebSocket message",
				"user_id", c.userID,
				"band_id", c.bandID,
				"error", err,
			)
			continue
		}

		if incoming.Type == "chat_read" {
			if incoming.ChatID == "" || incoming.MessageID == "" {
				continue
			}

			err = c.hub.store.updateLastRead(ctx, incoming.ChatID, incoming.MessageID, c.bandID, c.userID)
			if err != nil {
				slog.Error(
					"unable to mark message as read",
					"user_id", c.userID,
					"band_id", c.bandID,
					"message_id", incoming.MessageID,
					"chat_id", incoming.ChatID,
					"error", err,
				)
			}
			continue
		}

		incoming.Body = strings.TrimSpace(incoming.Body)

		if incoming.Type != "chat_message" {
			slog.Warn(
				"unsupported WebSocket message type",
				"user_id", c.userID,
				"band_id", c.bandID,
				"message_type", incoming.Type,
			)
			continue
		}

		if incoming.Body == "" {
			continue
		}

		_, err = time.LoadLocation(incoming.TimeZone)
		if err != nil {
			slog.Warn(
				"invalid WebSocket message timezone",
				"user_id", c.userID,
				"band_id", c.bandID,
				"time_zone", incoming.TimeZone,
				"error", err,
			)
			continue
		}

		isMember, err := c.hub.store.isChatMember(
			ctx,
			incoming.ChatID,
			c.bandID,
			c.userID,
		)
		if err != nil {
			slog.Error(
				"unable to verify chat membership",
				"user_id", c.userID,
				"band_id", c.bandID,
				"chat_id", incoming.ChatID,
				"error", err,
			)
			continue
		}

		if !isMember {
			slog.Warn(
				"rejecting unauthorized chat message",
				"user_id", c.userID,
				"band_id", c.bandID,
				"chat_id", incoming.ChatID,
			)
			continue
		}

		messageID := uuid.New().String()

		savedMessage, err := c.hub.store.createMessage(
			ctx,
			c.bandID,
			c.userID,
			c.userName,
			incoming.ChatID,
			messageID,
			incoming.Body,
			strings.TrimSpace(incoming.ReplyToMessageID),
			incoming.TimeZone,
		)
		if err != nil {
			slog.Error(
				"unable to save WebSocket chat message",
				"user_id", c.userID,
				"band_id", c.bandID,
				"chat_id", incoming.ChatID,
				"error", err,
			)
			continue
		}

		slog.Info("chat message saved",
			"user_id", c.userID,
			"band_id", c.bandID,
			"chat_id", incoming.ChatID,
			"message_id", savedMessage.MessageID,
		)
		analytics.CaptureFor(c.userID, "chat_message_sent", map[string]any{
			"band_id":  c.bandID,
			"chat_id":  incoming.ChatID,
			"is_reply": savedMessage.ReplyToMessageID != nil,
			"mentions": len(incoming.MentionedUserIDs),
		})
		c.createChatNotifications(ctx, incoming)

		outgoing := OutgoingMessage{
			Type:             "chat_message",
			ChatID:           incoming.ChatID,
			MessageID:        savedMessage.MessageID,
			UserID:           savedMessage.UserID,
			UserName:         c.userName,
			ProfileImagePath: c.profileImagePath,
			Body:             savedMessage.Body,
			ReplyToUserName:  savedMessage.ReplyToUserName,
			ReplyToBody:      savedMessage.ReplyToBody,
			CreatedAt:        savedMessage.CreatedAt.Format(time.RFC3339),
			DisplayTime:      savedMessage.CreatedAt.Format("3:04 PM"),
		}
		if savedMessage.ReplyToMessageID != nil {
			outgoing.ReplyToMessageID = *savedMessage.ReplyToMessageID
		}

		encodedMessage, err := json.Marshal(outgoing)
		if err != nil {
			slog.Error(
				"unable to encode WebSocket message",
				"user_id", c.userID,
				"band_id", c.bandID,
				"chat_id", incoming.ChatID,
				"error", err,
			)
			continue
		}

		c.hub.broadcast <- BroadcastMessage{
			ClientType: chatClient,
			BandID:     c.bandID,
			ItemID:     incoming.ChatID,
			UserID:     c.userID,
			Message:    encodedMessage,
		}
	}
}

func (c *Client) logReadError(ctx context.Context, err error) {
	var closeErr *websocket.CloseError
	if errors.As(err, &closeErr) {
		switch closeErr.Code {
		case websocket.CloseNormalClosure, websocket.CloseGoingAway:
			return
		case websocket.CloseAbnormalClosure:
			c.hub.abnormalDisconnects.Add(1)
			slog.DebugContext(ctx, "WebSocket disconnected without a close frame",
				"socket_type", c.clientType, "close_code", closeErr.Code)
		default:
			slog.ErrorContext(ctx, "unexpected WebSocket close",
				"socket_type", c.clientType, "close_code", closeErr.Code)
		}
		return
	}

	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		slog.DebugContext(ctx, "WebSocket read timeout",
			"socket_type", c.clientType,
		)
		return
	}

	if !errors.Is(err, net.ErrClosed) {
		slog.ErrorContext(ctx, "WebSocket read error", "socket_type", c.clientType, "error", err)
	}
}

func (c *Client) createChatNotifications(ctx context.Context, incoming IncomingMessage) {
	logger := slog.With("user_id", c.userID, "band_id", c.bandID, "chat_id", incoming.ChatID)
	if c.sendPush == nil {
		logger.Warn("chat push unavailable", "reason", "push_callback_not_configured")
	}
	if len(incoming.MentionedUserIDs) == 0 && c.sendPush == nil {
		return
	}

	members, err := database.ChatMembersTableGetMembersByChatID(ctx, c.hub.store.db, incoming.ChatID)
	if err != nil {
		slog.Error(
			"unable to load chat members for notifications",
			"user_id", c.userID,
			"band_id", c.bandID,
			"chat_id", incoming.ChatID,
			"error", err,
		)
		return
	}

	memberIDs := make(map[string]bool, len(members))
	pushRecipients := 0
	pushTitle := "BandPlan"
	if senderName := strings.TrimSpace(c.userName); senderName != "" {
		pushTitle = senderName + " · BandPlan"
	}
	for _, member := range members {
		if member.UserID == "" || memberIDs[member.UserID] {
			continue
		}
		memberIDs[member.UserID] = true
		if member.UserID != c.userID && c.sendPush != nil {
			pushRecipients++
			go func(userID string) {
				pushCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				defer cancel()

				logger.Info("chat push dispatch started", "recipient_id", userID)
				if err := c.sendPush(
					pushCtx,
					c.bandID,
					userID,
					models.PushChatMessage,
					incoming.ChatID,
					pushTitle,
					incoming.Body,
				); err != nil {
					slog.Error(
						"unable to send chat message push",
						"user_id", c.userID,
						"band_id", c.bandID,
						"chat_id", incoming.ChatID,
						"recipient_id", userID,
						"error", err,
					)
				}
			}(member.UserID)
		}
	}
	logger.Info("chat notification recipients resolved",
		"member_count", len(memberIDs),
		"push_recipient_count", pushRecipients,
		"mention_count", len(incoming.MentionedUserIDs),
	)

	if len(incoming.MentionedUserIDs) == 0 {
		return
	}

	chat, err := database.ChatsTableGetChatByChatIDForMember(ctx, c.hub.store.db, incoming.ChatID, c.bandID, c.userID)
	if err != nil {
		logger.Error("unable to load chat for mention notifications", "error", err)
		return
	}

	notified := make(map[string]bool, len(incoming.MentionedUserIDs))
	bandID := c.bandID

	for _, recipientID := range incoming.MentionedUserIDs {
		if recipientID == "" || recipientID == c.userID || notified[recipientID] || !memberIDs[recipientID] {
			continue
		}

		notification := models.Notification{
			BandID:     &bandID,
			UserID:     recipientID,
			Type:       models.NotificationChatMention,
			ItemID:     incoming.ChatID,
			Body:       models.NotifBodyChatMention,
			Message:    &incoming.Body,
			ParentName: chat.Name,
			CreatedBy:  c.userID,
		}

		createdFor, err := database.NotifTableCreateUserNotification(ctx, c.hub.store.db, notification)
		if err != nil {
			slog.Error(
				"unable to create chat mention notification",
				"user_id", c.userID,
				"band_id", c.bandID,
				"chat_id", incoming.ChatID,
				"recipient_id", recipientID,
				"error", err,
			)
			continue
		}

		notified[recipientID] = true
		c.hub.PublishNotification(c.bandID, createdFor)
	}
}

func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)

	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			err := c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err != nil {
				return
			}

			if !ok {
				c.conn.WriteMessage(
					websocket.CloseMessage,
					[]byte{},
				)
				return
			}

			err = c.conn.WriteMessage(
				websocket.TextMessage,
				message,
			)
			if err != nil {
				slog.Error(
					"WebSocket write error",
					"user_id", c.userID,
					"band_id", c.bandID,
					"error", err,
				)
				return
			}

		case <-ticker.C:
			err := c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err != nil {
				return
			}

			err = c.conn.WriteMessage(
				websocket.PingMessage,
				nil,
			)
			if err != nil {
				return
			}
		}
	}
}

func (c *Client) handlePushPresence(ctx context.Context, message []byte) {
	var incoming struct {
		Type     string `json:"type"`
		Endpoint string `json:"endpoint"`
		Visible  bool   `json:"visible"`
	}

	if err := json.Unmarshal(message, &incoming); err != nil {
		pushdiagnostics.Log("push presence report rejected",
			"user_id", c.userID, "connection_id", c.connectionID, "reason", "invalid_json")
		return
	}

	endpointID := pushdiagnostics.EndpointID(incoming.Endpoint)
	pushdiagnostics.Log("push presence report received",
		"user_id", c.userID, "connection_id", c.connectionID,
		"endpoint_id", endpointID, "visible", incoming.Visible)
	if incoming.Type != "push_presence" || incoming.Endpoint == "" {
		pushdiagnostics.Log("push presence report rejected",
			"user_id", c.userID, "connection_id", c.connectionID,
			"endpoint_id", endpointID, "reason", "invalid_type_or_missing_endpoint")
		return
	}

	if incoming.Endpoint != c.pushEndpoint {
		owned, err := c.hub.notificationStore.PushSubscriptionBelongsToUser(ctx, c.userID, incoming.Endpoint)
		if err != nil {
			pushdiagnostics.Log("push presence ownership check failed",
				"user_id", c.userID, "connection_id", c.connectionID,
				"endpoint_id", endpointID)
			slog.Error(
				"unable to verify push subscription",
				"error", err,
			)
			return
		}
		if !owned {
			pushdiagnostics.Log("push presence report rejected",
				"user_id", c.userID, "connection_id", c.connectionID,
				"endpoint_id", endpointID, "reason", "subscription_not_owned")
			return
		}

		c.pushEndpoint = incoming.Endpoint
		pushdiagnostics.Log("push presence ownership accepted",
			"user_id", c.userID, "connection_id", c.connectionID, "endpoint_id", endpointID)
	}

	c.hub.PushPresence.update(c, incoming.Endpoint, incoming.Visible)
}
