package settings

import (
	"bandplan/internal/auth"
	requestlog "bandplan/internal/logging"
	"bandplan/src/models"
	"bandplan/src/services"
	"context"
	"errors"
	"html/template"
	"log/slog"
	"net/http"

	"github.com/gorilla/csrf"
)

type Handler struct {
	tmpl           *template.Template
	updatePassword func(ctx context.Context, userID, password string) error
}

func NewHandler(tmpl *template.Template, updatePassword func(ctx context.Context, userID, password string) error) *Handler {
	return &Handler{tmpl: tmpl, updatePassword: updatePassword}
}

func (h *Handler) Page(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	data := models.SettingsPageData{
		CSRFToken:   csrf.Token(r),
		User:        authCtx.User,
		CurrentBand: authCtx.CurrentBand,
	}

	if err := h.tmpl.ExecuteTemplate(w, "settings.html", data); err != nil {
		slog.Error(
			"unable to load settings",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to load settings", http.StatusInternalServerError)
	}
}

func (h *Handler) PasswordPage(w http.ResponseWriter, r *http.Request) {
	if _, err := auth.FromContext(r.Context()); err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	h.renderPasswordPage(w, r, http.StatusOK, "")
}

func (h *Handler) PasswordUpdate(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
	if err := r.ParseForm(); err != nil {
		var sizeErr *http.MaxBytesError
		if errors.As(err, &sizeErr) {
			http.Error(w, "Request too large", http.StatusRequestEntityTooLarge)
		} else {
			http.Error(w, "Invalid form", http.StatusBadRequest)
		}
		return
	}

	password := r.FormValue("password")
	confirmation := r.FormValue("password-confirmation")

	if password != confirmation {
		h.renderPasswordPage(w, r, http.StatusBadRequest, "Passwords do not match.")
		return
	}

	if err := h.updatePassword(r.Context(), authCtx.User.UserID, password); err != nil {
		if errors.Is(err, services.ErrInvalidPassword) {
			h.renderPasswordPage(w, r, http.StatusBadRequest, "Password must be between 8 and 255 characters.")
			return
		}

		slog.Error(
			"unable to update password",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", authCtx.User.UserID,
			"error", err,
		)
		http.Error(w, "Unable to update password", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/settings?toast=password-updated", http.StatusSeeOther)
}

func (h *Handler) renderPasswordPage(w http.ResponseWriter, r *http.Request, status int, message string) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)

	data := models.PasswordSettingsPageData{
		CSRFToken: csrf.Token(r),
		Error:     message,
	}

	if err := h.tmpl.ExecuteTemplate(w, "password-settings.html", data); err != nil {
		slog.Error(
			"unable to load password settings",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
	}
}
