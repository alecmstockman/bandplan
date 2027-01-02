package auth

import (
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gorilla/csrf"
)

func (h *Handler) PasswordResetRequestPage(w http.ResponseWriter, r *http.Request) {

	data := models.LoginPageData{
		CSRFToken: csrf.Token(r),
	}

	if err := h.tmpl.ExecuteTemplate(w, "password-reset.html", data); err != nil {
		slog.Error(
			"unable to execute password-reset-page.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
	}
}

func (h *Handler) PasswordResetRequest(w http.ResponseWriter, r *http.Request) {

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

	err := h.service.PasswordResetSendEmail(r.Context(), email)
	switch {
	case err == nil, errors.Is(err, ErrInvalidCredentials),
		errors.Is(err, ErrLoginRateLimited), errors.Is(err, errPasswordResetRateLimited):
	default:
		slog.Error(
			"unable to send password reset email",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte("If this address is eligible for password recovery, we’ll send a reset link."))
}

func (h *Handler) PasswordResetPage(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")

	data := PasswordResetPageData{
		CSRFToken: csrf.Token(r),
		Token:     token,
	}

	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	if err := h.tmpl.ExecuteTemplate(w, "new-password.html", data); err != nil {
		slog.Error(
			"unable to execute new-password.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to load password reset page", http.StatusInternalServerError)
	}
}

func (h *Handler) PasswordReset(w http.ResponseWriter, r *http.Request) {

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

	err := h.service.PasswordReset(r.Context(), token, password)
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
