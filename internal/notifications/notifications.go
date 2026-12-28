package notifications

import (
	"bandplan/internal/auth"
	"bandplan/internal/database"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/gorilla/csrf"
)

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
	user := authCtx.User
	band := authCtx.CurrentBand

	backURL := strings.TrimSpace(r.URL.Query().Get("back"))
	if backURL == "" || !strings.HasPrefix(backURL, "/") || strings.HasPrefix(backURL, "//") {
		backURL = "/"
	}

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

	subscriptions, err := h.service.store.listPushSubscriptions(r.Context(), user.UserID)
	if err != nil {
		slog.Error(
			"unable to load subscriptions on notification page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
	}

	data := struct {
		models.MenuPageData
		VAPIDPublicKey string
		Subscriptions  []models.PushSubscription
	}{
		MenuPageData: models.MenuPageData{
			CSRFToken:     csrf.Token(r),
			BackURL:       backURL,
			User:          user,
			Band:          band,
			Notifications: notifications,
		},
		VAPIDPublicKey: os.Getenv("VAPID_PUBLIC_KEY"),
		Subscriptions:  subscriptions,
	}

	h.render(w, r, "notifications.html", data, "Unable to load notifications")
}

func (h *Handler) Open(w http.ResponseWriter, r *http.Request) {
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

	notificationID := strings.TrimSpace(r.URL.Query().Get("notification-id"))
	if notificationID == "" {
		http.Error(w, "Notification ID is required", http.StatusBadRequest)
		return
	}

	destination, err := h.service.Open(r.Context(), band.BandID, user.UserID, notificationID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			slog.Error(
				"notification not found",
				"request_id", requestlog.GetRequestID(r.Context()),
				"path", r.URL.Path,
				"error", err,
			)
			http.NotFound(w, r)
			return
		}
		slog.Error(
			"unable to open notification",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"notification_id", notificationID,
			"error", err,
		)
		http.Error(w, "Unable to open notification", http.StatusInternalServerError)
		return
	}

	if returnTo := r.URL.Query().Get("return"); returnTo != "" && destination != "/notifications" {
		destinationURL, err := url.Parse(destination)
		if err == nil {
			query := destinationURL.Query()
			query.Set("return", internalBackURL(returnTo, "/notifications"))
			destinationURL.RawQuery = query.Encode()
			destination = destinationURL.String()
		}
	}

	http.Redirect(w, r, destination, http.StatusSeeOther)
}

func (h *Handler) MarkAllRead(w http.ResponseWriter, r *http.Request) {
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

	err = h.service.store.markAllAsRead(r.Context(), band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to mark notifications as read",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to mark notifications as read", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/notifications", http.StatusSeeOther)
}
