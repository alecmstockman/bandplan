package handlers

import (
	"bandplan/src/models"
	"context"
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
		{"create page", http.MethodGet, h.HandlerEventCreate},
		{"create", http.MethodPost, h.HandlerEventSave},
		{"edit page", http.MethodGet, h.HandlerEventEdit},
		{"update", http.MethodPost, h.HandlerEventUpdate},
		{"edit notes", http.MethodGet, h.HandlerEventNotesEdit},
		{"update notes", http.MethodPost, h.HandlerEventNotesUpdate},
		{"delete", http.MethodPost, h.HandlerEventDelete},
		{"delete future", http.MethodPost, h.HandlerEventDeleteSeriesFuture},
		{"delete series", http.MethodPost, h.HandlerEventDeleteSeriesAll},
		{"upload artwork", http.MethodPost, h.HandlerEventTempArt},
		{"remove artwork", http.MethodDelete, h.HandlerEventTempArtDelete},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for _, isAdmin := range []bool{false, true} {
				request := httptest.NewRequest(test.method, "/", nil)
				request = request.WithContext(context.WithValue(
					request.Context(), AuthContextKey,
					AuthContext{User: models.User{IsAdmin: isAdmin}},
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
		{"create", models.Permissions{CreateEvents: true}, h.HandlerEventSave},
		{"edit", models.Permissions{EditEvents: true}, h.HandlerEventUpdate},
		{"update notes", models.Permissions{EditEvents: true}, h.HandlerEventNotesUpdate},
		{"delete future", models.Permissions{DeleteEvents: true}, h.HandlerEventDeleteSeriesFuture},
		{"delete series", models.Permissions{DeleteEvents: true}, h.HandlerEventDeleteSeriesAll},
		{"artwork with create", models.Permissions{CreateEvents: true}, h.HandlerEventTempArt},
		{"artwork with edit", models.Permissions{EditEvents: true}, h.HandlerEventTempArt},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/", nil)
			request = request.WithContext(context.WithValue(
				request.Context(), AuthContextKey,
				AuthContext{User: models.User{Permissions: test.permissions}},
			))
			recorder := httptest.NewRecorder()

			test.handle(recorder, request)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status = %d; want 400", recorder.Code)
			}
		})
	}
}
