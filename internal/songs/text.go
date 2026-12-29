package songs

import (
	"bandplan/internal/auth"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/gorilla/csrf"
)

func (h *Handler) Lyrics(w http.ResponseWriter, r *http.Request) {
	h.Text(w, r, "lyrics")
}

func (h *Handler) Description(w http.ResponseWriter, r *http.Request) {
	h.Text(w, r, "description")
}

func (h *Handler) Notes(w http.ResponseWriter, r *http.Request) {
	h.Text(w, r, "notes")
}

func (h *Handler) Text(w http.ResponseWriter, r *http.Request, field string) {
	songID := strings.TrimSpace(r.URL.Query().Get("song-id"))
	if songID == "" {
		http.Error(w, "Song ID is required", http.StatusBadRequest)
		return
	}

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	data, err := h.service.SongData(r.Context(), authCtx.User, authCtx.CurrentBand, songID)
	if err != nil {
		slog.Error(
			"unable to load song text page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"song_id", songID,
			"field", field,
			"error", err,
		)
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "Unable to load song", http.StatusInternalServerError)
		return
	}

	pageData, ok := songTextPageData(data.Song, field, csrf.Token(r))
	if !ok {
		http.NotFound(w, r)
		return
	}

	pageData.User = authCtx.User
	pageData.CanEdit = authCtx.User.Permissions.EditSongs
	if err := h.tmpl.ExecuteTemplate(w, "lyrics.html", pageData); err != nil {
		slog.Error(
			"unable to load song text page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"song_id", songID,
			"field", field,
			"error", err,
		)
		http.Error(w, "Unable to load song text", http.StatusInternalServerError)
	}
}

func (h *Handler) TextEdit(w http.ResponseWriter, r *http.Request) {
	songID := strings.TrimSpace(r.URL.Query().Get("song-id"))
	field := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("field")))
	if songID == "" {
		http.Error(w, "Song ID is required", http.StatusBadRequest)
		return
	}

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	if !authCtx.User.Permissions.EditSongs {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	data, err := h.service.SongData(r.Context(), authCtx.User, authCtx.CurrentBand, songID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.Error(
			"unable to load song text editor",
			"request_id", requestlog.GetRequestID(r.Context()),
			"song_id", songID,
			"field", field,
			"error", err,
		)
		http.Error(w, "Unable to load song", http.StatusInternalServerError)
		return
	}

	pageData, ok := songTextPageData(data.Song, field, csrf.Token(r))
	if !ok {
		http.NotFound(w, r)
		return
	}

	pageData.Editing = true
	pageData.CanEdit = true
	if err := h.tmpl.ExecuteTemplate(w, "song-text-edit.html", pageData); err != nil {
		slog.Error(
			"unable to load song text editor",
			"request_id", requestlog.GetRequestID(r.Context()),
			"song_id", songID,
			"field", field,
			"error", err,
		)
		http.Error(w, "Unable to load song text editor", http.StatusInternalServerError)
	}
}

func (h *Handler) TextUpdate(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	if !authCtx.User.Permissions.EditSongs {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := r.ParseForm(); err != nil {
		var sizeErr *http.MaxBytesError
		if errors.As(err, &sizeErr) {
			http.Error(w, "Song text is too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Invalid song text", http.StatusBadRequest)
		return
	}

	songID := strings.TrimSpace(r.FormValue("song-id"))
	field := strings.ToLower(strings.TrimSpace(r.FormValue("field")))
	value := r.FormValue("value")
	if songID == "" {
		http.Error(w, "Song ID is required", http.StatusBadRequest)
		return
	}

	song, err := h.service.store.getSongBySongID(r.Context(), songID, authCtx.CurrentBand.BandID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.Error(
			"unable to load song for text update",
			"request_id", requestlog.GetRequestID(r.Context()),
			"song_id", songID,
			"error", err,
		)
		http.Error(w, "Unable to update song", http.StatusInternalServerError)
		return
	}

	pageData, ok := songTextPageData(song, field, csrf.Token(r))
	if !ok {
		http.Error(w, "Invalid song text field", http.StatusBadRequest)
		return
	}

	if err := h.service.store.updateSongTextField(
		r.Context(),
		songID,
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
		field,
		value,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.Error(
			"unable to update song text",
			"request_id", requestlog.GetRequestID(r.Context()),
			"song_id", songID,
			"field", field,
			"error", err,
		)
		http.Error(w, "Unable to update song", http.StatusInternalServerError)
		return
	}

	pageURL := "/song/" + field + "?song-id=" + url.QueryEscape(songID)
	if r.Header.Get("HX-Request") != "true" {
		http.Redirect(w, r, pageURL, http.StatusSeeOther)
		return
	}
	w.Header().Set("HX-Replace-Url", pageURL)
	pageData.Value = value
	pageData.User = authCtx.User
	pageData.CanEdit = authCtx.User.Permissions.EditSongs
	if err := h.tmpl.ExecuteTemplate(w, "lyrics.html", pageData); err != nil {
		slog.Error(
			"unable to render updated song text",
			"request_id", requestlog.GetRequestID(r.Context()),
			"song_id", songID,
			"field", field,
			"error", err,
		)
		http.Error(w, "Unable to load updated song text", http.StatusInternalServerError)
	}
}

func songTextPageData(song models.Song, field, csrfToken string) (models.SongTextPageData, bool) {
	data := models.SongTextPageData{
		CSRFToken: csrfToken,
		SongID:    song.SongID,
		SongTitle: song.Title,
		Field:     field,
	}

	switch field {
	case "lyrics":
		data.Label = "Lyrics"
		data.Value = song.Lyrics
	case "description":
		data.Label = "Description"
		data.Value = song.Description
	case "notes":
		data.Label = "Notes"
		data.Value = song.Notes
	default:
		return models.SongTextPageData{}, false
	}

	return data, true
}
