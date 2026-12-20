package songs

import (
	"bandplan/internal/auth"
	"bandplan/internal/models"
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSongTextPageData(t *testing.T) {
	song := models.Song{
		SongID:      "song-id",
		Title:       "Song Title",
		Lyrics:      "song lyrics",
		Description: "song description",
		Notes:       "song notes",
	}

	tests := []struct {
		field string
		label string
		value string
	}{
		{field: "lyrics", label: "Lyrics", value: song.Lyrics},
		{field: "description", label: "Description", value: song.Description},
		{field: "notes", label: "Notes", value: song.Notes},
	}

	for _, test := range tests {
		t.Run(test.field, func(t *testing.T) {
			data, ok := songTextPageData(song, test.field, "csrf-token")
			if !ok {
				t.Fatalf("songTextPageData(%q) returned invalid", test.field)
			}
			if data.Label != test.label || data.Value != test.value {
				t.Fatalf("data = %#v; want label %q and value %q", data, test.label, test.value)
			}
		})
	}

	if _, ok := songTextPageData(song, "title", "csrf-token"); ok {
		t.Fatal("songTextPageData accepted invalid field")
	}
}

func TestSongsHandlerMissingAuthContext(t *testing.T) {
	handler := Handler{}
	tests := []struct {
		method string
		path   string
		handle http.HandlerFunc
	}{
		{http.MethodGet, "/songs", handler.SongsPage},
		{http.MethodGet, "/song/create", handler.Create},
		{http.MethodPost, "/songs/temp-art/add", handler.SongTempArt},
		{http.MethodDelete, "/songs/temp-art/delete", handler.SongTempArtDelete},
		{http.MethodPost, "/song/save", handler.Save},
		{http.MethodGet, "/songs/search", handler.Search},
		{http.MethodGet, "/songs/itunes/query", handler.ITunesQueryPage},
		{http.MethodGet, "/songs/itunes/download", handler.ITunesQuery},
		{http.MethodGet, "/songs/itunes/results", handler.ITunesResults},
		{http.MethodPost, "/songs/itunes/create", handler.ITunesAddSong},
		{http.MethodGet, "/song", handler.Page},
		{http.MethodGet, "/song/edit", handler.Edit},
		{http.MethodPost, "/song/update", handler.Update},
		{http.MethodPost, "/songs/song/delete", handler.Delete},
		{http.MethodGet, "/song/lyrics?song-id=song-id", handler.Lyrics},
		{http.MethodGet, "/song/description?song-id=song-id", handler.Description},
		{http.MethodGet, "/song/notes?song-id=song-id", handler.Notes},
		{http.MethodGet, "/song/text/edit?song-id=song-id&field=lyrics", handler.TextEdit},
		{http.MethodPost, "/song/text/update", handler.TextUpdate},
		{http.MethodGet, "/song/chart", handler.ChartPage},
		{http.MethodPost, "/song/chart/upload", handler.ChartUpload},
		{http.MethodPost, "/song/chart/delete", handler.ChartDelete},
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

func TestHandlerSongsAdd_CreatePermissionRequired(t *testing.T) {
	for _, isAdmin := range []bool{false, true} {
		name := "member"
		if isAdmin {
			name = "admin"
		}
		t.Run(name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/song/save", nil)
			request = request.WithContext(auth.WithContext(
				request.Context(),
				auth.Context{User: models.User{IsAdmin: isAdmin}},
			))
			recorder := httptest.NewRecorder()

			(&Handler{}).Save(recorder, request)

			if recorder.Code != http.StatusForbidden {
				t.Fatalf("status code = %d; want %d", recorder.Code, http.StatusForbidden)
			}
			if location := recorder.Header().Get("Location"); location != "" {
				t.Errorf("unexpected redirect: %q", location)
			}
		})
	}
}

func TestHandlerSongDelete_DeletePermissionRequired(t *testing.T) {
	for _, isAdmin := range []bool{false, true} {
		name := "member"
		if isAdmin {
			name = "admin"
		}
		t.Run(name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/songs/song/delete", nil)
			request = request.WithContext(auth.WithContext(
				request.Context(),
				auth.Context{User: models.User{IsAdmin: isAdmin}},
			))
			recorder := httptest.NewRecorder()

			(&Handler{}).Delete(recorder, request)

			if recorder.Code != http.StatusForbidden {
				t.Fatalf("status code = %d; want %d", recorder.Code, http.StatusForbidden)
			}
			if redirect := recorder.Header().Get("HX-Redirect"); redirect != "" {
				t.Errorf("unexpected redirect: %q", redirect)
			}
		})
	}
}

func TestHandlerSongDelete_WithPermissionValidatesSongID(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/songs/song/delete", nil)
	request = request.WithContext(auth.WithContext(
		request.Context(),
		auth.Context{User: models.User{Permissions: models.Permissions{DeleteSongs: true}}},
	))
	recorder := httptest.NewRecorder()

	(&Handler{}).Delete(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status code = %d; want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestHandlerSongsAdd_MissingSongTitle(t *testing.T) {

	var body bytes.Buffer

	form := multipart.NewWriter(&body)

	if err := form.Close(); err != nil {
		t.Fatalf("unable to close multipart form: %v", err)
	}

	request := httptest.NewRequest(
		http.MethodPost,
		"/song/save",
		&body,
	)

	request.Header.Set("Content-Type", form.FormDataContentType())

	ctx := auth.WithContext(
		request.Context(),
		auth.Context{
			User: models.User{
				Permissions: models.Permissions{CreateSongs: true},
			},
		},
	)

	request = request.WithContext(ctx)

	recorder := httptest.NewRecorder()
	handler := Handler{}

	handler.Save(recorder, request)

	response := recorder.Result()
	defer response.Body.Close()

	if response.StatusCode != http.StatusSeeOther {
		t.Errorf(
			"status code = %d; want %d",
			response.StatusCode,
			http.StatusSeeOther,
		)
	}

	location := response.Header.Get("Location")

	if location != "/song/create" {
		t.Errorf(
			"redirect location = %q; want %q",
			location,
			"/song/create",
		)
	}
}

func TestHandlerSongsAdd_InvalidReleaseDate(t *testing.T) {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)

	if err := form.WriteField("song-title", "Test Song"); err != nil {
		t.Fatalf("unable to add song title: %v", err)
	}

	if err := form.WriteField("artist-name", "Test Artist"); err != nil {
		t.Fatalf("unable to add artist name: %v", err)
	}

	if err := form.WriteField("release-date", "not-a-date"); err != nil {
		t.Fatalf("unable to add release date: %v", err)
	}

	if err := form.WriteField("minutes", "0"); err != nil {
		t.Fatalf("unable to add minutes: %v", err)
	}

	if err := form.WriteField("seconds", "0"); err != nil {
		t.Fatalf("unable to add seconds: %v", err)
	}

	if err := form.Close(); err != nil {
		t.Fatalf("unable to close multipart form: %v", err)
	}

	request := httptest.NewRequest(
		http.MethodPost,
		"/song/save",
		&body,
	)

	request.Header.Set("Content-Type", form.FormDataContentType())

	ctx := auth.WithContext(
		request.Context(),
		auth.Context{
			User: models.User{
				Permissions: models.Permissions{CreateSongs: true},
			},
		},
	)

	request = request.WithContext(ctx)

	recorder := httptest.NewRecorder()
	handler := Handler{}

	handler.Save(recorder, request)

	response := recorder.Result()
	defer response.Body.Close()

	if response.StatusCode != http.StatusBadRequest {
		t.Errorf(
			"status code = %d; want %d",
			response.StatusCode,
			http.StatusBadRequest,
		)
	}
}
