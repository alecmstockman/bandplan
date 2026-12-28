package bands

import (
	"bandplan/internal/analytics"
	"bandplan/internal/auth"
	"bandplan/internal/database"
	"bandplan/internal/helpers"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"bandplan/internal/pages"
	"bandplan/internal/tokens"
	"database/sql"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/gorilla/csrf"
	"github.com/lib/pq"
)

type Handler struct {
	tmpl        *template.Template
	service     *Service
	authService *auth.Service
}

func NewHandler(tmpl *template.Template, service *Service, authService *auth.Service) *Handler {
	return &Handler{tmpl: tmpl, service: service, authService: authService}
}

func (h *Handler) BandsPage(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	bands, err := h.service.store.getBandsByUserID(r.Context(), authCtx.User.UserID)
	if err != nil {
		slog.Error(
			"unable to load user bands",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", authCtx.User.UserID,
			"error", err,
		)
		http.Error(w, "Unable to load bands", http.StatusInternalServerError)
		return
	}

	notifications, err := database.NotifTableGetNotificationsByUserID(r.Context(), h.service.store.db, authCtx.CurrentBand.BandID, authCtx.User.UserID)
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
		User:          authCtx.User,
		Band:          authCtx.CurrentBand,
		Bands:         bands,
		Notifications: notifications,
		PageHeader:    pages.HeaderData(r, "Bands"),
	}

	if err = h.tmpl.ExecuteTemplate(w, "bands.html", data); err != nil {
		slog.Error(
			"unable to render bands page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
	}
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

	bandID := strings.TrimSpace(r.URL.Query().Get("band-id"))
	if bandID == "" {
		http.Error(w, "Band is required", http.StatusBadRequest)
		return
	}

	band, err := h.service.store.getBandByBandIDAndUserID(r.Context(), bandID, authCtx.User.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error(
			"unable to load band",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", authCtx.User.UserID,
			"band_id", bandID,
			"error", err,
		)
		http.Error(w, "Unable to load band", http.StatusInternalServerError)
		return
	}

	notifications, err := database.NotifTableGetNotificationsByUserID(r.Context(), h.service.store.db, authCtx.CurrentBand.BandID, authCtx.User.UserID)
	if err != nil {
		slog.Error(
			"unable to load notifications",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		return
	}

	member, err := h.service.store.getMemberByID(r.Context(), band.BandID, authCtx.User.UserID)
	if err != nil {
		slog.Error(
			"unable to load band admin status",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", authCtx.User.UserID,
			"band_id", band.BandID,
			"error", err,
		)
		http.Error(w, "Unable to load band", http.StatusInternalServerError)
		return
	}

	data := models.BandPageData{
		CSRFToken:     csrf.Token(r),
		User:          authCtx.User,
		Band:          authCtx.CurrentBand,
		SelectedBand:  band,
		CanEdit:       member.EditBand,
		Notifications: notifications,
	}

	if err = h.tmpl.ExecuteTemplate(w, "band.html", data); err != nil {
		slog.Error(
			"unable to render band page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"band_id", bandID,
			"error", err,
		)
	}
}

func (h *Handler) Switch(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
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

	tokenHash := tokens.HashSessionToken(cookie.Value)
	updated, err := h.authService.SetCurrentBand(r.Context(), tokenHash, bandID, authCtx.User.UserID)
	if err != nil {
		slog.Error(
			"unable to switch current band",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", authCtx.User.UserID,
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

func (h *Handler) Join(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	accessCode := tokens.NormalizeAccessCode(r.FormValue("band-access-code"))
	if accessCode == "" {
		http.Error(w, "Access code is required", http.StatusBadRequest)
		return
	}
	accessCodeHash := tokens.HashRegistrationCode(accessCode)

	cookie, err := r.Cookie("session_token")
	if err != nil {
		http.Error(w, "Unable to load session", http.StatusUnauthorized)
		return
	}

	tokenHash := tokens.HashSessionToken(cookie.Value)
	_, err = h.service.store.joinWithAccessCode(
		r.Context(),
		authCtx.User.UserID,
		tokenHash,
		accessCodeHash,
	)
	if errors.Is(err, database.ErrAccessCodeExpired) {
		http.Error(w, "This invite code is invalid or has already been used. Ask your band admin for a new code.", http.StatusGone)
		return
	}
	if errors.Is(err, errBandAlreadyJoined) {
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

	analytics.Capture(r.Context(), "band_joined", map[string]any{
		"join_method": "access_code",
	})

	http.Redirect(w, r, "/chats", http.StatusSeeOther)
}

func (h *Handler) CreatePage(w http.ResponseWriter, r *http.Request) {

	_, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	data := models.LoginPageData{CSRFToken: csrf.Token(r)}
	if err := h.tmpl.ExecuteTemplate(w, "band-create.html", data); err != nil {
		slog.Error(
			"unable to render create band page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
	}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	bandName := strings.TrimSpace(r.FormValue("band-name"))
	if bandName == "" {
		http.Error(w, "Band name is required", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(bandName) > 100 {
		http.Error(w, "Band names must be 100 characters or fewer", http.StatusBadRequest)
		return
	}

	band := models.Band{
		BandID: uuid.NewString(),
		Name:   bandName,
		Slug:   helpers.MakeSlug(bandName),
	}
	if err := h.service.store.createForExistingUser(r.Context(), band, authCtx.User.UserID); err != nil {
		slog.Error(
			"unable to create band",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", authCtx.User.UserID,
			"error", err,
		)
		http.Error(w, "Unable to create band", http.StatusInternalServerError)
		return
	}

	analytics.Capture(r.Context(), "band_created", map[string]any{
		"band_id": band.BandID,
		"source":  "existing_user",
	})

	cookie, err := r.Cookie("session_token")
	if err != nil {
		http.Error(w, "Unable to load session", http.StatusUnauthorized)
		return
	}
	tokenHash := tokens.HashSessionToken(cookie.Value)
	updated, err := h.authService.SetCurrentBand(r.Context(), tokenHash, band.BandID, authCtx.User.UserID)
	if err != nil || !updated {
		slog.Error(
			"unable to select newly created band",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", authCtx.User.UserID,
			"band_id", band.BandID,
			"error", err,
		)
		http.Error(w, "Band created, but could not be selected", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) Edit(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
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

	band, err := h.service.store.getBandByBandIDAndUserID(r.Context(), bandID, authCtx.User.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error(
			"unable to load band edit page", "request_id",
			requestlog.GetRequestID(r.Context()),
			"band_id", bandID,
			"error", err,
		)
		http.Error(w, "Unable to load band", http.StatusInternalServerError)
		return
	}

	member, err := h.service.store.getMemberByID(r.Context(), band.BandID, authCtx.User.UserID)
	if err != nil {
		http.Error(w, "Unable to verify band access", http.StatusInternalServerError)
		return
	}
	if !member.EditBand {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	notifications, err := database.NotifTableGetNotificationsByUserID(r.Context(), h.service.store.db, authCtx.CurrentBand.BandID, authCtx.User.UserID)
	if err != nil {
		http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		return
	}

	data := models.BandPageData{
		CSRFToken:     csrf.Token(r),
		User:          authCtx.User,
		Band:          authCtx.CurrentBand,
		SelectedBand:  band,
		CanEdit:       true,
		Notifications: notifications,
	}
	if err := h.tmpl.ExecuteTemplate(w, "band-edit.html", data); err != nil {
		slog.Error(
			"unable to render band edit page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"band_id", bandID, "error",
			err,
		)
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
	}
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	if err := r.ParseForm(); err != nil {
		var sizeErr *http.MaxBytesError
		if errors.As(err, &sizeErr) {
			http.Error(w, "Request too large", http.StatusRequestEntityTooLarge)
		} else {
			http.Error(w, "Invalid form", http.StatusBadRequest)
		}
		return
	}

	bandID := strings.TrimSpace(r.FormValue("band-id"))
	if bandID == "" {
		http.Error(w, "Band is required", http.StatusBadRequest)
		return
	}

	band, err := h.service.store.getBandByBandIDAndUserID(r.Context(), bandID, authCtx.User.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load band", http.StatusInternalServerError)
		return
	}

	member, err := h.service.store.getMemberByID(r.Context(), band.BandID, authCtx.User.UserID)
	if err != nil {
		http.Error(w, "Unable to verify band access", http.StatusInternalServerError)
		return
	}
	if !member.EditBand {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	name := strings.TrimSpace(r.FormValue("band-name"))
	if !helpers.ValidateNameEntryLength(name) {
		http.Error(w, "Invalid band name", http.StatusBadRequest)
		return
	}

	email := helpers.NormalizeEmail(r.FormValue("email"))
	if email != "" && !helpers.ValidateEmail(email) {
		http.Error(w, "Invalid email entry", http.StatusBadRequest)
		return
	}

	timezone := strings.TrimSpace(r.FormValue("timezone"))
	if _, err := time.LoadLocation(timezone); err != nil {
		http.Error(w, "Invalid timezone", http.StatusBadRequest)
		return
	}

	city := strings.TrimSpace(r.FormValue("city"))
	state := strings.TrimSpace(r.FormValue("state"))
	country := strings.TrimSpace(r.FormValue("country"))
	if !helpers.ValidateNameEntryMaxLength(city) || !helpers.ValidateNameEntryMaxLength(state) || !helpers.ValidateNameEntryMaxLength(country) {
		http.Error(w, "Invalid location", http.StatusBadRequest)
		return
	}

	band.Name = name
	band.EmailAddress = email
	band.Timezone = timezone
	band.City = city
	band.State = state
	band.Country = country

	emailChanged, err := h.service.store.updateProfile(r.Context(), band, authCtx.User.UserID)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			http.Error(w, "Email address is already in use", http.StatusConflict)
			return
		}
		slog.Error(
			"unable to update band profile", "request_id",
			requestlog.GetRequestID(r.Context()),
			"band_id", band.BandID,
			"error", err,
		)
		http.Error(w, "Unable to update band", http.StatusInternalServerError)
		return
	}

	bandURL := "/band?band-id=" + url.QueryEscape(band.BandID)
	if !emailChanged || band.EmailAddress == "" {
		http.Redirect(w, r, bandURL, http.StatusSeeOther)
		return
	}

	destination := "/band/email-verification-sent?band-id=" + url.QueryEscape(band.BandID)
	if err := h.service.sendEmailVerification(r.Context(), band); err != nil {
		slog.Error(
			"unable to send band email verification", "request_id",
			requestlog.GetRequestID(r.Context()),
			"band_id", band.BandID,
			"error", err,
		)
		destination += "&delivery=failed"
	}
	http.Redirect(w, r, destination, http.StatusSeeOther)
}

func (h *Handler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	err = r.ParseForm()
	if err != nil {
		slog.Error(
			"Error parsing from while removing band mameber",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to parse from", http.StatusBadRequest)
		return
	}

	if !authCtx.User.Permissions.ManageMembers {
		http.Error(w, "User does not have permission to remove members", http.StatusForbidden)
		return
	}

	memberID := r.FormValue("member-id")

	member, err := h.service.store.getMemberByID(r.Context(), authCtx.CurrentBand.BandID, memberID)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load band member", http.StatusInternalServerError)
		return
	}
	if member.IsAdmin && !authCtx.User.IsAdmin {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	err = h.service.store.removeMemberByID(r.Context(), memberID, authCtx.CurrentBand.BandID)
	if err != nil {
		slog.Error(
			"unable to load remove band member",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to remove band member", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/members", http.StatusSeeOther)

}

func (h *Handler) AddBandPage(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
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

	data := models.CreateNewBandData{
		CSRFToken:     csrf.Token(r),
		User:          user,
		Band:          band,
		Notifications: notifications,
	}
	if err := h.tmpl.ExecuteTemplate(w, "band-add.html", data); err != nil {
		slog.Error(
			"unable to render add band page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err)
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
	}

}
