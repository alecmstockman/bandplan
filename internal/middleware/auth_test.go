package middleware

import (
	"bandplan/internal/auth"
	"bandplan/internal/database"
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

type panicIdentityHandler struct {
	slog.Handler
	userID string
	panics int
}

func (h *panicIdentityHandler) Handle(ctx context.Context, r slog.Record) error {
	if r.Message == "panic recovered" {
		h.panics++
		if user, err := auth.FromContext(ctx); err == nil {
			h.userID = user.User.UserID
		}
	}
	return h.Handler.Handle(ctx, r)
}

func TestAuthenticatedPanicRetainsUserIdentity(t *testing.T) {
	for _, tc := range []struct {
		name     string
		wrap     func(http.Handler) http.Handler
		withBand bool
	}{
		{"RequireAuth", RequireAuth, true},
		{"RequireUser", RequireUser, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			oldDB := database.DB
			database.DB = db
			t.Cleanup(func() { database.DB = oldDB; _ = db.Close() })
			columns := []string{"id", "user_id", "name", "first_name", "last_name", "display_name",
				"email", "slug", "password_hash", "is_admin", "edit_band", "manage_members",
				"create_songs", "edit_songs", "delete_songs", "create_setlists", "edit_setlists",
				"delete_setlists", "create_events", "edit_events", "delete_events", "create_todos",
				"edit_todos", "delete_todos", "profile_image_id", "profile_image_path", "timezone",
				"is_email_verified", "last_login"}
			now := time.Now()
			values := []driver.Value{1, "test-user", "Test User", "Test", "User", "Test User",
				"test@example.invalid", "test-user", "hash", true, false, false,
				false, false, false, false, false, false, false, false, false, false, false, false,
				"", "", "UTC", true, now}
			if tc.withBand {
				columns = append(columns, "last_active_at")
				values = append(values, now)
			}
			columns = append(columns, "created_at", "updated_at")
			values = append(values, now, now)
			if tc.withBand {
				columns = append(columns, "band_db_id", "band_id", "band_name", "band_slug", "band_image_id",
					"band_image_path", "band_created_at", "band_created_by", "band_updated_at", "band_updated_by", "bands")
				values = append(values, 1, "test-band", "Test Band", "test-band", "", "", now, "test-user", now, "test-user", []byte(`[]`))
			}
			mock.ExpectQuery("SELECT").WillReturnRows(sqlmock.NewRows(columns).AddRow(values...))
			var output bytes.Buffer
			handler := &panicIdentityHandler{Handler: slog.NewJSONHandler(&output, nil)}
			oldLogger := slog.Default()
			slog.SetDefault(slog.New(handler))
			t.Cleanup(func() { slog.SetDefault(oldLogger) })
			request := httptest.NewRequest(http.MethodGet, "/protected", nil)
			request.AddCookie(&http.Cookie{Name: "session_token", Value: "test-token"})
			response := httptest.NewRecorder()
			MiddlewareRecover(tc.wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				panic("private panic details")
			}))).ServeHTTP(response, request)
			if response.Code != http.StatusInternalServerError || handler.panics != 1 || handler.userID != "test-user" {
				t.Fatalf("status=%d panic logs=%d user=%q logs=%s", response.Code, handler.panics, handler.userID, &output)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestAuthFailureLogLevels(t *testing.T) {
	for _, middleware := range []struct {
		name string
		wrap func(http.Handler) http.Handler
	}{
		{"RequireAuth", RequireAuth},
		{"RequireUser", RequireUser},
	} {
		for _, tc := range []struct {
			name   string
			cookie bool
			err    error
			level  string
		}{
			{"missing cookie", false, nil, "DEBUG"},
			{"missing or expired session", true, sql.ErrNoRows, "DEBUG"},
			{"wrapped missing session", true, fmt.Errorf("session lookup: %w", sql.ErrNoRows), "DEBUG"},
			{"database failure", true, errors.New("database unavailable"), "ERROR"},
		} {
			for _, htmx := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/htmx=%t", middleware.name, tc.name, htmx), func(t *testing.T) {
					db, mock, err := sqlmock.New()
					if err != nil {
						t.Fatal(err)
					}
					defer db.Close()
					oldDB := database.DB
					database.DB = db
					t.Cleanup(func() { database.DB = oldDB })

					var logs bytes.Buffer
					oldLogger := slog.Default()
					slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
					t.Cleanup(func() { slog.SetDefault(oldLogger) })

					r := httptest.NewRequest(http.MethodGet, "/protected", nil)
					if tc.cookie {
						r.AddCookie(&http.Cookie{Name: "session_token", Value: "test-token"})
						mock.ExpectQuery("SELECT").WillReturnError(tc.err)
					}
					if htmx {
						r.Header.Set("HX-Request", "true")
					}
					w := httptest.NewRecorder()
					middleware.wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
						t.Error("unauthenticated request reached next handler")
					})).ServeHTTP(w, r)

					wantStatus, redirectHeader := http.StatusSeeOther, "Location"
					if htmx {
						wantStatus, redirectHeader = http.StatusUnauthorized, "HX-Redirect"
					}
					if w.Code != wantStatus || w.Header().Get(redirectHeader) != "/login" {
						t.Fatalf("unexpected response: status=%d headers=%v", w.Code, w.Header())
					}
					if logs.Len() == 0 {
						t.Fatal("expected authentication failure log")
					}
					lines := bytes.Split(bytes.TrimSpace(logs.Bytes()), []byte("\n"))
					if len(lines) != 1 {
						t.Fatalf("got %d log entries, want exactly one: %s", len(lines), logs.String())
					}
					for _, line := range lines {
						var entry struct {
							Level string `json:"level"`
						}
						if err := json.Unmarshal(line, &entry); err != nil {
							t.Fatal(err)
						}
						if entry.Level != tc.level {
							t.Errorf("log level = %s, want %s: %s", entry.Level, tc.level, line)
						}
					}
					if err := mock.ExpectationsWereMet(); err != nil {
						t.Fatal(err)
					}
				})
			}
		}
	}
}
