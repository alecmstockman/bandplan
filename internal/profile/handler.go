package profile

import (
	"bandplan/internal/accountverification"
	"bandplan/internal/auth"
	"bandplan/internal/clients"
	"bandplan/internal/database"
	"bandplan/internal/helpers"
	"bandplan/internal/images"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/csrf"
	"github.com/lib/pq"
)

type Handler struct {
	tmpl         *template.Template
	store        *Store
	verification *accountverification.Service
	images       *images.Service
}

func NewHandler(
	tmpl *template.Template,
	store *Store,
	imageService *images.Service,
	verification *accountverification.Service,
) *Handler {
	return &Handler{tmpl: tmpl, store: store, images: imageService, verification: verification}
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
	returnTo := r.URL.Query().Get("return")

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

	data := models.MenuPageData{
		CSRFToken:     csrf.Token(r),
		BackURL:       returnTo,
		User:          user,
		Band:          band,
		Notifications: notifications,
	}

	err = h.tmpl.ExecuteTemplate(w, "profile.html", data)
	if err != nil {
		slog.Error(
			"unable to loading profile.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		return
	}
}

func (h *Handler) Edit(w http.ResponseWriter, r *http.Request) {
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

	data := models.MenuPageData{
		CSRFToken:     csrf.Token(r),
		User:          user,
		Band:          band,
		Notifications: notifications,
	}

	err = h.tmpl.ExecuteTemplate(w, "profile-edit.html", data)
	if err != nil {
		slog.Error("unable to render profile-edit.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", user.UserID,
			"error", err,
		)
	}
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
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

	firstName := strings.TrimSpace(r.FormValue("first-name"))
	if !helpers.ValidateNameEntryLength(firstName) {
		http.Error(w, "Invalid entry for first name", http.StatusBadRequest)
		return
	}

	lastName := strings.TrimSpace(r.FormValue("last-name"))
	if !helpers.ValidateNameEntryMaxLength(lastName) {
		http.Error(w, "Invalid entry for last name", http.StatusBadRequest)
		return
	}

	displayName := strings.TrimSpace(r.FormValue("display-name"))
	if !helpers.ValidateNameEntryLength(displayName) {
		http.Error(w, "Invalid entry for display name", http.StatusBadRequest)
		return
	}

	email := helpers.NormalizeEmail(r.FormValue("email"))
	if !helpers.ValidateEmail(email) {
		http.Error(w, "Invalid email entry", http.StatusBadRequest)
		return
	}

	timeZone := strings.TrimSpace(r.FormValue("timezone"))
	if _, err := time.LoadLocation(timeZone); err != nil {
		http.Error(w, "Invalid timezone", http.StatusBadRequest)
		return
	}

	user := authCtx.User
	user.Name = strings.TrimSpace(firstName + " " + lastName)
	user.FirstName = firstName
	user.LastName = lastName
	user.DisplayName = displayName
	user.Email = email
	user.TimeZone = timeZone

	emailChanged, err := h.store.updateProfile(r.Context(), user)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			http.Error(w, "Email address is already in use", http.StatusConflict)
			return
		}

		slog.Error(
			"unable to update profile",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", user.UserID,
			"error", err,
		)
		http.Error(w, "Unable to update profile", http.StatusInternalServerError)
		return
	}

	if !emailChanged {
		http.Redirect(w, r, "/profile", http.StatusSeeOther)
		return
	}

	destination := "/profile/email-verification-sent"
	if err := h.verification.SendAccountVerificationEmail(r.Context(), user.UserID, user.Email); err != nil {
		slog.Error(
			"unable to send updated email verification",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", user.UserID,
			"error", err,
		)
		destination += "?delivery=failed"
	}

	http.Redirect(w, r, destination, http.StatusSeeOther)
}

func (h *Handler) VerificationEmailSent(w http.ResponseWriter, r *http.Request) {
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

	w.Header().Set("Cache-Control", "no-store")
	data := models.ProfileVerificationPage{
		CSRFToken: csrf.Token(r),
		Email:     authCtx.User.Email,
		Sent:      r.URL.Query().Get("delivery") != "failed",
	}

	if err := h.tmpl.ExecuteTemplate(w, "profile-email-verification.html", data); err != nil {
		slog.Error(
			"unable to load profile email verification page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
	}
}

func (h *Handler) AddPicture(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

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

	oldImageID := user.ProfileImageID

	r.Body = http.MaxBytesReader(w, r.Body, 12<<20)

	err = r.ParseMultipartForm(10 << 20)
	if err != nil {
		var sizeErr *http.MaxBytesError
		if errors.As(err, &sizeErr) {
			http.Error(w, "Upload too large", http.StatusRequestEntityTooLarge)
			return
		}

		http.Error(w, "Invalid multipart form", http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()

	file, _, err := r.FormFile("profile-image")
	if err != nil {
		slog.Warn("unable to read profile picture upload",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", user.UserID,
			"error", err,
		)
		return
	}
	defer file.Close()

	imageID := uuid.New().String()

	browserPath, err := h.images.SaveProfileImageVersions(r.Context(), file, imageID, user.Slug)
	if err != nil {
		slog.Error(
			"unable to save profile images",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", user.UserID,
			"image_id", imageID,
			"path", r.URL.Path,
			"error", err,
		)
		images.WriteUploadError(w, err)
		return
	}

	err = h.store.updateProfileImage(r.Context(), user.UserID, imageID, browserPath)
	if err != nil {
		slog.Error("unable to update profile image",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", user.UserID,
			"image_id", imageID,
			"error", err,
		)
		http.Error(w, "Cound not save image path to db", http.StatusInternalServerError)
		return
	}

	err = h.images.DeleteProfileImageVersions(r.Context(), oldImageID, user.Slug)
	if err != nil {
		slog.Warn("unable to delete previous profile image",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", user.UserID,
			"image_id", oldImageID,
			"error", err,
		)
	}

	slog.Info("updated profile image",
		"request_id", requestlog.GetRequestID(r.Context()),
		"user_id", user.UserID,
		"image_id", imageID,
	)
	http.Redirect(w, r, "/profile", http.StatusSeeOther)
}

func (h *Handler) MemberPage(w http.ResponseWriter, r *http.Request) {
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

	selectedUserID := r.URL.Query().Get("user-id")

	selectedUser, err := h.store.getUserByID(r.Context(), selectedUserID)
	if err != nil {
		slog.Error(
			"unable to load user",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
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

	data := models.UserPageData{
		CSRFToken:     csrf.Token(r),
		User:          user,
		Band:          band,
		Notifications: notifications,
		Member:        selectedUser,
		BackURL:       "/members",
	}

	err = h.tmpl.ExecuteTemplate(w, "user-profile.html", data)
	if err != nil {
		slog.Error(
			"unable to loading profile.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		return
	}
}

func (h *Handler) Feedback(w http.ResponseWriter, r *http.Request) {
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

	feedback := strings.TrimSpace(r.FormValue("feedback"))
	if feedback == "" {
		http.Error(w, "Feedback is required", http.StatusBadRequest)
		return
	}
	if len([]rune(feedback)) > 4000 {
		http.Error(w, "Feedback is too long", http.StatusBadRequest)
		return
	}

	if err := clients.SendFeedbackEmail(authCtx.User, authCtx.CurrentBand.BandID, feedback); err != nil {
		slog.Error(
			"unable to send user feedback",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", authCtx.User.UserID,
			"band_id", authCtx.CurrentBand.BandID,
			"error", err,
		)
		http.Error(w, "Unable to send feedback", http.StatusInternalServerError)
		return
	}

	if strings.Contains(r.Header.Get("Accept"), "application/json") {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Redirect(w, r, "/settings?toast=feedback-sent", http.StatusSeeOther)
}
