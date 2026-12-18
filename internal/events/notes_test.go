package events

import (
	"bandplan/internal/auth"
	"bandplan/internal/database"
	"bandplan/internal/models"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func eventNotesRequest(method, target, body string) *http.Request {
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return r.WithContext(auth.WithContext(r.Context(), auth.Context{
		User: models.User{
			UserID: "user-id", Permissions: models.Permissions{EditEvents: true},
		},
		CurrentBand: models.Band{BandID: "band-id"},
	}))
}

func TestEventNotesRequireEventID(t *testing.T) {
	h := Handler{}
	for _, handler := range []http.HandlerFunc{h.Notes, h.NotesEdit} {
		w := httptest.NewRecorder()
		handler(w, eventNotesRequest(http.MethodGet, "/event/notes", ""))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("status = %d; want 400", w.Code)
		}
	}
}

func TestEventNotesRequireAuth(t *testing.T) {
	h := Handler{}
	for _, handler := range []http.HandlerFunc{
		h.Notes, h.NotesEdit, h.NotesUpdate,
	} {
		w := httptest.NewRecorder()
		handler(w, httptest.NewRequest(http.MethodGet, "/event/notes?event-id=event-id", nil))
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d; want 500", w.Code)
		}
	}
}

func TestEventNotesDoNotExposeEventsOutsideCurrentBand(t *testing.T) {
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

	h := Handler{}
	for _, test := range []struct {
		method, target, body string
		handler              http.HandlerFunc
	}{
		{http.MethodGet, "/event/notes?event-id=event-id", "", h.Notes},
		{http.MethodGet, "/event/notes/edit?event-id=event-id", "", h.NotesEdit},
		{http.MethodPost, "/event/notes/update", "event-id=event-id&value=new", h.NotesUpdate},
	} {
		mock.ExpectQuery(`SELECT[\s\S]+FROM events e`).
			WithArgs("event-id", "band-id").
			WillReturnRows(sqlmock.NewRows([]string{"event_id"}))
		w := httptest.NewRecorder()
		test.handler(w, eventNotesRequest(test.method, test.target, test.body))
		if w.Code != http.StatusNotFound {
			t.Fatalf("%s: status = %d; want 404", test.target, w.Code)
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestEventNotesUpdateRejectsOversizedBody(t *testing.T) {
	w := httptest.NewRecorder()
	(&Handler{}).NotesUpdate(w, eventNotesRequest(
		http.MethodPost, "/event/notes/update",
		"event-id=event-id&value="+strings.Repeat("x", 1<<20),
	))
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d; want 413", w.Code)
	}
}
