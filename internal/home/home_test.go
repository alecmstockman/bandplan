package home

import (
	"bandplan/internal/auth"
	"bandplan/internal/database"
	"bandplan/internal/models"
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestHandlerMissingAuthContext(t *testing.T) {
	handler := NewHandler(nil, NewService())
	for _, tt := range []struct {
		name   string
		method string
		handle http.HandlerFunc
	}{
		{name: "page", method: http.MethodGet, handle: handler.Page},
	} {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(tt.method, "/settings/notifications", nil)
			recorder := httptest.NewRecorder()

			tt.handle(recorder, request)

			if recorder.Code != http.StatusInternalServerError {
				t.Errorf("status code = %d; want %d", recorder.Code, http.StatusInternalServerError)
			}
		})
	}
}

func TestPageRendersNotifications(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}

	originalDB := database.DB
	database.DB = db
	t.Cleanup(func() {
		database.DB = originalDB
		db.Close()
	})

	mock.MatchExpectationsInOrder(false)

	rows := sqlmock.NewRows([]string{
		"id",
		"notification_id",
		"band_id",
		"user_id",
		"type",
		"item_id",
		"body",
		"message",
		"parent_id",
		"parent_type",
		"parent_name",
		"due_date",
		"start_time",
		"created_at",
		"created_by",
		"display_name",
		"profile_image_path",
		"read_at",
	}).AddRow(
		1,
		"notification-1",
		"band-1",
		"user-1",
		models.NotificationSongCreated,
		"song-1",
		"A song was added",
		nil,
		nil,
		nil,
		"",
		nil,
		nil,
		time.Now(),
		"creator-1",
		"Alex",
		"",
		nil,
	)

	mock.ExpectQuery(`FROM notifications n`).
		WithArgs("user-1", "band-1").
		WillReturnRows(rows)

	mock.ExpectQuery(`FROM messages m`).
		WithArgs("user-1", "band-1").
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	mock.ExpectQuery(`FROM events e LEFT JOIN event_recurrence`).
		WithArgs("band-1", "user-1").
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	mock.ExpectQuery(`FROM todo_items i`).
		WithArgs("user-1", "band-1").
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	tmpl := template.Must(template.New("index.html").Parse(
		`{{range .Notifications}}<p>{{.Body}}</p>{{end}}`,
	))
	handler := NewHandler(tmpl, NewService())

	request := httptest.NewRequest(
		http.MethodGet, "/home", nil,
	)
	request = request.WithContext(auth.WithContext(
		request.Context(),
		auth.Context{
			User:        models.User{UserID: "user-1"},
			CurrentBand: models.Band{BandID: "band-1"},
		},
	))
	recorder := httptest.NewRecorder()

	handler.Page(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d; body = %s",
			recorder.Code, recorder.Body.String())
	}

	if !strings.Contains(
		recorder.Body.String(), "<p>A song was added</p>",
	) {
		t.Errorf("notification missing from response: %s",
			recorder.Body.String())
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("database expectations: %v", err)
	}
}

func TestPageReturnsErrorWhenRequestCanceled(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create database mock: %v", err)
	}

	originalDB := database.DB
	database.DB = db
	t.Cleanup(func() {
		database.DB = originalDB
		db.Close()
	})

	request := httptest.NewRequest(http.MethodGet, "/home", nil)
	ctx := auth.WithContext(request.Context(), auth.Context{
		User:        models.User{UserID: "user-1"},
		CurrentBand: models.Band{BandID: "band-1"},
	})
	ctx, cancel := context.WithCancel(ctx)
	cancel()
	request = request.WithContext(ctx)

	handler := NewHandler(nil, NewService())
	recorder := httptest.NewRecorder()
	handler.Page(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d; want %d", recorder.Code, http.StatusInternalServerError)
	}
	if got := recorder.Body.String(); got != "Unable to load page\n" {
		t.Errorf("body = %q; want %q", got, "Unable to load page\n")
	}
	if got := recorder.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q; want %q", got, "no-store")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("database expectations: %v", err)
	}
}
