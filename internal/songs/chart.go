package songs

import (
	"bandplan/internal/auth"
	"bandplan/internal/helpers"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/pages"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/google/uuid"
	"github.com/gorilla/csrf"
)

func (h *Handler) ChartPage(w http.ResponseWriter, r *http.Request) {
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

	songID := strings.TrimSpace(r.URL.Query().Get("song-id"))
	if songID == "" {
		http.Error(w, "Song ID is required", http.StatusBadRequest)
		return
	}

	data, err := h.service.SongData(r.Context(), authCtx.User, authCtx.CurrentBand, songID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.Error(
			"unable to load song chart",
			"request_id", requestlog.GetRequestID(r.Context()),
			"song_id", songID,
			"error", err,
		)
		http.Error(w, "Unable to load song chart", http.StatusInternalServerError)
		return
	}

	songURL := "/song?song-id=" + url.QueryEscape(songID)
	if data.Song.ChartLink == "" {
		http.Redirect(w, r, songURL, http.StatusSeeOther)
		return
	}

	data.CSRFToken = csrf.Token(r)
	data.BackURL = songURL

	if err := h.tmpl.ExecuteTemplate(w, "song-chart.html", data); err != nil {
		slog.Error(
			"unable to render song chart",
			"request_id", requestlog.GetRequestID(r.Context()),
			"song_id", songID,
			"error", err,
		)
		http.Error(w, "Unable to load song chart", http.StatusInternalServerError)
	}
}

func (h *Handler) ChartUpload(w http.ResponseWriter, r *http.Request) {

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	if !authCtx.User.Permissions.EditSongs {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	band := authCtx.CurrentBand

	r.Body = http.MaxBytesReader(w, r.Body, 22<<20)
	if err = r.ParseMultipartForm(20 << 20); err != nil {
		var sizeErr *http.MaxBytesError
		if errors.As(err, &sizeErr) {
			http.Error(w, "Upload too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Invalid multipart form", http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()

	songID := strings.TrimSpace(r.FormValue("song-id"))
	if songID == "" {
		http.Error(w, "Song ID is required", http.StatusBadRequest)
		return
	}

	song, err := h.service.store.getSongBySongID(r.Context(), songID, band.BandID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Song not found", http.StatusNotFound)
			return
		}
		slog.Error(
			"unable to get song",
			"request_id", requestlog.GetRequestID(r.Context()),
			"song_id", songID,
			"error", err,
		)
		http.Error(w, "Unable to load song", http.StatusInternalServerError)
		return
	}
	if song.TitleSlug == "" {
		song.TitleSlug = helpers.MakeSlug(song.Title)
	}
	oldChartLink := song.ChartLink

	chartFile, fileHeader, err := r.FormFile("chart")
	if err != nil {
		http.Error(w, "Unable to read chart upload", http.StatusBadRequest)
		return
	}
	defer chartFile.Close()
	if fileHeader.Size > 20<<20 {
		http.Error(w, "Upload too large", http.StatusRequestEntityTooLarge)
		return
	}

	chartID := uuid.New().String()

	chartPath, err := h.files.SongChartUpload(
		r.Context(),
		chartFile,
		chartID,
		band.Slug,
		song.TitleSlug,
		fileHeader.Header.Get("Content-Type"),
	)
	if err != nil {
		slog.Error(
			"unable to upload song chart to R2",
			"request_id", requestlog.GetRequestID(r.Context()),
			"image_id", chartID,
			"error", err,
		)
		http.Error(w, "Unable to save chart", http.StatusInternalServerError)
		return
	}

	song.ChartLink = chartPath

	err = h.service.store.updateSong(r.Context(), song, band.BandID)
	if err != nil {
		slog.Error(
			"unable to update song with chart link",
			"request_id", requestlog.GetRequestID(r.Context()),
			"image_id", chartID,
			"error", err,
		)
		http.Error(w, "Unable to save chart", http.StatusInternalServerError)
		return
	}
	if oldChartLink != "" && oldChartLink != chartPath {
		if err := h.files.SongChartDelete(r.Context(), oldChartLink); err != nil {
			slog.Error(
				"unable to delete replaced song chart",
				"request_id", requestlog.GetRequestID(r.Context()),
				"song_id", songID,
				"error", err,
			)
		}
	}

	redirectURL := pages.InternalBackURL(
		r.FormValue("return"),
		"/song?song-id="+url.QueryEscape(songID),
	)
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

func (h *Handler) ChartDelete(w http.ResponseWriter, r *http.Request) {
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

	if !authCtx.User.Permissions.DeleteSongs {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	songID := strings.TrimSpace(r.FormValue("song-id"))
	if songID == "" {
		http.Error(w, "Song ID is required", http.StatusBadRequest)
		return
	}

	song, err := h.service.store.getSongBySongID(r.Context(), songID, authCtx.CurrentBand.BandID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Song not found", http.StatusNotFound)
			return
		}
		slog.Error(
			"unable to get song for chart deletion",
			"request_id", requestlog.GetRequestID(r.Context()),
			"song_id", songID,
			"error", err,
		)
		http.Error(w, "Unable to load song", http.StatusInternalServerError)
		return
	}

	chartLink := song.ChartLink
	if chartLink == "" {
		http.Redirect(w, r, "/song?song-id="+url.QueryEscape(songID), http.StatusSeeOther)
		return
	}

	song.ChartLink = ""
	if err := h.service.store.updateSong(r.Context(), song, authCtx.CurrentBand.BandID); err != nil {
		slog.Error(
			"unable to clear song chart link",
			"request_id", requestlog.GetRequestID(r.Context()),
			"song_id", songID,
			"error", err,
		)
		http.Error(w, "Unable to delete chart", http.StatusInternalServerError)
		return
	}

	if err := h.files.SongChartDelete(r.Context(), chartLink); err != nil {
		slog.Error(
			"unable to delete song chart from R2",
			"request_id", requestlog.GetRequestID(r.Context()),
			"song_id", songID,
			"error", err,
		)
	}

	http.Redirect(w, r, "/song?song-id="+url.QueryEscape(songID), http.StatusSeeOther)
}
