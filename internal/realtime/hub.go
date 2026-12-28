package realtime

import (
	"bandplan/internal/database"
	"bandplan/internal/notifications"
	"context"
	"log/slog"
	"sync/atomic"
	"time"
)

type BroadcastMessage struct {
	ClientType ClientType
	ItemID     string
	BandID     string
	UserID     string
	Message    []byte
}

type Hub struct {
	clients             map[*Client]bool
	broadcast           chan BroadcastMessage
	register            chan *Client
	unregister          chan *Client
	PushPresence        *PushPresence
	store               *Store
	notificationStore   *notifications.Store
	abnormalDisconnects atomic.Uint64
}

func NewHub(store *Store, notificationStore *notifications.Store) *Hub {
	return &Hub{
		clients:           make(map[*Client]bool),
		broadcast:         make(chan BroadcastMessage),
		register:          make(chan *Client),
		unregister:        make(chan *Client),
		PushPresence:      NewPushPresence(),
		store:             store,
		notificationStore: notificationStore,
	}
}

func (h *Hub) Run() {
	const disconnectInterval = time.Minute
	ticker := time.NewTicker(disconnectInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if count := h.abnormalDisconnects.Swap(0); count > 0 {
				slog.Info("WebSocket abnormal disconnects", "count", count, "interval_seconds", disconnectInterval.Seconds())
			}

		case client := <-h.register:
			h.clients[client] = true

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}

		case broadcast := <-h.broadcast:
			for client := range h.clients {
				if client.bandID != broadcast.BandID {
					continue
				}
				if client.clientType != broadcast.ClientType {
					continue
				}
				switch broadcast.ClientType {
				case chatClient:
					if !client.chatIDs[broadcast.ItemID] {
						continue
					}
				case notificationClient:
					if client.userID != broadcast.UserID {
						continue
					}
				default:
					continue
				}

				select {
				case client.send <- broadcast.Message:
				default:
					close(client.send)
					delete(h.clients, client)
				}

			}
		}
	}
}

func (h *Hub) PublishNotification(bandID, recipientUserID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if !database.UserNotificationsAllow(ctx, h.store.db, recipientUserID, "app") {
		return
	}
	h.broadcast <- BroadcastMessage{
		ClientType: notificationClient,
		BandID:     bandID,
		UserID:     recipientUserID,
		Message:    []byte(`{"type":"notification_message"}`),
	}
}
