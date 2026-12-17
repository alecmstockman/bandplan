package events

import (
	"bandplan/internal/auth"
	"bandplan/src/models"
	"net/http"
	"net/http/httptest"
	"testing"
)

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
		{"edit notes", http.MethodGet, h.HandlerEventNotesEdit},
		{"update notes", http.MethodPost, h.HandlerEventNotesUpdate},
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
		{"update notes", models.Permissions{EditEvents: true}, h.HandlerEventNotesUpdate},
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
