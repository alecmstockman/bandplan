package handlers

import (
	"bandplan/src/database"
	requestlog "bandplan/src/logging"
	"bandplan/src/models"
	"log/slog"
	"net/http"

	"github.com/gorilla/csrf"
)

func (h Handler) HandlerPromotion(w http.ResponseWriter, r *http.Request) {

	auth, err := HelperGetAuthContext(r)
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	user := auth.User
	band := auth.CurrentBand

	notifications, err := database.NotifTableGetNotificationsByUserID(r.Context(), user.UserID, band.BandID)
	if err != nil {
		slog.Error(
			"unable to load notifications",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		return
	}

	data := models.MenuPageData{
		User:          user,
		Band:          band,
		Notifications: notifications,
	}

	err = h.Tmpl.ExecuteTemplate(w, "promotion.html", data)
}

func (h Handler) HandlerFiles(w http.ResponseWriter, r *http.Request) {

	auth, err := HelperGetAuthContext(r)
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	user := auth.User
	band := auth.CurrentBand

	notifications, err := database.NotifTableGetNotificationsByUserID(r.Context(), user.UserID, band.BandID)
	if err != nil {
		slog.Error(
			"unable to load notifications",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		return
	}

	files, err := database.BandFilesTableGetFiles(r.Context(), band.BandID)
	if err != nil {
		slog.Error("unable to load band files", "error", err)
		http.Error(w, "Unable to load files", http.StatusInternalServerError)
		return
	}
	slots := models.BandFileSlots()
	for i := range slots {
		for _, file := range files {
			if slots[i].FileType == file.FileType {
				slots[i].FileURL = file.FileURL
			}
		}
	}
	data := models.FilesPageData{
		MenuPageData: models.MenuPageData{
			User: user, Band: band, Notifications: notifications,
			CSRFToken: csrf.Token(r), CurrentPage: "files",
		},
		Files: slots,
	}
	if err := h.Tmpl.ExecuteTemplate(w, "files.html", data); err != nil {
		slog.Error("unable to render files page", "error", err)
		http.Error(w, "Unable to load files", http.StatusInternalServerError)
	}
}
