package realtime

import (
	"bandplan/internal/database"
	"bandplan/internal/models"
	"bandplan/internal/notifications"
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/websocket"
)

func TestLogReadErrorCountsAbnormalDisconnectWithoutLoggingCloseText(t *testing.T) {
	var output bytes.Buffer
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })

	hub := NewHub()
	client := &Client{hub: hub, clientType: notificationClient}
	client.logReadError(context.Background(), &websocket.CloseError{Code: websocket.CloseNormalClosure})
	if output.Len() != 0 || hub.abnormalDisconnects.Load() != 0 {
		t.Fatal("normal closure should be silent")
	}

	client.logReadError(context.Background(), &websocket.CloseError{Code: websocket.CloseAbnormalClosure, Text: "unexpected EOF"})
	if !strings.Contains(output.String(), "level=DEBUG") || hub.abnormalDisconnects.Load() != 1 {
		t.Fatalf("abnormal closure should be counted and logged at debug level: %s", &output)
	}

	output.Reset()
	client.logReadError(context.Background(), &websocket.CloseError{Code: websocket.CloseProtocolError, Text: "private close text"})
	log := output.String()
	if !strings.Contains(log, "level=ERROR") || !strings.Contains(log, "close_code=1002") || strings.Contains(log, "private close text") {
		t.Fatalf("protocol closure should log its code without the peer's close text: %s", log)
	}
}

func TestCreateChatNotificationsDispatchesPush(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	previousDB := database.DB
	database.DB = db
	t.Cleanup(func() {
		database.DB = previousDB
		db.Close()
	})

	mock.ExpectQuery("FROM chat_members").
		WithArgs("chat").
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "display_name", "profile_image_path"}).
			AddRow("sender", "Sender", "").
			AddRow("recipient", "Recipient", ""))
	mock.ExpectQuery("FROM chats c").
		WithArgs("chat", "band", "sender").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "chat_id", "band_id", "name", "slug", "is_primary",
			"image_id", "image_path", "created_at", "created_by", "updated_at", "updated_by",
		}).AddRow(1, "chat", "band", "Band Chat", "band-chat", false,
			"", "", time.Now(), "sender", time.Now(), "sender"))
	mock.ExpectExec("INSERT INTO notifications").
		WithArgs(sqlmock.AnyArg(), "band", "recipient", models.NotificationChatMention, "chat",
			models.NotifBodyChatMention, "sender", "Can you send the updated setlist?",
			nil, nil, "Band Chat", nil).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT COALESCE").
		WithArgs("recipient").
		WillReturnRows(sqlmock.NewRows([]string{"enabled"}).AddRow(true))

	type push struct {
		userID string
		body   models.PushNotifBody
		url    string
	}
	pushes := make(chan push, 4)
	hub := &Hub{broadcast: make(chan BroadcastMessage, 4)}
	client := &Client{
		hub:      hub,
		bandID:   "band",
		userID:   "sender",
		userName: "Alec",
		sendPush: func(_ context.Context, bandID, userID string, pushType models.PushNotifType, itemID, title, message string) error {
			if bandID != "band" {
				t.Errorf("push band ID = %q, want %q", bandID, "band")
			}
			if title != "Alec · BandPlan" {
				t.Errorf("push title = %q, want %q", title, "Alec · BandPlan")
			}
			if pushType != models.PushChatMessage {
				t.Errorf("push type = %q, want %q", pushType, models.PushChatMessage)
			}
			_, notificationURL := notifications.PushBodyAndURL(pushType, itemID, bandID)
			pushes <- push{userID, models.PushNotifBody(message), notificationURL}
			return nil
		},
	}

	client.createChatNotifications(context.Background(), IncomingMessage{
		ChatID:           "chat",
		Body:             "Can you send the updated setlist?",
		MentionedUserIDs: []string{"sender", "outsider", "recipient", "recipient"},
	})

	select {
	case got := <-pushes:
		want := push{"recipient", models.PushNotifBody("Can you send the updated setlist?"), "/chat?chat-id=chat&band-id=band"}
		if got != want {
			t.Fatalf("push = %+v, want %+v", got, want)
		}
	case <-time.After(time.Second):
		t.Fatal("no push dispatched")
	}

	if len(hub.broadcast) != 1 {
		t.Fatalf("got %d in-app notifications, want 1", len(hub.broadcast))
	}

	select {
	case extra := <-pushes:
		t.Fatalf("unexpected duplicate push: %+v", extra)
	case <-time.After(20 * time.Millisecond):
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestCreateChatNotificationsWithoutMentions(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	previousDB := database.DB
	database.DB = db
	t.Cleanup(func() {
		database.DB = previousDB
		db.Close()
	})

	mock.ExpectQuery("FROM chat_members").
		WithArgs("chat").
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "display_name", "profile_image_path"}).
			AddRow("sender", "Sender", "").
			AddRow("recipient", "Recipient", "").
			AddRow("other", "Other", "").
			AddRow("recipient", "Recipient", ""))

	pushes := make(chan string, 8)
	hub := &Hub{broadcast: make(chan BroadcastMessage, 4)}
	client := &Client{
		hub:    hub,
		bandID: "band",
		userID: "sender",
		sendPush: func(_ context.Context, bandID, userID string, pushType models.PushNotifType, itemID, title, message string) error {
			if bandID != "band" {
				t.Errorf("push band ID = %q, want %q", bandID, "band")
			}
			if title != "BandPlan" {
				t.Errorf("push title = %q, want %q", title, "BandPlan")
			}
			if pushType != models.PushChatMessage || itemID != "chat" || message != "Rehearsal is at 7!" {
				t.Errorf("unexpected push: type=%q item=%q body=%q", pushType, itemID, message)
			}
			pushes <- userID
			return nil
		},
	}

	client.createChatNotifications(context.Background(), IncomingMessage{
		ChatID: "chat",
		Body:   "Rehearsal is at 7!",
	})

	want := map[string]bool{"recipient": true, "other": true}
	for range 2 {
		select {
		case userID := <-pushes:
			if !want[userID] {
				t.Fatalf("unexpected or duplicate recipient %q", userID)
			}
			delete(want, userID)
		case <-time.After(time.Second):
			t.Fatal("missing chat message push")
		}
	}

	select {
	case userID := <-pushes:
		t.Fatalf("unexpected extra push to %q", userID)
	case <-time.After(20 * time.Millisecond):
	}

	if len(hub.broadcast) != 0 {
		t.Fatal("ordinary chat messages should not create in-app notifications")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
