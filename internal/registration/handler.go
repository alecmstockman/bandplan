package registration

import (
	"bandplan/internal/accountverification"
	"bandplan/internal/analytics"
	"bandplan/internal/auth"
	"bandplan/internal/clients"
	"bandplan/internal/database"
	"bandplan/internal/helpers"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"bandplan/internal/tokens"
	"bytes"
	"database/sql"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/gorilla/csrf"
	"github.com/lib/pq"
)

type Handler struct {
	tmpl                *template.Template
	service             *Service
	verification        *accountverification.Service
	sessionCookieSecure bool
}

const (
	currentTermsVersion   = "2026-07-14"
	currentPrivacyVersion = "2026-07-14"
)

func NewHandler(tmpl *template.Template, service *Service, verification *accountverification.Service, sessionCookieSecure bool) *Handler {
	return &Handler{tmpl: tmpl, service: service, verification: verification, sessionCookieSecure: sessionCookieSecure}
}

func writeRegistrationError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "Unable to complete registration"

	var registrationErr *RegistrationError

	if errors.As(err, &registrationErr) {
		switch registrationErr.Kind {
		case RegistrationInvalid:
			status, message = http.StatusBadRequest, "Invalid registration request"
		case RegistrationForbidden:
			status, message = http.StatusForbidden, "Forbidden"
		case RegistrationNotFound:
			status, message = http.StatusNotFound, "Registration resource not found"
		case RegistrationConflict:
			status, message = http.StatusConflict, "Registration conflict"
		case RegistrationExpired:
			status, message = http.StatusGone, "Registration resource expired"
		case RegistrationRateLimited:
			w.Header().Set("Retry-After", "10")
			status, message = http.StatusTooManyRequests, "Too many requests. Please try again shortly."
		}
	} else if errors.Is(err, ErrRegistrationExpired) || errors.Is(err, database.ErrAccessCodeExpired) {
		status, message = http.StatusGone, "Registration resource expired"
	} else if errors.Is(err, sql.ErrNoRows) {
		status, message = http.StatusNotFound, "Registration resource not found"
	} else {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			status, message = http.StatusConflict, "Registration conflict"
		}
	}

	http.Error(w, message, status)
}

func (h *Handler) writeSignupCompletionError(w http.ResponseWriter, r *http.Request, err error) {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code == "23505" && pqErr.Constraint == "users_email_key" {
		var response bytes.Buffer
		if err := h.tmpl.ExecuteTemplate(&response, "register-email-conflict.html", nil); err != nil {
			slog.Error("unable to render signup recovery page",
				"request_id", requestlog.GetRequestID(r.Context()),
				"path", r.URL.Path,
				"error", err,
			)
			http.Error(w, "Unable to complete signup. If you already have an account, sign in at /login or reset your password at /password/reset.", http.StatusConflict)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusConflict)
		w.Write(response.Bytes())
		return
	}

	slog.Error("unable to complete signup",
		"request_id", requestlog.GetRequestID(r.Context()),
		"path", r.URL.Path,
		"error", err,
	)
	writeRegistrationError(w, err)
}

func (h *Handler) AccessCodePage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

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

	registrationToken := strings.TrimSpace(r.PostForm.Get("registration-id"))
	cookie, _ := r.Cookie("registration_token")
	canResume := r.Method == http.MethodGet && cookie != nil && tokens.ValidateTokenLength(cookie.Value)
	if canResume {
		registrationToken = cookie.Value
	}
	if r.PostForm.Get("start-over") == "true" {
		if cookie != nil && registrationToken == cookie.Value && tokens.ValidateTokenLength(registrationToken) {
			if err := h.service.store.discardRegistration(r.Context(), tokens.HashRegistrationCode(registrationToken)); err != nil {
				slog.Error("unable to discard registration", "request_id", requestlog.GetRequestID(r.Context()), "error", err)
				writeRegistrationError(w, err)
				return
			}
			h.clearRegistrationCookie(w)
		}
		http.Redirect(w, r, "/register/1", http.StatusSeeOther)
		return
	}
	accessCode := tokens.NormalizeAccessCode(r.FormValue("access-code"))

	data, err := h.service.RegistrationLoadAccessData(r.Context(), registrationToken, accessCode)
	if canResume && (errors.Is(err, sql.ErrNoRows) || errors.Is(err, ErrRegistrationExpired)) {
		h.clearRegistrationCookie(w)
		canResume = false
		err = nil
	}
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		writeRegistrationError(w, err)
		return
	}

	data.CSRFToken = csrf.Token(r)
	data.CanResume = canResume

	err = h.tmpl.ExecuteTemplate(w, "register-page1-access-code.html", data)
	if err != nil {
		slog.Error(
			"unable to load register-page1-access-code.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		return
	}
}

func (h *Handler) UserInfoPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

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

	accessCode := tokens.NormalizeAccessCode(r.FormValue("access-code"))
	skipAccessCode := r.PostForm.Get("skip-access-code") == "true"
	if skipAccessCode {
		accessCode = ""
	}
	registrationToken := strings.TrimSpace(r.FormValue("registration-id"))

	bandID := ""
	accessCodeHash := ""

	if accessCode != "" {
		accessCodeHash = tokens.HashRegistrationCode(accessCode)

		existingBandID, err := h.service.store.AccessCodesTableValidateCodeReturnBandID(r.Context(), accessCodeHash)
		if err != nil {
			slog.Error(
				"unable to validate access code",
				"request_id", requestlog.GetRequestID(r.Context()),
				"path", r.URL.Path,
				"error", err,
			)
			writeRegistrationError(w, err)
			return
		}
		bandID = existingBandID
	}

	newUser := UserRegistration{
		AccessCodeHash: accessCodeHash,
		BandID:         bandID,
	}

	if registrationToken != "" {
		valid := tokens.ValidateTokenLength(registrationToken)
		if valid != true {
			http.Error(w, "Invalid registration token", http.StatusBadRequest)
			return
		}

		registrationTokenHash := tokens.HashRegistrationCode(registrationToken)

		registeredUser, err := h.service.store.UsersRegTableGetRegistrationToken(r.Context(), registrationTokenHash)
		if err != nil {
			slog.Error("unable to load registered user",
				"request_id", requestlog.GetRequestID(r.Context()),
				"path", r.URL.Path,
				"error", err,
			)
			writeRegistrationError(w, err)
			return
		}
		newUser = registeredUser
		if r.Method == http.MethodPost && (skipAccessCode || accessCode != "") {
			if err := h.service.store.updateRegistrationBand(r.Context(), registrationTokenHash, accessCodeHash, bandID); err != nil {
				slog.Error("unable to save registration band", "request_id", requestlog.GetRequestID(r.Context()), "error", err)
				writeRegistrationError(w, err)
				return
			}
		}
	}

	newUser.RegistrationToken = registrationToken

	data := RegistrationPages{
		CSRFToken:         csrf.Token(r),
		User:              newUser,
		AccessCode:        accessCode,
		RegistrationToken: registrationToken,
	}

	err := h.tmpl.ExecuteTemplate(w, "register-page2-name.html", data)
	if err != nil {
		slog.Error(
			"unable to validate access code",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) UserInfoSubmit(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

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

	email := strings.TrimSpace(r.FormValue("email"))
	emailConfirmation := strings.TrimSpace(r.FormValue("email-confirmation"))

	if email == "" || len(email) > 254 {
		http.Error(w, "Invalid email entry", http.StatusBadRequest)
		return
	}

	if email != emailConfirmation {
		http.Error(w, "Email addresses do not match", http.StatusBadRequest)
		return
	}

	normalizedEmail := helpers.NormalizeEmail(email)
	validatedEmail := helpers.ValidateEmail(normalizedEmail)

	if !validatedEmail {
		http.Error(w, "Invalid email entry", http.StatusBadRequest)
		return
	}

	firstName := strings.TrimSpace(r.FormValue("first-name"))

	valid := helpers.ValidateNameEntryLength(firstName)
	if valid != true {
		http.Error(w, "Invalid entry for first name", http.StatusBadRequest)
		return
	}

	lastName := strings.TrimSpace(r.FormValue("last-name"))

	valid = helpers.ValidateNameEntryMaxLength(lastName)
	if valid != true {
		http.Error(w, "Invalid entry for last name", http.StatusBadRequest)
		return
	}

	displayName := strings.TrimSpace(r.FormValue("display-name"))

	valid = helpers.ValidateNameEntryMaxLength(displayName)
	if valid != true {
		http.Error(w, "Invalid entry for display name", http.StatusBadRequest)
		return
	}
	if displayName == "" {
		displayName = firstName
	}

	timezone := r.FormValue("timezone")
	accessCode := tokens.NormalizeAccessCode(r.FormValue("access-code"))
	registrationToken := strings.TrimSpace(r.FormValue("registration-id"))

	bandID := ""
	accessCodeHash := ""

	if registrationToken == "" && accessCode != "" {
		accessCodeHash = tokens.HashRegistrationCode(accessCode)

		existingBandID, err := h.service.store.AccessCodesTableValidateCodeReturnBandID(r.Context(), accessCodeHash)
		if err != nil {
			slog.Error("unable to validate band access code",
				"request_id", requestlog.GetRequestID(r.Context()),
				"path", r.URL.Path,
				"error", err,
			)
			writeRegistrationError(w, err)
			return
		}
		bandID = existingBandID
	}

	newUser := UserRegistration{
		CSRFToken:         csrf.Token(r),
		FirstName:         firstName,
		LastName:          lastName,
		DisplayName:       displayName,
		Email:             normalizedEmail,
		Timezone:          timezone,
		BandID:            bandID,
		RegistrationToken: registrationToken,
		AccessCodeHash:    accessCodeHash,
	}

	newUser, err := h.service.RegistrationSaveUserProfile(r.Context(), newUser)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" && pqErr.Constraint == "idx_user_registrations_email" {
			http.Error(w, "A signup is already in progress for this email. Continue in the original browser or try again after the draft expires (up to 10 minutes).", http.StatusConflict)
			return
		}
		slog.Error(
			"unable to create user registration profile",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		writeRegistrationError(w, err)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "registration_token",
		Value:    newUser.RegistrationToken,
		Path:     "/register",
		Expires:  newUser.ExpiresAt,
		HttpOnly: true,
		Secure:   h.sessionCookieSecure,
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, r, "/register/3", http.StatusSeeOther)
}

func (h *Handler) BandPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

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

	registrationToken := strings.TrimSpace(r.FormValue("registration-id"))
	if registrationToken == "" {
		cookie, err := r.Cookie("registration_token")
		if err == nil {
			registrationToken = cookie.Value
		}
	}
	if !tokens.ValidateTokenLength(registrationToken) {
		http.Error(w, "Invalid registration token", http.StatusBadRequest)
		return
	}

	registrationTokenHash := tokens.HashRegistrationCode(registrationToken)

	user, err := h.service.store.UsersRegTableGetRegistrationToken(r.Context(), registrationTokenHash)
	if err != nil {
		slog.Error(
			"unable to load user registration",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		writeRegistrationError(w, err)
		return
	}

	band := models.Band{
		Name: strings.TrimSpace(r.FormValue("band-name")),
	}
	if band.Name == "" && user.BandID != "" {
		band, err = database.BandsTableGetBandByBandID(r.Context(), h.service.store.db, user.BandID)
		if err != nil {
			slog.Error(
				"unable to load registration band",
				"request_id", requestlog.GetRequestID(r.Context()),
				"path", r.URL.Path,
				"error", err,
			)
			writeRegistrationError(w, err)
			return
		}
	}

	data := RegistrationPages{
		CSRFToken:         csrf.Token(r),
		User:              user,
		Band:              band,
		RegistrationToken: registrationToken,
	}

	if err := h.tmpl.ExecuteTemplate(w, "register-page3-band.html", data); err != nil {
		slog.Error(
			"unable to load register-page3-band.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) BandSubmit(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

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

	registrationToken := strings.TrimSpace(r.FormValue("registration-id"))
	bandName := strings.TrimSpace(r.FormValue("band-name"))

	data, err := h.service.RegistrationBandPageSubmit(r.Context(), registrationToken, bandName)
	if err != nil {
		slog.Error(
			"unable to validate access code",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		writeRegistrationError(w, err)
		return
	}

	data.CSRFToken = csrf.Token(r)

	err = h.tmpl.ExecuteTemplate(w, "register-page4-password.html", data)
	if err != nil {
		slog.Error(
			"unable to load register-page4-password.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) PasswordSubmit(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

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

	accepted := r.FormValue("legal-agreement") == "accepted"

	if accepted != true {
		http.Error(w, "Terms of service and Privacy Policy not accepted", http.StatusBadRequest)
		return
	}

	password := r.FormValue("password")
	passwordConfirmation := r.FormValue("password-confirmation")

	if password != passwordConfirmation {
		http.Error(w, "passwords do not match", http.StatusBadRequest)
		return
	}

	valid := auth.PasswordValidateLength(password)
	if valid != true {
		http.Error(w, "Invalid password length", http.StatusBadRequest)
		return
	}

	registrationToken := strings.TrimSpace(r.FormValue("registration-id"))
	if !tokens.ValidateTokenLength(registrationToken) {
		http.Error(w, "invalid registration token", http.StatusBadRequest)
		return
	}

	registrationTokenHash := tokens.HashRegistrationCode(registrationToken)

	valid, err := h.service.store.UserRegTableValidateRegistrationToken(r.Context(), registrationTokenHash)
	if err != nil {
		writeRegistrationError(w, err)
		return
	}
	if !valid {
		http.Error(w, "Registration not found", http.StatusNotFound)
		return
	}

	bandName := strings.TrimSpace(r.FormValue("band-name"))
	if bandName == "" {
		http.Error(w, "No band name provided", http.StatusBadRequest)
		return
	}

	if utf8.RuneCountInString(bandName) > 100 {
		http.Error(w, "Band names must be 100 characters or fewer", http.StatusBadRequest)
		return
	}

	user, err := h.service.RegistrationSavePassword(r.Context(), registrationToken, password)
	if err != nil {
		slog.Error(
			"unable to save password",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		writeRegistrationError(w, err)
		return
	}
	if r.PostForm.Has("registration-band-id") && r.PostForm.Get("registration-band-id") != user.BandID {
		http.Error(w, "Your band selection changed. Return to the band step and try again.", http.StatusConflict)
		return
	}

	fullName := user.FirstName + " " + user.LastName

	newUser := models.User{
		UserID:         uuid.NewString(),
		Name:           fullName,
		FirstName:      user.FirstName,
		LastName:       user.LastName,
		DisplayName:    user.DisplayName,
		Email:          user.Email,
		Slug:           helpers.MakeSlug(user.FirstName),
		PasswordHash:   user.PasswordHash,
		IsAdmin:        false,
		LegalAccepted:  accepted,
		TermsVersion:   currentTermsVersion,
		PrivacyVersion: currentPrivacyVersion,
		TimeZone:       user.Timezone,
	}
	var bandID string

	if user.AccessCodeHash != "" {
		validatedBandID, err := h.service.store.AccessCodesTableValidateCodeReturnBandID(r.Context(), user.AccessCodeHash)
		if err != nil {
			slog.Error(
				"unable to validate registration code",
				"request_id", requestlog.GetRequestID(r.Context()),
				"path", r.URL.Path,
				"error", err,
			)
			writeRegistrationError(w, err)
			return
		}
		bandID = validatedBandID
	}

	if bandID != "" {
		band, err := database.BandsTableGetBandByBandID(r.Context(), h.service.store.db, bandID)
		if err != nil {
			slog.Error(
				"unable to load band",
				"request_id", requestlog.GetRequestID(r.Context()),
				"path", r.URL.Path,
				"error", err,
			)
			writeRegistrationError(w, err)
			return
		}

		chatID, err := h.service.store.primaryChatID(r.Context(), bandID)
		if err != nil {
			slog.Error("unable to load primary band chat for registration",
				"request_id", requestlog.GetRequestID(r.Context()),
				"band_id", bandID,
				"error", err,
			)
			writeRegistrationError(w, err)
			return
		}

		_, err = h.service.store.RegisterNewBandUser(r.Context(), newUser, bandID, chatID, user.RegistrationTokenHash, user.AccessCodeHash)
		if err != nil {
			h.writeSignupCompletionError(w, r, err)
			return
		}

		data := models.NewUserSignupData{
			UserID:      newUser.UserID,
			FirstName:   newUser.FirstName,
			LastName:    newUser.LastName,
			DisplayName: newUser.DisplayName,
			Email:       newUser.Email,
			TimeZone:    newUser.TimeZone,
			IsAdmin:     newUser.IsAdmin,
			BandName:    band.Name,
			BandID:      band.BandID,
			CreatedAt:   time.Now(),
		}
		if err := clients.NewUserSignup(data); err != nil {
			slog.Error(
				"unable to send new user email",
				"request_id", requestlog.GetRequestID(r.Context()),
				"error", err,
			)
		}

		analytics.IdentifyUser(newUser.UserID, map[string]any{
			"email": newUser.Email,
			"name":  newUser.Name,
		})
		analytics.CaptureFor(newUser.UserID, "user_signed_up", map[string]any{
			"band_id":   band.BandID,
			"signup_as": "band_member",
			"is_admin":  newUser.IsAdmin,
		})
		analytics.Logger().InfoContext(r.Context(), "user registered", "posthogDistinctId", newUser.UserID, "signup_as", "band_member")
		analytics.CaptureFor(newUser.UserID, "band_joined", map[string]any{
			"band_id":     band.BandID,
			"join_method": "registration_access_code",
		})

		h.clearRegistrationCookie(w)

		err = h.verification.SendAccountVerificationEmail(r.Context(), newUser.UserID, newUser.Email)
		if err != nil {
			slog.Error(
				"unable to send account verification email",
				"request_id", requestlog.GetRequestID(r.Context()),
				"path", r.URL.Path,
				"error", err,
			)

			data := models.AccountVerificationPage{
				CSRFToken: csrf.Token(r),
				Email:     newUser.Email,
			}

			if err := h.renderEmailVerificationResendPage(w, data); err != nil {
				slog.Error(
					"unable to load email-verification-resend.html",
					"request_id", requestlog.GetRequestID(r.Context()),
					"error", err,
				)
				http.Error(w, "Unable to load page", http.StatusInternalServerError)
			}
			return
		}

		http.Redirect(w, r, "/register/5", http.StatusSeeOther)
		return

	} else {

		newBand := models.Band{
			BandID: uuid.NewString(),
			Name:   bandName,
			Slug:   helpers.MakeSlug(bandName),
		}

		newUser.IsAdmin = true

		err = h.service.store.RegisterInitialUserBandAndChat(r.Context(), newUser, newBand, user.RegistrationTokenHash)
		if err != nil {
			h.writeSignupCompletionError(w, r, err)
			return
		}

		data := models.NewUserSignupData{
			UserID:      newUser.UserID,
			FirstName:   newUser.FirstName,
			LastName:    newUser.LastName,
			DisplayName: newUser.DisplayName,
			Email:       newUser.Email,
			TimeZone:    newUser.TimeZone,
			IsAdmin:     newUser.IsAdmin,
			BandName:    newBand.Name,
			BandID:      newBand.BandID,
			CreatedAt:   time.Now(),
		}
		if err := clients.NewUserSignup(data); err != nil {
			slog.Error(
				"unable to send new user email",
				"request_id", requestlog.GetRequestID(r.Context()),
				"error", err,
			)
		}

		analytics.IdentifyUser(newUser.UserID, map[string]any{
			"email": newUser.Email,
			"name":  newUser.Name,
		})
		analytics.CaptureFor(newUser.UserID, "user_signed_up", map[string]any{
			"band_id":   newBand.BandID,
			"signup_as": "band_founder",
			"is_admin":  newUser.IsAdmin,
		})
		analytics.Logger().InfoContext(r.Context(), "user registered", "posthogDistinctId", newUser.UserID, "signup_as", "band_founder")
		analytics.CaptureFor(newUser.UserID, "band_created", map[string]any{
			"band_id": newBand.BandID,
			"source":  "registration",
		})

		h.clearRegistrationCookie(w)

		err = h.verification.SendAccountVerificationEmail(r.Context(), newUser.UserID, newUser.Email)
		if err != nil {
			slog.Error(
				"unable to send account verification email",
				"request_id", requestlog.GetRequestID(r.Context()),
				"path", r.URL.Path,
				"error", err,
			)

			data := models.AccountVerificationPage{
				CSRFToken: csrf.Token(r),
				Email:     newUser.Email,
			}
			if err := h.renderEmailVerificationResendPage(w, data); err != nil {
				slog.Error(
					"unable to load email-verification-resend.html",
					"request_id", requestlog.GetRequestID(r.Context()),
					"error", err,
				)
				http.Error(w, "Unable to load page", http.StatusInternalServerError)
			}
			return
		}

		http.Redirect(w, r, "/register/5", http.StatusSeeOther)
		return
	}
}

func (h *Handler) clearRegistrationCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "registration_token",
		Value:    "",
		Path:     "/register",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.sessionCookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *Handler) renderEmailVerificationResendPage(w http.ResponseWriter, data models.AccountVerificationPage) error {
	var response bytes.Buffer
	if err := h.tmpl.ExecuteTemplate(&response, "email-verification-resend.html", data); err != nil {
		return err
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, err := w.Write(response.Bytes())
	return err
}

func (h *Handler) EmailPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	err := h.tmpl.ExecuteTemplate(w, "register-page5-email.html", nil)
	if err != nil {
		slog.Error(
			"unable to load register-page5-email.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
		return
	}
	return
}

func (h *Handler) CreateAccessCode(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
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

	if !authCtx.User.Permissions.ManageMembers {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	user := authCtx.User
	band := authCtx.CurrentBand

	code, err := h.service.RegistrationCreateAccessCode(r.Context(), user, band)
	if err != nil {
		slog.Error(
			"unable to create band access code",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		writeRegistrationError(w, err)
		return
	}

	analytics.Capture(r.Context(), "band_invite_code_created", map[string]any{
		"band_id": band.BandID,
	})

	var response bytes.Buffer
	if err := h.tmpl.ExecuteTemplate(&response, "band_members_invite_actions", code); err != nil {
		slog.Error("unable to render band invitation actions",
			"request_id", requestlog.GetRequestID(r.Context()),
		)
		http.Error(w, "Unable to load access code", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(response.Bytes())
}
