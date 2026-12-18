package setlists

import (
	"bandplan/internal/auth"
	"bandplan/internal/models"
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
		{"add page", http.MethodGet, h.SetlistsAdd},
		{"create", http.MethodPost, h.Create},
		{"upload artwork", http.MethodPost, h.SetlistTempArt},
		{"reset artwork", http.MethodDelete, h.SetlistTempArtDelete},
		{"edit page", http.MethodGet, h.Edit},
		{"update", http.MethodPost, h.Update},
		{"delete", http.MethodPost, h.Delete},
		{"add song", http.MethodPost, h.SongAdd},
		{"add songs page", http.MethodGet, h.SongsAddPage},
		{"add songs", http.MethodPost, h.SongsAdd},
		{"reorder page", http.MethodGet, h.Reorder},
		{"reorder", http.MethodPost, h.ReorderSave},
		{"remove song", http.MethodPost, h.RemoveSong},
		{"remove transition", http.MethodPost, h.RemoveTransition},
		{"remove break", http.MethodPost, h.RemoveBreak},
		{"edit notes", http.MethodGet, h.NotesEdit},
		{"save notes", http.MethodPost, h.NotesSave},
		{"edit info notes", http.MethodGet, h.InfoNotesEdit},
		{"save info notes", http.MethodPost, h.InfoNotesSave},
		{"edit item", http.MethodGet, h.ItemEdit},
		{"save item", http.MethodPost, h.ItemSave},
		{"create transition page", http.MethodGet, h.TransitionCreate},
		{"create transition", http.MethodPost, h.TransitionSave},
		{"edit transition page", http.MethodGet, h.TransitionEdit},
		{"update transition", http.MethodPost, h.TransitionUpdate},
		{"delete transition", http.MethodPost, h.TransitionDelete},
		{"create break page", http.MethodGet, h.BreakCreate},
		{"create break", http.MethodPost, h.BreakSave},
		{"edit break page", http.MethodGet, h.BreakEdit},
		{"update break", http.MethodPost, h.BreakUpdate},
		{"delete break", http.MethodPost, h.BreakDelete},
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

func TestSetlistHandlersWithPermissionReachValidation(t *testing.T) {
	h := Handler{}
	tests := []struct {
		name        string
		permissions models.Permissions
		handle      http.HandlerFunc
	}{
		{"create", models.Permissions{CreateSetlists: true}, h.Create},
		{"edit", models.Permissions{EditSetlists: true}, h.InfoNotesSave},
		{"artwork with create", models.Permissions{CreateSetlists: true}, h.SetlistTempArt},
		{"artwork with edit", models.Permissions{EditSetlists: true}, h.SetlistTempArt},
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
