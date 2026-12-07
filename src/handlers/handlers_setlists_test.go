package handlers

import (
	"bandplan/src/models"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSetlistHandlersRequirePermission(t *testing.T) {
	h := Handler{}
	tests := []struct {
		name   string
		method string
		handle http.HandlerFunc
	}{
		{"add page", http.MethodGet, h.HandlerSetlistsAddPage},
		{"create", http.MethodPost, h.HandlerSetlistsCreate},
		{"upload artwork", http.MethodPost, h.HandlerSetlistsTempArt},
		{"reset artwork", http.MethodDelete, h.HandlerSetlistsTempArtDelete},
		{"edit page", http.MethodGet, h.HandlerSetlistEditPage},
		{"update", http.MethodPost, h.HandlerSetlistUpdate},
		{"delete", http.MethodPost, h.HandlerSetlistsDelete},
		{"add song", http.MethodPost, h.HandlerSetlistAddSong},
		{"add songs page", http.MethodGet, h.HandlerSetlistAddSongs},
		{"add songs", http.MethodPost, h.HandlerSetlistAddSongsSave},
		{"reorder page", http.MethodGet, h.HandlerSetlistReorder},
		{"reorder", http.MethodPost, h.HandlerSetlistReorderSave},
		{"remove song", http.MethodPost, h.HandlerSetlistDeleteSong},
		{"remove transition", http.MethodPost, h.HandlerSetlistDeleteTransition},
		{"remove break", http.MethodPost, h.HandlerSetlistDeleteBreak},
		{"edit notes", http.MethodGet, h.HandlerSetlistEditNotesPage},
		{"save notes", http.MethodPost, h.HandlerSetlistSaveNotesPage},
		{"edit info notes", http.MethodGet, h.HandlerSetlistInfoEditNotes},
		{"save info notes", http.MethodPost, h.HandlerSetlistInfoSaveNotes},
		{"edit item", http.MethodGet, h.HandlerSetlistEditInfoCard},
		{"save item", http.MethodPost, h.HandlerSetlistSaveInfoCard},
		{"create transition page", http.MethodGet, h.HandlerTransitionCreatePage},
		{"create transition", http.MethodPost, h.HandlerTransitionSave},
		{"edit transition page", http.MethodGet, h.HandlerTransitionEditPage},
		{"update transition", http.MethodPost, h.HandlerTransitionUpdate},
		{"delete transition", http.MethodPost, h.HandlerDeleteTransition},
		{"create break page", http.MethodGet, h.HandlerBreakCreatePage},
		{"create break", http.MethodPost, h.HandlerBreakSave},
		{"edit break page", http.MethodGet, h.HandlerBreakEditPage},
		{"update break", http.MethodPost, h.HandlerBreakUpdate},
		{"delete break", http.MethodPost, h.HandlerDeleteBreak},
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

func TestSetlistHandlersWithPermissionReachValidation(t *testing.T) {
	h := Handler{}
	tests := []struct {
		name        string
		permissions models.Permissions
		handle      http.HandlerFunc
	}{
		{"create", models.Permissions{CreateSetlists: true}, h.HandlerSetlistsCreate},
		{"edit", models.Permissions{EditSetlists: true}, h.HandlerSetlistInfoSaveNotes},
		{"artwork with create", models.Permissions{CreateSetlists: true}, h.HandlerSetlistsTempArt},
		{"artwork with edit", models.Permissions{EditSetlists: true}, h.HandlerSetlistsTempArt},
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
