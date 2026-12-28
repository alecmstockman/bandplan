package admin

import (
	"bandplan/internal/auth"
	"bandplan/internal/database"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"bandplan/internal/pages"
	"database/sql"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gorilla/csrf"
)

type Handler struct {
	tmpl  *template.Template
	store *Store
}

func NewHandler(tmpl *template.Template, store *Store) *Handler {
	return &Handler{tmpl: tmpl, store: store}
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

	user := authCtx.User
	band := authCtx.CurrentBand

	if user.IsAdmin == false {
		slog.Warn("admin page access denied",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", user.UserID,
			"band_id", band.BandID,
		)
		http.Error(w, "Unable to get admin page", http.StatusForbidden)
		return
	}

	bandMembers, err := database.BandMembersGetMembersByBandID(r.Context(), h.store.db, band.BandID)
	if err != nil {
		slog.Error(
			"Unable to get band members from database",
			"request_id", requestlog.GetRequestID(r.Context()),
			"band_id", band.BandID,
			"user_id", user.UserID,
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	manageableMembers := make([]models.User, 0, len(bandMembers))
	for _, member := range bandMembers {
		if member.UserID != user.UserID {
			manageableMembers = append(manageableMembers, member)
		}
	}

	notifications, err := database.NotifTableGetNotificationsByUserID(r.Context(), h.store.db, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load notifications",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		return
	}

	data := models.AdminPageData{
		User:          user,
		Band:          band,
		Users:         manageableMembers,
		Notifications: notifications,
		PageHeader:    pages.HeaderData(r, "Admin"),
	}

	err = h.tmpl.ExecuteTemplate(w, "admin.html", data)
	if err != nil {
		slog.Error(
			"err getting admin page.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		return
	}
	return
}

func (h *Handler) UserPermissionsPage(w http.ResponseWriter, r *http.Request) {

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

	memberID := r.URL.Query().Get("user-id")

	member, err := database.BandMembersTableGetMemberByID(r.Context(), h.store.db, band.BandID, memberID)
	if err != nil {
		slog.Error(
			"Unable to load band member",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
	}

	if user.IsAdmin == false {
		slog.Warn("user permissions page access denied",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", user.UserID,
			"band_id", band.BandID,
			"member_id", memberID,
		)
		http.Error(w, "Unable to get admin page", http.StatusForbidden)
		return
	}

	data := models.UserPermissionsPageData{
		CSRFToken: csrf.Token(r),
		User:      user,
		Band:      band,
		Member:    member,
	}

	err = h.tmpl.ExecuteTemplate(w, "user-permissions.html", data)
	if err != nil {
		slog.Error(
			"err getting user-permissions.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"member_id", memberID,
			"band_id", band.BandID,
			"path", r.URL.Path,
			"error", err,
		)
		return
	}
	return
}

func (h *Handler) UserPermissionsUpdate(w http.ResponseWriter, r *http.Request) {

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

	if user.IsAdmin == false {
		slog.Warn("user permissions update denied",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", user.UserID,
			"band_id", band.BandID,
		)
		http.Error(w, "Unable to update user permissions", http.StatusForbidden)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	memberID := strings.TrimSpace(r.FormValue("member-id"))
	if memberID == "" {
		http.Error(w, "Member is required", http.StatusBadRequest)
		return
	}

	member := models.UserPermissions{
		UserID:         memberID,
		BandID:         band.BandID,
		IsAdmin:        r.FormValue("is-admin") == "on",
		EditBand:       r.FormValue("edit-band") == "on",
		ManageMembers:  r.FormValue("manage-members") == "on",
		CreateSongs:    r.FormValue("create-songs") == "on",
		EditSongs:      r.FormValue("edit-songs") == "on",
		DeleteSongs:    r.FormValue("delete-songs") == "on",
		CreateSetlists: r.FormValue("create-setlists") == "on",
		EditSetlists:   r.FormValue("edit-setlists") == "on",
		DeleteSetlists: r.FormValue("delete-setlists") == "on",
		CreateEvents:   r.FormValue("create-events") == "on",
		EditEvents:     r.FormValue("edit-events") == "on",
		DeleteEvents:   r.FormValue("delete-events") == "on",
		CreateTodos:    r.FormValue("create-todos") == "on",
		EditTodos:      r.FormValue("edit-todos") == "on",
		DeleteTodos:    r.FormValue("delete-todos") == "on",
	}

	err = h.store.updatePermissions(r.Context(), member, user.UserID)
	if err != nil {
		slog.Error(
			"unable to update user permissions",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"member_id", memberID,
			"band_id", band.BandID,
			"error", err,
		)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Band member not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Unable to update user permissions", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}
