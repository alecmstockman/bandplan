package analytics_test

import (
	"bandplan/internal/analytics"
	"bandplan/internal/auth"
	"bandplan/internal/middleware"
	"bandplan/internal/models"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	collector "go.opentelemetry.io/proto/slim/otlp/collector/logs/v1"
	"google.golang.org/protobuf/proto"
)

func TestDeliveryAndChatPrivacy(t *testing.T) {
	const privateBody = "PRIVATE_CHAT_BODY_MUST_NEVER_REACH_POSTHOG"
	var mu sync.Mutex
	var events []json.RawMessage
	var logExports []*collector.ExportLogsServiceRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if bytes.Contains(body, []byte(privateBody)) {
			t.Error("private chat content reached the ingestion endpoint")
		}
		mu.Lock()
		defer mu.Unlock()
		if r.URL.Path == "/i/v1/logs" {
			if r.Header.Get("Authorization") != "Bearer phc_test" {
				t.Error("log export is missing its project token")
			}
			export := new(collector.ExportLogsServiceRequest)
			if err := proto.Unmarshal(body, export); err != nil {
				t.Error(err)
			}
			logExports = append(logExports, export)
			w.Header().Set("Content-Type", "application/x-protobuf")
			return
		}
		var batch struct {
			Batch []json.RawMessage `json:"batch"`
		}
		if err := json.Unmarshal(body, &batch); err != nil {
			t.Error(err)
		}
		events = append(events, batch.Batch...)
		w.Header().Set("Content-Type", "application/json")
		results := map[string]any{}
		for _, raw := range batch.Batch {
			var event struct {
				UUID string `json:"uuid"`
			}
			if err := json.Unmarshal(raw, &event); err != nil {
				t.Error(err)
			}
			results[event.UUID] = map[string]string{"result": "ok"}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"results": results})
	}))
	t.Cleanup(server.Close)
	t.Setenv("POSTHOG_PROJECT_TOKEN", "phc_test")
	t.Setenv("POSTHOG_HOST", server.URL)
	t.Setenv("APP_ENV", "development")
	if err := analytics.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = analytics.Close() })

	var localLogs bytes.Buffer
	logger := slog.New(analytics.WrapSlogHandler(slog.NewJSONHandler(&localLogs, nil), func(ctx context.Context) string {
		if user, err := auth.FromContext(ctx); err == nil {
			return user.User.UserID
		}
		return "bandplan-server"
	}))
	ctx := analytics.WithDistinctID(context.Background(), "test-user")
	analytics.IdentifyUser("test-user", map[string]any{"email": "test@example.invalid", "name": "Test User"})
	analytics.Capture(ctx, "user_logged_in", nil)
	analytics.CaptureFor("test-user", "chat_message_sent", map[string]any{
		"band_id": "test-band", "chat_id": "test-chat", "is_reply": true, "mentions": 2,
		"body": privateBody, "preview": privateBody, "reply_to_body": privateBody,
		"mentioned_user_ids": []string{privateBody}, "message": map[string]any{"body": privateBody},
	})
	// An unauthenticated capture must not enqueue an event.
	analytics.Capture(context.Background(), "must_not_be_sent", nil)

	route := middleware.RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := auth.WithContext(r.Context(), auth.Context{User: models.User{UserID: "test-user"}})
		logger.WarnContext(ctx, "unable to save WebSocket chat message", "error", errors.New(privateBody),
			"body", privateBody, "token", privateBody)
	}))
	route.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/test", nil))
	analytics.Logger().Info("bandplan server listening")
	if err := analytics.Close(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(localLogs.String(), privateBody) {
		t.Error("original server error details were lost")
	}

	mu.Lock()
	defer mu.Unlock()
	if len(events) != 4 {
		t.Fatalf("received %d events, want identify, login, chat activity, and exception", len(events))
	}
	seen := map[string]bool{}
	for _, raw := range events {
		var event struct {
			Event      string         `json:"event"`
			DistinctID string         `json:"distinct_id"`
			Properties map[string]any `json:"properties"`
		}
		if err := json.Unmarshal(raw, &event); err != nil {
			t.Fatal(err)
		}
		seen[event.Event] = true
		if event.DistinctID != "test-user" {
			t.Errorf("%s lost its user identity: %s", event.Event, raw)
		}
		switch event.Event {
		case "chat_message_sent":
			for key, want := range map[string]any{"band_id": "test-band", "chat_id": "test-chat", "is_reply": true, "mentions": float64(2)} {
				if event.Properties[key] != want {
					t.Errorf("chat property %s = %v, want %v", key, event.Properties[key], want)
				}
			}
			for _, key := range []string{"body", "preview", "reply_to_body", "mentioned_user_ids", "message"} {
				if _, ok := event.Properties[key]; ok {
					t.Errorf("chat event includes forbidden property %s", key)
				}
			}
		case "$exception":
			if event.Properties["request_id"] == "" || event.Properties["request_id"] == nil {
				t.Error("exception is missing the request ID for server-log correlation")
			}
			for _, key := range []string{"body", "error", "token"} {
				if _, ok := event.Properties[key]; ok {
					t.Errorf("exception includes raw log attribute %s", key)
				}
			}
		}
	}
	for _, name := range []string{"$identify", "user_logged_in", "chat_message_sent", "$exception"} {
		if !seen[name] {
			t.Errorf("missing event %s", name)
		}
	}
	if len(logExports) != 1 {
		t.Fatalf("received %d log exports, want 1", len(logExports))
	}
	resources := logExports[0].GetResourceLogs()
	if len(resources) != 1 || len(resources[0].GetScopeLogs()) != 1 {
		t.Fatal("log export has no resource/scope")
	}
	records := resources[0].GetScopeLogs()[0].GetLogRecords()
	if len(records) != 1 || records[0].GetBody().GetStringValue() != "bandplan server listening" {
		t.Fatalf("unexpected exported logs: %v", records)
	}
}

func TestMissingTokenDisablesAnalytics(t *testing.T) {
	t.Setenv("POSTHOG_PROJECT_TOKEN", "")
	t.Setenv("APP_ENV", "production")
	if err := analytics.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = analytics.Close() })
	if analytics.Client() != nil {
		t.Fatal("analytics should be disabled without a token")
	}
	analytics.IdentifyUser("user", nil)
	analytics.CaptureFor("user", "test", nil)
	analytics.Logger().Info("discarded")
	next := slog.NewJSONHandler(io.Discard, nil)
	if analytics.WrapSlogHandler(next, nil) != next {
		t.Error("disabled analytics changed the app's logger")
	}
}
