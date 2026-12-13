package notificationsettings

import (
	"bandplan/internal/auth"
	"bandplan/src/database"
	requestlog "bandplan/src/logging"
	"bandplan/src/models"
	"html/template"
	"log/slog"
	"net/http"

	"github.com/gorilla/csrf"
)

type Handler struct {
	tmpl *template.Template
}

func NewHandler(tmpl *template.Template) *Handler {
	return &Handler{tmpl: tmpl}
}

func (h *Handler) Page(w http.ResponseWriter, r *http.Request) {
	auth, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	prefs, err := database.UserNotificationsGetPreferences(r.Context(), auth.User.UserID)
	if err != nil {
		slog.Error("unable to load notification preferences", "user_id", auth.User.UserID, "error", err)
		http.Error(w, "Unable to load notification settings", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	data := models.SettingsPageData{
		CSRFToken:               csrf.Token(r),
		NotificationPreferences: prefs,
		User:                    auth.User,
		CurrentBand:             auth.CurrentBand,
	}

	if err := h.tmpl.ExecuteTemplate(w, "notification-settings.html", data); err != nil {
		slog.Error(
			"unable to load notification settings",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to load notification settings", http.StatusInternalServerError)
	}
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	auth, err := auth.FromContext(r.Context())
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid notification settings", http.StatusBadRequest)
		return
	}
	channel := r.PostForm.Get("channel")
	if channel != "app" && channel != "push" && channel != "email" {
		http.Error(w, "Invalid notification channel", http.StatusBadRequest)
		return
	}
	value := r.PostForm.Get("enabled")
	if value != "true" && value != "false" {
		http.Error(w, "Invalid notification setting", http.StatusBadRequest)
		return
	}
	if err := database.UserNotificationsSetEnabled(r.Context(), auth.User.UserID, channel, value == "true"); err != nil {
		slog.Error(
			"unable to save notification preference",
			"user_id", auth.User.UserID,
			"channel", channel,
			"error", err,
		)
		http.Error(w, "Unable to save notification settings", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
