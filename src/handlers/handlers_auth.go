package handlers

import (
	"bandplan/src/clients"
	"bandplan/src/database"
	"bandplan/src/helpers"
	requestlog "bandplan/src/logging"
	"bandplan/src/models"
	"bandplan/src/services"
	"bytes"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/gorilla/csrf"
	"github.com/lib/pq"
)

const (
	currentTermsVersion   = "2026-07-14"
	currentPrivacyVersion = "2026-07-14"
)

func writeRegistrationError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "Unable to complete registration"

	var registrationErr *services.RegistrationError

	if errors.As(err, &registrationErr) {
		switch registrationErr.Kind {
		case services.RegistrationInvalid:
			status, message = http.StatusBadRequest, "Invalid registration request"
		case services.RegistrationForbidden:
			status, message = http.StatusForbidden, "Forbidden"
		case services.RegistrationNotFound:
			status, message = http.StatusNotFound, "Registration resource not found"
		case services.RegistrationConflict:
			status, message = http.StatusConflict, "Registration conflict"
		case services.RegistrationExpired:
			status, message = http.StatusGone, "Registration resource expired"
		case services.RegistrationRateLimited:
			w.Header().Set("Retry-After", "10")
			status, message = http.StatusTooManyRequests, "Too many requests. Please try again shortly."
		}
	} else if errors.Is(err, database.ErrRegistrationExpired) || errors.Is(err, database.ErrAccessCodeExpired) {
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

func (h Handler) HandlerRegisterAccessCodePage(w http.ResponseWriter, r *http.Request) {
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
	accessCode := helpers.NormalizeAccessCode(r.FormValue("access-code"))

	data, err := h.Services.RegistrationLoadAccessData(r.Context(), registrationToken, accessCode)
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

	err = h.Tmpl.ExecuteTemplate(w, "register-page1-access-code.html", data)
	if err != nil {
		slog.Error(
			"unable to load register-page1-access-code.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		return
	}
}

func (h Handler) HandlerRegisterUserInfoPage(w http.ResponseWriter, r *http.Request) {
	slog.Debug("HandlerRegisterUserInfoPage", "request_id", requestlog.GetRequestID(r.Context()), "path", r.URL.Path)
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

	accessCode := helpers.NormalizeAccessCode(r.FormValue("access-code"))
	if r.FormValue("skip-access-code") == "true" {
		accessCode = ""
	}
	registrationToken := strings.TrimSpace(r.FormValue("registration-id"))

	bandID := ""
	accessCodeHash := ""

	if accessCode != "" {
		accessCodeHash = helpers.HashRegistrationCode(accessCode)

		existingBandID, err := database.AccessCodesTableValidateCodeReturnBandID(r.Context(), accessCodeHash)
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

	newUser := models.UserRegistration{
		AccessCodeHash: accessCodeHash,
		BandID:         bandID,
	}

	if registrationToken != "" {
		valid := helpers.ValidateTokenLength(registrationToken)
		if valid != true {
			http.Error(w, "Invalid registration token", http.StatusBadRequest)
			return
		}

		registrationTokenHash := helpers.HashRegistrationCode(registrationToken)

		registeredUser, err := database.UsersRegTableGetRegistrationToken(registrationTokenHash)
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
	}

	newUser.RegistrationToken = registrationToken

	data := models.RegistrationPages{
		CSRFToken:         csrf.Token(r),
		User:              newUser,
		AccessCode:        accessCode,
		RegistrationToken: registrationToken,
	}

	err := h.Tmpl.ExecuteTemplate(w, "register-page2-name.html", data)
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

func (h Handler) HandlerRegisterUserInfoSubmit(w http.ResponseWriter, r *http.Request) {
	slog.Debug("HandlerRegisterUserInfoSubmit", "request_id", requestlog.GetRequestID(r.Context()), "path", r.URL.Path)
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
	accessCode := helpers.NormalizeAccessCode(r.FormValue("access-code"))
	registrationToken := strings.TrimSpace(r.FormValue("registration-id"))

	bandID := ""
	accessCodeHash := ""

	if accessCode != "" {
		accessCodeHash = helpers.HashRegistrationCode(accessCode)

		existingBandID, err := database.AccessCodesTableValidateCodeReturnBandID(r.Context(), accessCodeHash)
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

	newUser := models.UserRegistration{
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

	newUser, err := h.Services.RegistrationSaveUserProfile(newUser)
	if err != nil {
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
		Secure:   h.SessionCookieSecure,
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, r, "/register/3", http.StatusSeeOther)
}

func (h Handler) HandlerRegisterBandPage(w http.ResponseWriter, r *http.Request) {
	slog.Debug("HandlerRegisterBandPage", "request_id", requestlog.GetRequestID(r.Context()), "path", r.URL.Path)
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
	if !helpers.ValidateTokenLength(registrationToken) {
		http.Error(w, "Invalid registration token", http.StatusBadRequest)
		return
	}

	registrationTokenHash := helpers.HashRegistrationCode(registrationToken)

	user, err := database.UsersRegTableGetRegistrationToken(registrationTokenHash)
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
		band, err = database.BandsTableGetBandByBandID(user.BandID)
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

	data := models.RegistrationPages{
		CSRFToken:         csrf.Token(r),
		User:              user,
		Band:              band,
		RegistrationToken: registrationToken,
	}

	if err := h.Tmpl.ExecuteTemplate(w, "register-page3-band.html", data); err != nil {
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

func (h Handler) HandlerRegisterBandPageSubmit(w http.ResponseWriter, r *http.Request) {
	slog.Debug("HandlerRegisterBandPageSubmit", "request_id", requestlog.GetRequestID(r.Context()), "path", r.URL.Path)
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

	data, err := h.Services.RegistrationBandPageSubmit(r.Context(), registrationToken, bandName)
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

	err = h.Tmpl.ExecuteTemplate(w, "register-page4-password.html", data)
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

func (h Handler) HandlerRegisterPassword(w http.ResponseWriter, r *http.Request) {
	slog.Debug("HandlerRegisterPassword", "request_id", requestlog.GetRequestID(r.Context()), "path", r.URL.Path)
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
		http.Error(w, "Terms of Service and Privacy Policy not accepted", http.StatusBadRequest)
		return
	}

	password := r.FormValue("password")
	passwordConfirmation := r.FormValue("password-confirmation")

	if password != passwordConfirmation {
		http.Error(w, "passwords do not match", http.StatusBadRequest)
		return
	}

	valid := helpers.PasswordValidateLength(password)
	if valid != true {
		http.Error(w, "Invalid password length", http.StatusBadRequest)
		return
	}

	registrationToken := strings.TrimSpace(r.FormValue("registration-id"))
	if !helpers.ValidateTokenLength(registrationToken) {
		http.Error(w, "invalid registration token", http.StatusBadRequest)
		return
	}

	registrationTokenHash := helpers.HashRegistrationCode(registrationToken)

	valid, err := database.UserRegTableValidateRegistrationToken(registrationTokenHash)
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

	user, err := h.Services.RegistrationSavePassword(registrationToken, password)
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

	// band := models.Band{}

	var bandID string

	if user.AccessCodeHash != "" {
		validatedBandID, err := database.AccessCodesTableValidateCodeReturnBandID(r.Context(), user.AccessCodeHash)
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
		band, err := database.BandsTableGetBandByBandID(bandID)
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

		chatID, err := database.ChatsTableGetPrimaryChatIDByBandID(bandID)
		if err != nil {
			slog.Error("unable to load primary band chat for registration",
				"request_id", requestlog.GetRequestID(r.Context()),
				"band_id", bandID,
				"error", err,
			)
			writeRegistrationError(w, err)
			return
		}

		_, err = database.RegisterNewBandUser(r.Context(), newUser, bandID, chatID, user.RegistrationTokenHash, user.AccessCodeHash)
		if err != nil {
			slog.Error(
				"unable to save user",
				"request_id", requestlog.GetRequestID(r.Context()),
				"path", r.URL.Path,
				"error", err,
			)
			writeRegistrationError(w, err)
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

		h.clearRegistrationCookie(w)

		err = h.Services.RegistrationSendAccountVerificationEmail(r.Context(), newUser.UserID, newUser.Email)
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

		err = database.RegisterInitialUserBandAndChat(r.Context(), newUser, newBand, user.RegistrationTokenHash)
		if err != nil {
			slog.Error(
				"unable to register new user",
				"request_id", requestlog.GetRequestID(r.Context()),
				"path", r.URL.Path,
				"error", err,
			)
			writeRegistrationError(w, err)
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

		h.clearRegistrationCookie(w)

		err = h.Services.RegistrationSendAccountVerificationEmail(r.Context(), newUser.UserID, newUser.Email)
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

func (h Handler) clearRegistrationCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "registration_token",
		Value:    "",
		Path:     "/register",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.SessionCookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h Handler) renderEmailVerificationResendPage(w http.ResponseWriter, data models.AccountVerificationPage) error {
	var response bytes.Buffer
	if err := h.Tmpl.ExecuteTemplate(&response, "email-verification-resend.html", data); err != nil {
		return err
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, err := w.Write(response.Bytes())
	return err
}

func (h Handler) HandlerRegisterEmail(w http.ResponseWriter, r *http.Request) {
	slog.Debug("HandlerRegisterEmail", "request_id", requestlog.GetRequestID(r.Context()), "path", r.URL.Path)
	w.Header().Set("Cache-Control", "no-store")

	err := h.Tmpl.ExecuteTemplate(w, "register-page5-email.html", nil)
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

func (h Handler) HandlerLoginPage(w http.ResponseWriter, r *http.Request) {

	_, err := HelperGetAuthenticatedUser(r)
	if err == nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	data := models.LoginPageData{
		CSRFToken: csrf.Token(r),
	}

	if err := h.Tmpl.ExecuteTemplate(w, "login.html", data); err != nil {
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
	}
	return
}

func (h Handler) HandlerLogin(w http.ResponseWriter, r *http.Request) {

	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)

	if err := r.ParseForm(); err != nil {
		var sizeErr *http.MaxBytesError
		if errors.As(err, &sizeErr) {
			http.Error(w, "Invalid request", http.StatusRequestEntityTooLarge)
			return
		} else {
			http.Error(w, "Invalid request", http.StatusInternalServerError)
			return
		}
	}

	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")

	invalidCredentials := "* Invalid email or password *"
	tooManyAttempts := "* Too many attempts, please try again shortly *"

	session, err := h.Services.LoginValidation(r.Context(), email, password)
	if err != nil {
		if errors.Is(err, services.ErrLoginRateLimited) {
			w.Header().Set("Retry-After", "30")
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte(tooManyAttempts))
			return
		} else if errors.Is(err, services.ErrNotVerified) {
			data := models.LoginNotVerifiedData{
				CSRFToken: csrf.Token(r),
				Email:     email,
			}

			var response bytes.Buffer
			if err := h.Tmpl.ExecuteTemplate(&response, "login_not_verified", data); err != nil {
				slog.Error(
					"unable to render unverified login response",
					"request_id", requestlog.GetRequestID(r.Context()),
					"error", err,
				)
				http.Error(w, "Unable to process login", http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write(response.Bytes())
			return
		} else if errors.Is(err, services.ErrInvalidCredentials) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(invalidCredentials))
			return
		}
		slog.Error(
			"user unable to log in",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to log in", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    session.Token,
		Path:     "/",
		MaxAge:   3600 * 24 * 30,
		HttpOnly: true,
		Secure:   h.SessionCookieSecure,
		SameSite: http.SameSiteLaxMode,
	})

	w.Header().Set("HX-Redirect", "/")
	w.WriteHeader(http.StatusOK)
	return
}

func (h Handler) HandlerLogout(w http.ResponseWriter, r *http.Request) {

	cookie, err := r.Cookie("session_token")
	if err != nil && !errors.Is(err, http.ErrNoCookie) {
		http.Error(w, "Unable to log out", http.StatusBadRequest)
		return
	}

	if err == nil {
		tokenHash := helpers.HashSessionToken(cookie.Value)

		if err := database.SessionsTableDeleteSessionByToken(tokenHash); err != nil {
			slog.Error("unable to revoke session", "error", err)
			http.Error(w, "Unable to log out", http.StatusInternalServerError)
			return
		}
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   h.SessionCookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(1, 0).UTC(),
	})

	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", "/login")
		w.WriteHeader(http.StatusOK)
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)

}

func (h Handler) HandlerUserAgreementPage(w http.ResponseWriter, r *http.Request) {

	if err := h.Tmpl.ExecuteTemplate(w, "user-agreement.html", nil); err != nil {
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
	}
	return
}

func (h Handler) HandlerUserAgreement(w http.ResponseWriter, r *http.Request) {

	if err := h.Tmpl.ExecuteTemplate(w, "login.html", nil); err != nil {
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
	}
	return
}

func (h Handler) HandlerTermsPage(w http.ResponseWriter, r *http.Request) {
	err := h.Tmpl.ExecuteTemplate(w, "terms.html", nil)
	if err != nil {
		slog.Error("unable to render terms page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(
			w,
			"Unable to load page",
			http.StatusInternalServerError,
		)
	}
	return
}

func (h Handler) HandlerDownloadInstructions(w http.ResponseWriter, r *http.Request) {
	err := h.Tmpl.ExecuteTemplate(w, "webapp-instructions.html", nil)
	if err != nil {
		slog.Error("unable to render webapp-instructions.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(
			w,
			"Unable to load page",
			http.StatusInternalServerError,
		)
	}
	return
}

func (h Handler) HandlerPrivacyPage(w http.ResponseWriter, r *http.Request) {

	err := h.Tmpl.ExecuteTemplate(w, "privacy.html", nil)
	if err != nil {
		slog.Error(
			"unable to load privacy.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load privacy page", http.StatusInternalServerError)
		return
	}
}

func (h Handler) HandlerCreateAccessCode(w http.ResponseWriter, r *http.Request) {
	slog.Debug("HandlerCreateAccessCode", "request_id", requestlog.GetRequestID(r.Context()), "path", r.URL.Path)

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

	if !auth.User.Permissions.ManageMembers {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	user := auth.User
	band := auth.CurrentBand

	html, err := h.Services.RegistrationCreateAccessCode(r.Context(), user, band)
	if err != nil {
		slog.Error(
			"unable to load register-page1-access-code.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		writeRegistrationError(w, err)
		return
	}

	w.Write([]byte(html))
	return
}

func (h Handler) HandlerEmailVerificationPage(w http.ResponseWriter, r *http.Request) {

	token := strings.TrimSpace(r.URL.Query().Get("token"))
	expired := false
	if helpers.ValidateTokenLength(token) {
		tokenHash := helpers.HashRegistrationCode(token)
		_, _, err := database.EmailVerificationTableGetExpiredUserByTokenHash(
			r.Context(),
			tokenHash,
		)
		switch {
		case err == nil:
			expired = true
		case errors.Is(err, sql.ErrNoRows):
		default:
			slog.Error(
				"unable to check email verification expiration",
				"request_id", requestlog.GetRequestID(r.Context()),
				"error", err,
			)
		}
	}

	data := models.AccountVerificationPage{
		CSRFToken: csrf.Token(r),
		Token:     token,
		Expired:   expired,
	}

	w.Header().Set("Cache-Control", "no-store")
	// w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Referrer-Policy", "strict-origin")
	err := h.Tmpl.ExecuteTemplate(w, "email-verification.html", data)
	if err != nil {
		slog.Error(
			"unable to load email-verification.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		return
	}
}

func (h Handler) HandlerEmailVerification(w http.ResponseWriter, r *http.Request) {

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

	token := strings.TrimSpace(r.PostFormValue("token"))
	if !helpers.ValidateTokenLength(token) {
		http.Error(w, "Invalid verification request", http.StatusBadRequest)
		return
	}

	tokenHash := helpers.HashRegistrationCode(token)

	_, err := database.EmailVerificationTableValidateCodeReturnUserID(r.Context(), tokenHash)
	if err != nil {
		if errors.Is(err, database.ErrEmailVerificationCodeExpired) {
			data := models.AccountVerificationPage{
				CSRFToken: csrf.Token(r),
				Token:     token,
				Expired:   true,
			}

			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusGone)
			if renderErr := h.Tmpl.ExecuteTemplate(w, "email-verification.html", data); renderErr != nil {
				slog.Error(
					"unable to load expired email verification page",
					"request_id", requestlog.GetRequestID(r.Context()),
					"error", renderErr,
				)
			}
			return
		}

		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Invalid verification request", http.StatusBadRequest)
			return
		}

		slog.Error(
			"unable to validate email verification token",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to validate user", http.StatusInternalServerError)
		return
	}

	// registration, err := database.UsersRegTableGetRegistrationToken(tokenHash)
	// if err != nil {

	// }

	// notif := models.Notification{
	// 	BandID:    &band.BandID,
	// 	UserID:    user.UserID,
	// 	Type:      models.NotificationSetlistCreated,
	// 	ItemID:    setlist.SetlistID,
	// 	Body:      models.NotifBodySetlistCreated,
	// 	CreatedBy: user.UserID,
	// }

	// err = h.Services.CreateBandNotification(r.Context(), notif)
	// if err != nil {
	// 	slog.Error(
	// 		"unable to create notification",
	// 		"request_id", requestlog.GetRequestID(r.Context()),
	// 		"type", notif.Type,
	// 		"error", err,
	// 	)
	// }

	err = h.Tmpl.ExecuteTemplate(w, "email-verified.html", nil)
	if err != nil {
		slog.Error(
			"unable to load email-verification.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		return
	}
}

func (h Handler) HandlerEmailVerificationResendPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	data := models.LoginPageData{
		CSRFToken: csrf.Token(r),
	}

	if err := h.Tmpl.ExecuteTemplate(w, "email-verification-request.html", data); err != nil {
		slog.Error(
			"unable to render email verification request page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerEmailVerificationResend(w http.ResponseWriter, r *http.Request) {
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

	var err error
	token := strings.TrimSpace(r.FormValue("token"))
	if token != "" {
		err = h.Services.RegistrationResendExpiredAccountVerification(r.Context(), token)
	} else {
		email := r.FormValue("email")
		err = h.Services.RegistrationResendAccountVerificationEmail(r.Context(), email)
	}
	if err != nil {
		slog.Error(
			"unable to resend account verification email",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("* If an unverified account exists, a verification email will be sent *"))
}

func (h Handler) HandlerPasswordResetSendEmailPage(w http.ResponseWriter, r *http.Request) {

	data := models.LoginPageData{
		CSRFToken: csrf.Token(r),
	}

	if err := h.Tmpl.ExecuteTemplate(w, "password-reset.html", data); err != nil {
		slog.Error(
			"unable to execute password-reset-page.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerPasswordResetSendEmail(w http.ResponseWriter, r *http.Request) {

	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)

	if err := r.ParseForm(); err != nil {
		var sizeErr *http.MaxBytesError
		if errors.As(err, &sizeErr) {
			http.Error(w, "Invalid request", http.StatusRequestEntityTooLarge)
			return
		} else {
			http.Error(w, "Invalid request", http.StatusInternalServerError)
			return
		}
	}

	email := strings.TrimSpace(r.FormValue("email"))

	err := h.Services.PasswordResetSendEmail(r.Context(), email)
	if err != nil {
		slog.Error(
			"user unable to send password reset email",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to send password reset email", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte("An email to reset your password has been sent!"))
}

func (h Handler) HandlerPasswordResetPage(w http.ResponseWriter, r *http.Request) {

	token := r.URL.Query().Get("token")

	data := models.PasswordResetPageData{
		CSRFToken: csrf.Token(r),
		Token:     token,
	}

	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	if err := h.Tmpl.ExecuteTemplate(w, "new-password.html", data); err != nil {
		slog.Error(
			"unable to execute new-password.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to load password reset page", http.StatusInternalServerError)
	}
}

func (h Handler) HandlerPasswordReset(w http.ResponseWriter, r *http.Request) {

	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)

	if err := r.ParseForm(); err != nil {
		var sizeErr *http.MaxBytesError
		if errors.As(err, &sizeErr) {
			http.Error(w, "Invalid request", http.StatusRequestEntityTooLarge)
			return
		} else {
			http.Error(w, "Invalid request", http.StatusInternalServerError)
			return
		}
	}

	token := r.FormValue("token")
	password := strings.TrimSpace(r.FormValue("password"))
	confirmation := strings.TrimSpace(r.FormValue("password-confirmation"))

	if password != confirmation {
		http.Error(w, "Passwords do not match", http.StatusBadRequest)
		return
	}

	err := h.Services.PasswordReset(r.Context(), token, password)
	if err != nil {
		slog.Error(
			"unable to reset password",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to reset password", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte("* Password successfully updated! *"))
}
