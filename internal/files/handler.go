package files

import (
	"bandplan/internal/analytics"
	"bandplan/internal/auth"
	"bandplan/internal/database"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"database/sql"
	"errors"
	"html/template"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/google/uuid"
	"github.com/gorilla/csrf"
)

type Handler struct {
	tmpl    *template.Template
	service *Service
}

func NewHandler(tmpl *template.Template, service *Service) *Handler {
	return &Handler{tmpl: tmpl, service: service}
}

func (h *Handler) Page(w http.ResponseWriter, r *http.Request) {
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

	fileType := strings.TrimSpace(r.URL.Query().Get("type"))
	label := BandFileLabel(fileType)
	if label == "" {
		http.NotFound(w, r)
		return
	}
	file, err := h.service.store.BandFilesTableGetFile(r.Context(), authCtx.CurrentBand.BandID, fileType)
	if errors.Is(err, sql.ErrNoRows) {
		http.Redirect(w, r, "/files", http.StatusSeeOther)
		return
	}
	if err != nil {
		slog.Error(
			"unable to load band file",
			"error", err,
		)
		http.Error(w, "Unable to load file", http.StatusInternalServerError)
		return
	}

	data := BandFilePageData{
		MenuPageData: models.MenuPageData{
			User: authCtx.User, Band: authCtx.CurrentBand, CSRFToken: csrf.Token(r), BackURL: "/files",
		},
		File: file, Label: label,
	}

	if err := h.tmpl.ExecuteTemplate(w, "band-file.html", data); err != nil {
		slog.Error(
			"unable to render band file",
			"error", err,
		)
		http.Error(w, "Unable to load file", http.StatusInternalServerError)
	}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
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

	user := authCtx.User
	band := authCtx.CurrentBand

	notifications, err := database.NotifTableGetNotificationsByUserID(r.Context(), h.service.store.db, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load notifications",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		return
	}

	files, err := h.service.store.BandFilesTableGetFiles(r.Context(), band.BandID)
	if err != nil {
		slog.Error(
			"unable to load band files",
			"error", err,
		)
		http.Error(w, "Unable to load files", http.StatusInternalServerError)
		return
	}
	slots := BandFileSlots()
	for i := range slots {
		for _, file := range files {
			if slots[i].FileType == file.FileType {
				slots[i].FileURL = file.FileURL
			}
		}
	}
	data := FilesPageData{
		MenuPageData: models.MenuPageData{
			User: user, Band: band, Notifications: notifications,
			CSRFToken: csrf.Token(r), CurrentPage: "files",
		},
		Files: slots,
	}
	if err := h.tmpl.ExecuteTemplate(w, "files.html", data); err != nil {
		slog.Error(
			"unable to render files page",
			"error", err,
		)
		http.Error(w, "Unable to load files", http.StatusInternalServerError)
	}
}

func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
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
	if !authCtx.User.Permissions.EditBand {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 22<<20)
	if err := r.ParseMultipartForm(20 << 20); err != nil {
		if r.MultipartForm != nil {
			defer r.MultipartForm.RemoveAll()
		}
		var sizeErr *http.MaxBytesError
		if errors.As(err, &sizeErr) {
			http.Error(w, "Upload too large (maximum 20 MB)", http.StatusRequestEntityTooLarge)
		} else {
			http.Error(w, "Invalid multipart form", http.StatusBadRequest)
		}
		return
	}
	defer r.MultipartForm.RemoveAll()

	fileType := strings.TrimSpace(r.FormValue("file-type"))
	if BandFileLabel(fileType) == "" {
		http.Error(w, "Invalid file type", http.StatusBadRequest)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Unable to read file upload", http.StatusBadRequest)
		return
	}
	defer file.Close()
	if header.Size > 20<<20 {
		http.Error(w, "Upload too large (maximum 20 MB)", http.StatusRequestEntityTooLarge)
		return
	}

	var prefix [512]byte
	n, err := file.Read(prefix[:])
	if err != nil && !errors.Is(err, io.EOF) {
		http.Error(w, "Unable to read file", http.StatusBadRequest)
		return
	}
	contentType := http.DetectContentType(prefix[:n])
	switch contentType {
	case "application/pdf", "image/png", "image/jpeg":
	default:
		http.Error(w, "Choose a PDF, PNG, or JPG/JPEG file", http.StatusBadRequest)
		return
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		http.Error(w, "Unable to read file", http.StatusBadRequest)
		return
	}

	fileID := uuid.NewString()
	fileURL, err := h.service.UploadBandFile(r.Context(), file, fileID, authCtx.CurrentBand.Slug, fileType, contentType)
	if err != nil {
		slog.Error(
			"unable to upload band file",
			"error", err,
		)
		http.Error(w, "Unable to save file", http.StatusInternalServerError)
		return
	}
	oldURL, err := h.service.store.BandFilesTableSaveFile(r.Context(), BandFile{
		FileID: fileID, BandID: authCtx.CurrentBand.BandID, FileType: fileType, FileURL: fileURL,
	})
	if err != nil {
		slog.Error(
			"unable to save band file",
			"error", err,
		)
		if cleanupErr := h.service.DeleteBandFile(r.Context(), fileURL); cleanupErr != nil {
			slog.Error(
				"unable to clean up failed band file upload",
				"error", cleanupErr,
			)
		}
		http.Error(w, "Unable to save file", http.StatusInternalServerError)
		return
	}
	analytics.Capture(r.Context(), "band_file_uploaded", map[string]any{
		"band_id":      authCtx.CurrentBand.BandID,
		"file_id":      fileID,
		"file_type":    fileType,
		"content_type": contentType,
		"size_bytes":   header.Size,
		"replaced":     oldURL != "",
	})
	if oldURL != "" && oldURL != fileURL {
		if err := h.service.DeleteBandFile(r.Context(), oldURL); err != nil {
			slog.Error(
				"unable to delete replaced band file",
				"error", err,
			)
		}
	}
	http.Redirect(w, r, "/files/view?type="+url.QueryEscape(fileType), http.StatusSeeOther)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}
	if !authCtx.User.Permissions.EditBand {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	fileType := strings.TrimSpace(r.FormValue("file-type"))
	if BandFileLabel(fileType) == "" {
		http.Error(w, "Invalid file type", http.StatusBadRequest)
		return
	}
	fileURL, err := h.service.store.BandFilesTableDeleteFile(r.Context(), authCtx.CurrentBand.BandID, fileType)
	if errors.Is(err, sql.ErrNoRows) {
		http.Redirect(w, r, "/files", http.StatusSeeOther)
		return
	}
	if err != nil {
		slog.Error(
			"unable to delete band file",
			"error", err,
		)
		http.Error(w, "Unable to delete file", http.StatusInternalServerError)
		return
	}
	if err := h.service.DeleteBandFile(r.Context(), fileURL); err != nil {
		slog.Error(
			"unable to delete band file from R2",
			"error", err,
		)
	}
	http.Redirect(w, r, "/files", http.StatusSeeOther)
}
