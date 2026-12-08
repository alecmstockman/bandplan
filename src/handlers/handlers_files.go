package handlers

import (
	"bandplan/src/database"
	"bandplan/src/models"
	"database/sql"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/google/uuid"
	"github.com/gorilla/csrf"
)

func (h Handler) HandlerBandFilePage(w http.ResponseWriter, r *http.Request) {
	auth, err := HelperGetAuthContext(r)
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}
	fileType := strings.TrimSpace(r.URL.Query().Get("type"))
	label := models.BandFileLabel(fileType)
	if label == "" {
		http.NotFound(w, r)
		return
	}
	file, err := database.BandFilesTableGetFile(r.Context(), auth.CurrentBand.BandID, fileType)
	if errors.Is(err, sql.ErrNoRows) {
		http.Redirect(w, r, "/files", http.StatusSeeOther)
		return
	}
	if err != nil {
		slog.Error("unable to load band file", "error", err)
		http.Error(w, "Unable to load file", http.StatusInternalServerError)
		return
	}
	data := models.BandFilePageData{
		MenuPageData: models.MenuPageData{
			User: auth.User, Band: auth.CurrentBand, CSRFToken: csrf.Token(r), BackURL: "/files",
		},
		File: file, Label: label,
	}
	if err := h.Tmpl.ExecuteTemplate(w, "band-file.html", data); err != nil {
		slog.Error("unable to render band file", "error", err)
		http.Error(w, "Unable to load file", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerBandFileUpload(w http.ResponseWriter, r *http.Request) {
	auth, err := HelperGetAuthContext(r)
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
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
	if models.BandFileLabel(fileType) == "" {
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
	// Only serve supported documents and images, regardless of the supplied MIME type.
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
	fileURL, err := h.Services.ServicesUploadBandFile(r.Context(), file, fileID, auth.CurrentBand.Slug, fileType, contentType)
	if err != nil {
		slog.Error("unable to upload band file", "error", err)
		http.Error(w, "Unable to save file", http.StatusInternalServerError)
		return
	}
	oldURL, err := database.BandFilesTableSaveFile(r.Context(), models.BandFile{
		FileID: fileID, BandID: auth.CurrentBand.BandID, FileType: fileType, FileURL: fileURL,
	})
	if err != nil {
		slog.Error("unable to save band file", "error", err)
		if cleanupErr := h.Services.ServicesDeleteBandFile(r.Context(), fileURL); cleanupErr != nil {
			slog.Error("unable to clean up failed band file upload", "error", cleanupErr)
		}
		http.Error(w, "Unable to save file", http.StatusInternalServerError)
		return
	}
	if oldURL != "" && oldURL != fileURL {
		if err := h.Services.ServicesDeleteBandFile(r.Context(), oldURL); err != nil {
			slog.Error("unable to delete replaced band file", "error", err)
		}
	}
	http.Redirect(w, r, "/files/view?type="+url.QueryEscape(fileType), http.StatusSeeOther)
}

func (h Handler) HandlerBandFileDelete(w http.ResponseWriter, r *http.Request) {
	auth, err := HelperGetAuthContext(r)
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}
	fileType := strings.TrimSpace(r.FormValue("file-type"))
	if models.BandFileLabel(fileType) == "" {
		http.Error(w, "Invalid file type", http.StatusBadRequest)
		return
	}
	fileURL, err := database.BandFilesTableDeleteFile(r.Context(), auth.CurrentBand.BandID, fileType)
	if errors.Is(err, sql.ErrNoRows) {
		http.Redirect(w, r, "/files", http.StatusSeeOther)
		return
	}
	if err != nil {
		slog.Error("unable to delete band file", "error", err)
		http.Error(w, "Unable to delete file", http.StatusInternalServerError)
		return
	}
	if err := h.Services.ServicesDeleteBandFile(r.Context(), fileURL); err != nil {
		slog.Error("unable to delete band file from R2", "error", err)
	}
	http.Redirect(w, r, "/files", http.StatusSeeOther)
}
