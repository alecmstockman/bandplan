package handlers

import (
	"bandplan/internal/pages"
	"bandplan/src/database"
	"bandplan/src/helpers"
	requestlog "bandplan/src/logging"
	"bandplan/src/models"
	"bandplan/src/services"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gorilla/csrf"
)

func (h Handler) HandlerBandsPage(w http.ResponseWriter, r *http.Request) {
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

	bands, err := database.BandsTableGetBandsByUserID(auth.User.UserID)
	if err != nil {
		slog.Error(
			"unable to load user bands",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", auth.User.UserID,
			"error", err,
		)
		http.Error(w, "Unable to load bands", http.StatusInternalServerError)
		return
	}

	notifications, err := database.NotifTableGetNotificationsByUserID(r.Context(), auth.User.UserID, auth.CurrentBand.BandID)
	if err != nil {
		slog.Error(
			"unable to load notifications",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		return
	}

	data := models.BandsPageData{
		CSRFToken:     csrf.Token(r),
		User:          auth.User,
		Band:          auth.CurrentBand,
		Bands:         bands,
		Notifications: notifications,
		PageHeader:    pages.HeaderData(r, "Bands"),
	}

	if err = h.Tmpl.ExecuteTemplate(w, "bands.html", data); err != nil {
		slog.Error(
			"unable to render bands page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
	}
}

func (h Handler) HandlerBandPage(w http.ResponseWriter, r *http.Request) {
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

	bandID := strings.TrimSpace(r.URL.Query().Get("band-id"))
	if bandID == "" {
		http.Error(w, "Band is required", http.StatusBadRequest)
		return
	}

	band, err := database.BandsTableGetBandByBandIDAndUserID(bandID, auth.User.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error(
			"unable to load band",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", auth.User.UserID,
			"band_id", bandID,
			"error", err,
		)
		http.Error(w, "Unable to load band", http.StatusInternalServerError)
		return
	}

	notifications, err := database.NotifTableGetNotificationsByUserID(r.Context(), auth.User.UserID, auth.CurrentBand.BandID)
	if err != nil {
		slog.Error(
			"unable to load notifications",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		return
	}

	member, err := database.BandMembersTableGetMemberByID(auth.User.UserID, band.BandID)
	if err != nil {
		slog.Error(
			"unable to load band admin status",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", auth.User.UserID,
			"band_id", band.BandID,
			"error", err,
		)
		http.Error(w, "Unable to load band", http.StatusInternalServerError)
		return
	}

	data := models.BandPageData{
		CSRFToken:     csrf.Token(r),
		User:          auth.User,
		Band:          auth.CurrentBand,
		SelectedBand:  band,
		CanEdit:       member.EditBand,
		Notifications: notifications,
	}

	if err = h.Tmpl.ExecuteTemplate(w, "band.html", data); err != nil {
		slog.Error(
			"unable to render band page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"band_id", bandID,
			"error", err,
		)
	}
}

func (h Handler) HandlerBandSwitch(w http.ResponseWriter, r *http.Request) {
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

	bandID := strings.TrimSpace(r.FormValue("band-id"))
	if bandID == "" {
		http.Error(w, "Band is required", http.StatusBadRequest)
		return
	}

	cookie, err := r.Cookie("session_token")
	if err != nil {
		http.Error(w, "Unable to load session", http.StatusUnauthorized)
		return
	}

	tokenHash := helpers.HashSessionToken(cookie.Value)
	updated, err := database.SessionsTableSetCurrentBand(tokenHash, auth.User.UserID, bandID)
	if err != nil {
		slog.Error(
			"unable to switch current band",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", auth.User.UserID,
			"band_id", bandID,
			"error", err,
		)
		http.Error(w, "Unable to switch band", http.StatusInternalServerError)
		return
	}
	if !updated {
		http.NotFound(w, r)
		return
	}

	redirectURL := "/bands"
	if r.FormValue("return-to") == "home" {
		redirectURL = "/"
	}
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

func (h Handler) HandlerSettingsPage(w http.ResponseWriter, r *http.Request) {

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

	data := models.SettingsPageData{
		CSRFToken:   csrf.Token(r),
		User:        auth.User,
		CurrentBand: auth.CurrentBand,
	}

	err = h.Tmpl.ExecuteTemplate(w, "settings.html", data)
	if err != nil {
		slog.Error(
			"unable to load settings",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to load settings", http.StatusInternalServerError)
	}
}

func (h Handler) renderPasswordSettingsPage(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	message string,
) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)

	data := models.PasswordSettingsPageData{
		CSRFToken: csrf.Token(r),
		Error:     message,
	}

	if err := h.Tmpl.ExecuteTemplate(w, "password-settings.html", data); err != nil {
		slog.Error(
			"unable to load password settings",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
	}
}

func (h Handler) HandlerPasswordSettingsPage(w http.ResponseWriter, r *http.Request) {
	if _, err := HelperGetAuthContext(r); err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	h.renderPasswordSettingsPage(w, r, http.StatusOK, "")
}

func (h Handler) HandlerPasswordSettingsUpdate(w http.ResponseWriter, r *http.Request) {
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
		h.renderPasswordSettingsPage(
			w,
			r,
			http.StatusBadRequest,
			"Passwords do not match.",
		)
		return
	}

	if err := h.Services.PasswordUpdate(r.Context(), auth.User.UserID, password); err != nil {
		if errors.Is(err, services.ErrInvalidPassword) {
			h.renderPasswordSettingsPage(
				w,
				r,
				http.StatusBadRequest,
				"Password must be between 8 and 255 characters.",
			)
			return
		}

		slog.Error(
			"unable to update password",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", auth.User.UserID,
			"error", err,
		)
		http.Error(w, "Unable to update password", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/settings?toast=password-updated", http.StatusSeeOther)
}

func (h Handler) HandlerAdmin(w http.ResponseWriter, r *http.Request) {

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

	if user.IsAdmin == false {
		slog.Warn("admin page access denied",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", user.UserID,
			"band_id", band.BandID,
		)
		http.Error(w, "Unable to get admin page", http.StatusForbidden)
		return
	}

	bandMembers, err := database.BandMembersGetMembersByBandID(band.BandID)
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

	data := models.AdminPageData{
		User:          user,
		Band:          band,
		Users:         manageableMembers,
		Notifications: notifications,
		PageHeader:    pages.HeaderData(r, "Admin"),
	}

	err = h.Tmpl.ExecuteTemplate(w, "admin.html", data)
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

func (h Handler) HandlerBandJoin(w http.ResponseWriter, r *http.Request) {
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

	accessCode := helpers.NormalizeAccessCode(r.FormValue("band-access-code"))
	if accessCode == "" {
		http.Error(w, "Access code is required", http.StatusBadRequest)
		return
	}
	accessCodeHash := helpers.HashRegistrationCode(accessCode)

	cookie, err := r.Cookie("session_token")
	if err != nil {
		http.Error(w, "Unable to load session", http.StatusUnauthorized)
		return
	}

	tokenHash := helpers.HashSessionToken(cookie.Value)
	_, err = database.BandMembersJoinWithAccessCode(
		r.Context(),
		auth.User.UserID,
		tokenHash,
		accessCodeHash,
	)
	if errors.Is(err, database.ErrAccessCodeExpired) {
		http.Error(w, "This invite code is invalid or has already been used. Ask your band admin for a new code.", http.StatusGone)
		return
	}
	if errors.Is(err, database.ErrBandAlreadyJoined) {
		http.Error(w, "You are already a member of this band", http.StatusConflict)
		return
	}
	if err != nil {
		slog.Error(
			"unable to add user to band",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to add user to band", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/chats", http.StatusSeeOther)
}

func (h Handler) HandlerUserPermisions(w http.ResponseWriter, r *http.Request) {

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

	memberID := r.URL.Query().Get("user-id")

	member, err := database.BandMembersTableGetMemberByID(memberID, band.BandID)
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

	err = h.Tmpl.ExecuteTemplate(w, "user-permissions.html", data)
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

func (h Handler) HandlerUserPermisionsUpdate(w http.ResponseWriter, r *http.Request) {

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

	err = database.BandMembersTableUpdatePermissions(member, user.UserID)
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
