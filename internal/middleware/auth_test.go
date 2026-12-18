package middleware

import (
	"bandplan/internal/database"
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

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
