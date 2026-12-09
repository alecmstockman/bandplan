package handlers

import (
	"bandplan/src/database"
	"bandplan/src/helpers"
	requestlog "bandplan/src/logging"
	"bandplan/src/models"
	"database/sql"
	"errors"
	"log"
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

func (h Handler) HandlerBandCreatePage(w http.ResponseWriter, r *http.Request) {
	if _, err := HelperGetAuthContext(r); err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	data := models.LoginPageData{CSRFToken: csrf.Token(r)}
	if err := h.Tmpl.ExecuteTemplate(w, "band-create.html", data); err != nil {
		slog.Error(
			"unable to render create band page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerBandCreate(w http.ResponseWriter, r *http.Request) {
	auth, err := HelperGetAuthContext(r)
	if err != nil {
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
	if err := database.BandsTableCreateForExistingUser(r.Context(), band, auth.User.UserID); err != nil {
		slog.Error(
			"unable to create band",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", auth.User.UserID,
			"error", err,
		)
		http.Error(w, "Unable to create band", http.StatusInternalServerError)
		return
	}

	cookie, err := r.Cookie("session_token")
	if err != nil {
		http.Error(w, "Unable to load session", http.StatusUnauthorized)
		return
	}
	tokenHash := helpers.HashSessionToken(cookie.Value)
	updated, err := database.SessionsTableSetCurrentBand(tokenHash, auth.User.UserID, band.BandID)
	if err != nil || !updated {
		slog.Error(
			"unable to select newly created band",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", auth.User.UserID,
			"band_id", band.BandID,
			"error", err,
		)
		http.Error(w, "Band created, but could not be selected", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h Handler) HandlerBandEditPage(w http.ResponseWriter, r *http.Request) {
	auth, err := HelperGetAuthContext(r)
	if err != nil {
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
		slog.Error("unable to load band edit page", "request_id", requestlog.GetRequestID(r.Context()), "band_id", bandID, "error", err)
		http.Error(w, "Unable to load band", http.StatusInternalServerError)
		return
	}

	member, err := database.BandMembersTableGetMemberByID(auth.User.UserID, band.BandID)
	if err != nil {
		http.Error(w, "Unable to verify band access", http.StatusInternalServerError)
		return
	}
	if !member.EditBand {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	notifications, err := database.NotifTableGetNotificationsByUserID(r.Context(), auth.User.UserID, auth.CurrentBand.BandID)
	if err != nil {
		http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		return
	}

	data := models.BandPageData{
		CSRFToken:     csrf.Token(r),
		User:          auth.User,
		Band:          auth.CurrentBand,
		SelectedBand:  band,
		CanEdit:       true,
		Notifications: notifications,
	}
	if err := h.Tmpl.ExecuteTemplate(w, "band-edit.html", data); err != nil {
		slog.Error("unable to render band edit page", "request_id", requestlog.GetRequestID(r.Context()), "band_id", bandID, "error", err)
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerBandUpdate(w http.ResponseWriter, r *http.Request) {
	auth, err := HelperGetAuthContext(r)
	if err != nil {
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

	band, err := database.BandsTableGetBandByBandIDAndUserID(bandID, auth.User.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load band", http.StatusInternalServerError)
		return
	}

	member, err := database.BandMembersTableGetMemberByID(auth.User.UserID, band.BandID)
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

	emailChanged, err := database.BandsTableUpdateProfile(r.Context(), band, auth.User.UserID)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			http.Error(w, "Email address is already in use", http.StatusConflict)
			return
		}
		slog.Error("unable to update band profile", "request_id", requestlog.GetRequestID(r.Context()), "band_id", band.BandID, "error", err)
		http.Error(w, "Unable to update band", http.StatusInternalServerError)
		return
	}

	bandURL := "/band?band-id=" + url.QueryEscape(band.BandID)
	if !emailChanged || band.EmailAddress == "" {
		http.Redirect(w, r, bandURL, http.StatusSeeOther)
		return
	}

	destination := "/band/email-verification-sent?band-id=" + url.QueryEscape(band.BandID)
	if err := h.Services.BandSendEmailVerification(r.Context(), band); err != nil {
		slog.Error("unable to send band email verification", "request_id", requestlog.GetRequestID(r.Context()), "band_id", band.BandID, "error", err)
		destination += "&delivery=failed"
	}
	http.Redirect(w, r, destination, http.StatusSeeOther)
}

func (h Handler) HandlerBandEmailVerificationSent(w http.ResponseWriter, r *http.Request) {
	auth, err := HelperGetAuthContext(r)
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	bandID := strings.TrimSpace(r.URL.Query().Get("band-id"))
	band, err := database.BandsTableGetBandByBandIDAndUserID(bandID, auth.User.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load band", http.StatusInternalServerError)
		return
	}
	member, err := database.BandMembersTableGetMemberByID(auth.User.UserID, band.BandID)
	if err != nil {
		http.Error(w, "Unable to verify band access", http.StatusInternalServerError)
		return
	}
	if !member.EditBand {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	data := models.BandVerificationPage{
		CSRFToken: csrf.Token(r),
		BandID:    band.BandID,
		BandName:  band.Name,
		Email:     band.EmailAddress,
		Sent:      r.URL.Query().Get("delivery") != "failed",
	}
	if err := h.Tmpl.ExecuteTemplate(w, "band-email-verification-sent.html", data); err != nil {
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerBandEmailVerificationResend(w http.ResponseWriter, r *http.Request) {
	auth, err := HelperGetAuthContext(r)
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}
	bandID := strings.TrimSpace(r.FormValue("band-id"))
	band, err := database.BandsTableGetBandByBandIDAndUserID(bandID, auth.User.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load band", http.StatusInternalServerError)
		return
	}
	member, err := database.BandMembersTableGetMemberByID(auth.User.UserID, band.BandID)
	if err != nil {
		http.Error(w, "Unable to verify band access", http.StatusInternalServerError)
		return
	}
	if !member.EditBand {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	if err := h.Services.BandResendEmailVerification(r.Context(), band); err != nil {
		slog.Error("unable to resend band email verification", "request_id", requestlog.GetRequestID(r.Context()), "band_id", band.BandID, "error", err)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("* If the band email is unverified, a verification email will be sent *"))
}

func (h Handler) HandlerBandEmailVerificationPage(w http.ResponseWriter, r *http.Request) {
	data := models.BandVerificationPage{
		CSRFToken: csrf.Token(r),
		Token:     r.URL.Query().Get("token"),
	}
	if err := h.Tmpl.ExecuteTemplate(w, "band-email-verification.html", data); err != nil {
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerBandEmailVerification(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	token := strings.TrimSpace(r.PostFormValue("token"))
	if !helpers.ValidateTokenLength(token) {
		http.Error(w, "Invalid verification request", http.StatusBadRequest)
		return
	}

	bandID, err := database.BandEmailVerificationTableValidateCode(r.Context(), helpers.HashRegistrationCode(token))
	if err != nil {
		slog.Error("unable to validate band email verification token", "request_id", requestlog.GetRequestID(r.Context()), "error", err)
		http.Error(w, "Unable to verify band email", http.StatusBadRequest)
		return
	}

	if err := h.Tmpl.ExecuteTemplate(w, "band-email-verified.html", models.BandVerificationPage{BandID: bandID}); err != nil {
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerBandImageAdd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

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

	r.Body = http.MaxBytesReader(w, r.Body, 12<<20)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		var sizeErr *http.MaxBytesError
		if errors.As(err, &sizeErr) {
			http.Error(w, "Upload too large", http.StatusRequestEntityTooLarge)
			return
		}

		http.Error(w, "Invalid multipart form", http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()

	bandID := strings.TrimSpace(r.FormValue("band-id"))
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
			"unable to load band for profile image upload",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", auth.User.UserID,
			"band_id", bandID,
			"error", err,
		)
		http.Error(w, "Unable to load band", http.StatusInternalServerError)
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
		http.Error(w, "Unable to verify band access", http.StatusInternalServerError)
		return
	}
	if !member.EditBand {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	file, _, err := r.FormFile("band-image")
	if errors.Is(err, http.ErrMissingFile) {
		http.Error(w, "Band image is required", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, "Unable to read band image", http.StatusBadRequest)
		return
	}
	defer file.Close()

	imageID := uuid.NewString()
	browserPath, err := h.Services.ServiceSaveBandImageVersions(r.Context(), file, imageID, band.Slug)
	if err != nil {
		slog.Error(
			"unable to save band profile images",
			"request_id", requestlog.GetRequestID(r.Context()),
			"band_id", band.BandID,
			"error", err,
		)
		writeImageUploadError(w, err)
		return
	}

	if err := database.BandsTableUpdateProfileImage(band.BandID, imageID, browserPath); err != nil {
		slog.Error(
			"unable to update band profile image",
			"request_id", requestlog.GetRequestID(r.Context()),
			"band_id", band.BandID,
			"error", err,
		)
		http.Error(w, "Unable to update band image", http.StatusInternalServerError)
		return
	}

	if band.ProfileImageID != "" {
		if err := h.Services.ServiceDeleteBandImageVersions(r.Context(), band.ProfileImageID, band.Slug); err != nil {
			slog.Warn(
				"unable to delete old band profile images",
				"request_id", requestlog.GetRequestID(r.Context()),
				"band_id", band.BandID,
				"image_id", band.ProfileImageID,
				"error", err,
			)
		}
	}

	http.Redirect(w, r, "/band?band-id="+url.QueryEscape(band.BandID), http.StatusSeeOther)
}

func (h Handler) HandlerBandTempArt(w http.ResponseWriter, r *http.Request) {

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

	if !auth.User.Permissions.EditBand {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	band := auth.CurrentBand

	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)

	err = r.ParseMultipartForm(10 << 20)
	if err != nil {
		log.Println("   Error parsing from while creating a new setlist: ", err)
		http.Error(w, "Unable to parse from", http.StatusBadRequest)
		return
	}

	imageID := ""
	previewURL := ""

	file, _, err := r.FormFile("artwork-path")
	if err != nil {
		if err != http.ErrMissingFile {
			log.Println("   Unable to read artwork file:", err)
			http.Error(w, "Unable to read artwork", http.StatusBadRequest)
			return
		}

		log.Println("   No setlist artwork uploaded")
	} else {
		defer file.Close()

		imageID = uuid.New().String()

		previewURL, err = h.Services.ServiceSaveTempImage(r.Context(), file, imageID, band.Slug, "setlist")
		if err != nil {
			slog.Error(
				"unable to save temp image",
				"request_id", requestlog.GetRequestID(r.Context()),
				"path", r.URL.Path,
				"error", err,
			)
			writeImageUploadError(w, err)
			return
		}
	}

	data := models.ArtworkPreviewData{
		ArtworkID:  imageID,
		PreviewURL: previewURL,
	}

	err = h.Tmpl.ExecuteTemplate(w, "setlist_artwork_preview", data)
	if err != nil {
		http.Error(w, "Unable to render preview", http.StatusInternalServerError)
		return
	}

}

func (h Handler) HandlerBandTempArtDelete(w http.ResponseWriter, r *http.Request) {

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
	if !auth.User.Permissions.EditBand {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

}

func (h Handler) HandlerBandRemoveMember(w http.ResponseWriter, r *http.Request) {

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

	user := auth.User
	band := auth.CurrentBand

	if !user.Permissions.ManageMembers {
		http.Error(w, "User does not have permission to remove members", http.StatusForbidden)
		return
	}

	memberID := r.FormValue("member-id")

	member, err := database.BandMembersTableGetMemberByID(memberID, band.BandID)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load band member", http.StatusInternalServerError)
		return
	}
	if member.IsAdmin && !user.IsAdmin {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	err = database.BandMembersTableRemoveMemberByID(r.Context(), memberID, band.BandID)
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

func (h Handler) HandlerBandAddPage(w http.ResponseWriter, r *http.Request) {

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

	data := models.CreateNewBandData{
		CSRFToken:     csrf.Token(r),
		User:          user,
		Band:          band,
		Notifications: notifications,
	}
	if err := h.Tmpl.ExecuteTemplate(w, "band-add.html", data); err != nil {
		slog.Error(
			"unable to render add band page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err)
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
	}

}

func (h Handler) HandlerBandAddCreate(w http.ResponseWriter, r *http.Request) {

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
	if err := database.BandsTableCreateForExistingUser(r.Context(), band, auth.User.UserID); err != nil {
		slog.Error(
			"unable to create band",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", auth.User.UserID,
			"error", err,
		)
		http.Error(w, "Unable to create band", http.StatusInternalServerError)
		return
	}

	cookie, err := r.Cookie("session_token")
	if err != nil {
		http.Error(w, "Unable to load session", http.StatusUnauthorized)
		return
	}
	tokenHash := helpers.HashSessionToken(cookie.Value)
	updated, err := database.SessionsTableSetCurrentBand(tokenHash, auth.User.UserID, band.BandID)
	if err != nil || !updated {
		slog.Error(
			"unable to select newly created band",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", auth.User.UserID,
			"band_id", band.BandID,
			"error", err,
		)
		http.Error(w, "Band created, but could not be selected", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)

}
