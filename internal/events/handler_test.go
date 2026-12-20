package events

import (
	"bandplan/internal/auth"
	"bandplan/internal/models"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEventsHandlerMissingAuthContext(t *testing.T) {
	handler := Handler{}
	tests := []struct {
		method string
		path   string
		handle http.HandlerFunc
	}{
		{http.MethodGet, "/events", handler.EventsPage},
		{http.MethodGet, "/events/create", handler.Create},
		{http.MethodPost, "/events/save", handler.Save},
		{http.MethodGet, "/event", handler.Page},
		{http.MethodGet, "/event/notes", handler.Notes},
		{http.MethodGet, "/event/notes/edit", handler.NotesEdit},
		{http.MethodPost, "/event/notes/update", handler.NotesUpdate},
		{http.MethodGet, "/event/edit", handler.Edit},
		{http.MethodPost, "/event/update", handler.Update},
		{http.MethodPost, "/event/checklists/add", handler.ChecklistAdd},
		{http.MethodPost, "/event/checklists/delete", handler.ChecklistDelete},
		{http.MethodPost, "/event/checklists/template/remove", handler.ChecklistTemplateRemove},
		{http.MethodPost, "/event/attendance", handler.EventAttendanceUpdate},
		{http.MethodPost, "/event/delete", handler.Delete},
		{http.MethodPost, "/event/delete/series/future", handler.DeleteSeriesFuture},
		{http.MethodPost, "/event/delete/series/all", handler.DeleteSeriesAll},
		{http.MethodPost, "/event/temp-art/add", handler.EventTempArt},
		{http.MethodDelete, "/event/temp-art/delete", handler.EventTempArtDelete},
		{http.MethodGet, "/event/share/email", handler.EmailShare},
		{http.MethodPost, "/event/share/email", handler.Email},
	}

	for _, test := range tests {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, nil)
			recorder := httptest.NewRecorder()

			test.handle(recorder, request)

			if recorder.Code != http.StatusInternalServerError {
				t.Errorf("status code = %d; want %d", recorder.Code, http.StatusInternalServerError)
			}
		})
	}
}

func TestEventHandlersRequirePermission(t *testing.T) {
	h := Handler{}
	tests := []struct {
		name   string
		method string
		handle http.HandlerFunc
	}{
		{"create page", http.MethodGet, h.Create},
		{"create", http.MethodPost, h.Save},
		{"edit page", http.MethodGet, h.Edit},
		{"update", http.MethodPost, h.Update},
		{"edit notes", http.MethodGet, h.NotesEdit},
		{"update notes", http.MethodPost, h.NotesUpdate},
		{"delete", http.MethodPost, h.Delete},
		{"delete future", http.MethodPost, h.DeleteSeriesFuture},
		{"delete series", http.MethodPost, h.DeleteSeriesAll},
		{"upload artwork", http.MethodPost, h.EventTempArt},
		{"remove artwork", http.MethodDelete, h.EventTempArtDelete},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for _, isAdmin := range []bool{false, true} {
				request := httptest.NewRequest(test.method, "/", nil)
				request = request.WithContext(auth.WithContext(
					request.Context(),
					auth.Context{User: models.User{IsAdmin: isAdmin}},
				))
				recorder := httptest.NewRecorder()

				test.handle(recorder, request)

				if recorder.Code != http.StatusForbidden {
					t.Fatalf("admin=%v: status = %d; want 403", isAdmin, recorder.Code)
				}
			}
		})
	}
}

func TestEventHandlersWithPermissionReachValidation(t *testing.T) {
	h := Handler{}
	tests := []struct {
		name        string
		permissions models.Permissions
		handle      http.HandlerFunc
	}{
		{"create", models.Permissions{CreateEvents: true}, h.Save},
		{"edit", models.Permissions{EditEvents: true}, h.Update},
		{"update notes", models.Permissions{EditEvents: true}, h.NotesUpdate},
		{"delete future", models.Permissions{DeleteEvents: true}, h.DeleteSeriesFuture},
		{"delete series", models.Permissions{DeleteEvents: true}, h.DeleteSeriesAll},
		{"artwork with create", models.Permissions{CreateEvents: true}, h.EventTempArt},
		{"artwork with edit", models.Permissions{EditEvents: true}, h.EventTempArt},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/", nil)
			request = request.WithContext(auth.WithContext(
				request.Context(),
				auth.Context{User: models.User{Permissions: test.permissions}},
			))
			recorder := httptest.NewRecorder()

			test.handle(recorder, request)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status = %d; want 400", recorder.Code)
			}
		})
	}
}
