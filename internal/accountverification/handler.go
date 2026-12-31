package accountverification

import (
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"bandplan/internal/tokens"
	"database/sql"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gorilla/csrf"
)

type Handler struct {
	tmpl    *template.Template
	service *Service
}

func NewHandler(tmpl *template.Template, service *Service) *Handler {
	return &Handler{tmpl: tmpl, service: service}
}

func (h *Handler) Page(w http.ResponseWriter, r *http.Request) {

	token := strings.TrimSpace(r.URL.Query().Get("token"))
	expired := false
	if tokens.ValidateTokenLength(token) {
		tokenHash := tokens.HashRegistrationCode(token)
		_, _, err := h.service.store.expiredUserByTokenHash(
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
	// Keep the form origin for CSRF checks without sharing the token in the URL.
	w.Header().Set("Referrer-Policy", "strict-origin")
	err := h.tmpl.ExecuteTemplate(w, "email-verification.html", data)
	if err != nil {
		slog.Error(
			"unable to load email-verification.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		return
	}
}

func (h *Handler) Verify(w http.ResponseWriter, r *http.Request) {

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
	if !tokens.ValidateTokenLength(token) {
		http.Error(w, "Invalid verification request", http.StatusBadRequest)
		return
	}

	tokenHash := tokens.HashRegistrationCode(token)

	_, err := h.service.store.redeemCode(r.Context(), tokenHash)
	if err != nil {
		if errors.Is(err, errVerificationCodeExpired) {
			data := models.AccountVerificationPage{
				CSRFToken: csrf.Token(r),
				Token:     token,
				Expired:   true,
			}

			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusGone)
			if renderErr := h.tmpl.ExecuteTemplate(w, "email-verification.html", data); renderErr != nil {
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

	err = h.tmpl.ExecuteTemplate(w, "email-verified.html", nil)
	if err != nil {
		slog.Error(
			"unable to load email-verification.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		return
	}
}

func (h *Handler) ResendPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	data := models.LoginPageData{
		CSRFToken: csrf.Token(r),
	}

	if err := h.tmpl.ExecuteTemplate(w, "email-verification-request.html", data); err != nil {
		slog.Error(
			"unable to render email verification request page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
	}
}

func (h *Handler) Resend(w http.ResponseWriter, r *http.Request) {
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
		err = h.service.ResendExpiredVerification(r.Context(), token)
	} else {
		email := r.FormValue("email")
		err = h.service.ResendVerificationEmail(r.Context(), email)
	}
	if err != nil {
		slog.Error(
			"unable to resend account verification email",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Couldn't send a verification email right now. Please try again shortly.", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("* If an unverified account exists, a verification email will be sent *"))
}
