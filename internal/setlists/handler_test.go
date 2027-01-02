package setlists

import (
	"bandplan/internal/auth"
	"bandplan/internal/models"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSetlistsHandlerMissingAuthContext(t *testing.T) {
	handler := Handler{}
	tests := []struct {
		method     string
		path       string
		handle     http.HandlerFunc
		wantStatus int
	}{
		{http.MethodGet, "/setlists", handler.SetlistsPage, http.StatusInternalServerError},
		{http.MethodGet, "/setlists/add", handler.SetlistsAdd, http.StatusInternalServerError},
		{http.MethodPost, "/setlists/temp-art/add", handler.SetlistTempArt, http.StatusInternalServerError},
		{http.MethodDelete, "/setlists/temp-art/delete", handler.SetlistTempArtDelete, http.StatusInternalServerError},
		{http.MethodPost, "/setlists/create", handler.Create, http.StatusInternalServerError},
		{http.MethodPost, "/setlists/delete", handler.Delete, http.StatusInternalServerError},
		{http.MethodGet, "/setlist", handler.Page, http.StatusInternalServerError},
		{http.MethodGet, "/setlist/info", handler.Info, http.StatusInternalServerError},
		{http.MethodGet, "/setlist/info/notes/edit", handler.InfoNotesEdit, http.StatusInternalServerError},
		{http.MethodPost, "/setlist/info/notes/save", handler.InfoNotesSave, http.StatusInternalServerError},
		{http.MethodPost, "/setlist/add", handler.SongAdd, http.StatusInternalServerError},
		{http.MethodGet, "/setlist/edit", handler.Edit, http.StatusInternalServerError},
		{http.MethodPost, "/setlist/update", handler.Update, http.StatusInternalServerError},
		{http.MethodPost, "/setlist/delete", handler.RemoveSong, http.StatusInternalServerError},
		{http.MethodPost, "/setlist/transition/delete", handler.RemoveTransition, http.StatusSeeOther},
		{http.MethodGet, "/setlist/add/songs", handler.SongsAddPage, http.StatusInternalServerError},
		{http.MethodPost, "/setlist/add/songs/save", handler.SongsAdd, http.StatusInternalServerError},
		{http.MethodGet, "/setlist/songs", handler.SetlistSongs, http.StatusInternalServerError},
		{http.MethodGet, "/setlist/transitions", handler.SetlistTransition, http.StatusInternalServerError},
		{http.MethodGet, "/setlist/breaks", handler.SetlistBreaks, http.StatusInternalServerError},
		{http.MethodGet, "/setlist/items", handler.SetlistItems, http.StatusInternalServerError},
		{http.MethodPost, "/setlist/delete/song", handler.RemoveSong, http.StatusInternalServerError},
		{http.MethodPost, "/setlist/delete/transition", handler.RemoveTransition, http.StatusSeeOther},
		{http.MethodPost, "/setlist/delete/break", handler.RemoveBreak, http.StatusInternalServerError},
		// Duplicate is a stub and returns an empty response.
		{http.MethodPost, "/setlist/dublicate", handler.Duplicate, http.StatusOK},
		{http.MethodGet, "/setlist/reorder", handler.Reorder, http.StatusInternalServerError},
		{http.MethodPost, "/setlist/reorder/save", handler.ReorderSave, http.StatusInternalServerError},
		{http.MethodGet, "/setlist/time/songs", handler.SongsTime, http.StatusInternalServerError},
		{http.MethodGet, "/setlist/time/transitions", handler.TransitionsTime, http.StatusInternalServerError},
		{http.MethodGet, "/setlist/time/breaks", handler.BreaksTime, http.StatusInternalServerError},
		{http.MethodGet, "/setlist/time/items", handler.ItemsTime, http.StatusSeeOther},
		{http.MethodGet, "/setlist/share/email", handler.ShareEmailOptions, http.StatusInternalServerError},
		{http.MethodPost, "/setlist/share/email", handler.ShareEmail, http.StatusInternalServerError},
		{http.MethodGet, "/setlist/notes", handler.Notes, http.StatusInternalServerError},
		{http.MethodGet, "/setlist/notes/edit", handler.NotesEdit, http.StatusInternalServerError},
		{http.MethodPost, "/setlist/notes/save", handler.NotesSave, http.StatusInternalServerError},
		{http.MethodGet, "/setlist/item/edit", handler.ItemEdit, http.StatusInternalServerError},
		{http.MethodPost, "/setlist/item/save", handler.ItemSave, http.StatusInternalServerError},
		{http.MethodGet, "/setlist/item/cancel", handler.ItemPopup, http.StatusInternalServerError},
		{http.MethodGet, "/setlist/setlist-id/export/pdf", handler.ExportPDF, http.StatusInternalServerError},
		{http.MethodGet, "/transition", handler.TransitionPage, http.StatusInternalServerError},
		{http.MethodGet, "/transition/lyrics", handler.TransitionLyrics, http.StatusInternalServerError},
		{http.MethodGet, "/transition/notes", handler.TransitionNotes, http.StatusInternalServerError},
		{http.MethodGet, "/transition/text/edit", handler.TransitionTextEdit, http.StatusInternalServerError},
		{http.MethodPost, "/transition/text/edit", handler.TransitionTextEdit, http.StatusInternalServerError},
		{http.MethodGet, "/transition/create", handler.TransitionCreate, http.StatusInternalServerError},
		{http.MethodPost, "/transition/save", handler.TransitionSave, http.StatusInternalServerError},
		{http.MethodGet, "/transition/edit", handler.TransitionEdit, http.StatusInternalServerError},
		{http.MethodPost, "/transition/update", handler.TransitionUpdate, http.StatusInternalServerError},
		{http.MethodPost, "/transition/delete", handler.TransitionDelete, http.StatusInternalServerError},
		{http.MethodGet, "/break", handler.BreakPage, http.StatusInternalServerError},
		{http.MethodGet, "/break/notes", handler.BreakNotes, http.StatusInternalServerError},
		{http.MethodGet, "/break/notes/edit", handler.BreakNotesEdit, http.StatusInternalServerError},
		{http.MethodPost, "/break/notes/edit", handler.BreakNotesEdit, http.StatusInternalServerError},
		{http.MethodGet, "/break/create", handler.BreakCreate, http.StatusInternalServerError},
		{http.MethodPost, "/break/save", handler.BreakSave, http.StatusInternalServerError},
		{http.MethodGet, "/break/edit", handler.BreakEdit, http.StatusInternalServerError},
		{http.MethodPost, "/break/update", handler.BreakUpdate, http.StatusInternalServerError},
		{http.MethodPost, "/break/delete", handler.BreakDelete, http.StatusInternalServerError},
	}

	for _, test := range tests {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, nil)
			recorder := httptest.NewRecorder()

			test.handle(recorder, request)

			if recorder.Code != test.wantStatus {
				t.Errorf("status code = %d; want %d", recorder.Code, test.wantStatus)
			}
			if test.wantStatus == http.StatusOK && recorder.Body.Len() != 0 {
				t.Errorf("body = %q; want an empty response", recorder.Body.String())
			}
		})
	}
}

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
