package auth

import (
	"bandplan/internal/analytics"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"bytes"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/csrf"
)

type Handler struct {
	tmpl                *template.Template
	service             *Service
	sessionCookieSecure bool
}

func NewHandler(
	tmpl *template.Template,
	service *Service,
	sessionCookieSecure bool,
) *Handler {
	return &Handler{tmpl: tmpl, service: service, sessionCookieSecure: sessionCookieSecure}
}

func (h *Handler) LoginPage(w http.ResponseWriter, r *http.Request) {

	_, err := h.service.AuthenticatedUser(r)
	if err == nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	data := models.LoginPageData{
		CSRFToken: csrf.Token(r),
	}

	if err := h.tmpl.ExecuteTemplate(w, "login.html", data); err != nil {
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
	}
	return
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {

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

	email := strings.TrimSpace(r.PostForm.Get("email"))
	password := r.PostForm.Get("password")

	invalidCredentials := "* Invalid email or password *"
	tooManyAttempts := "* Too many attempts, please try again shortly *"

	session, err := h.service.LoginValidation(r.Context(), email, password)
	if err != nil {
		if errors.Is(err, ErrLoginRateLimited) {
			w.Header().Set("Retry-After", "30")
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte(tooManyAttempts))
			return
		} else if errors.Is(err, ErrNotVerified) {
			data := LoginNotVerifiedData{
				CSRFToken: csrf.Token(r),
				Email:     email,
			}

			var response bytes.Buffer
			if err := h.tmpl.ExecuteTemplate(&response, "login_not_verified", data); err != nil {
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
		} else if errors.Is(err, ErrInvalidCredentials) {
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

	// Identify the user by their stable user_id; email is PII so it goes on the
	// person, not on events.
	analytics.IdentifyUser(session.UsersID, map[string]any{
		"email": strings.ToLower(email),
	})
	analytics.CaptureFor(session.UsersID, "user_logged_in", nil)
	analytics.Logger().InfoContext(r.Context(), "user logged in", "posthogDistinctId", session.UsersID)

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    session.Token,
		Path:     "/",
		MaxAge:   3600 * 24 * 30,
		HttpOnly: true,
		Secure:   h.sessionCookieSecure,
		SameSite: http.SameSiteLaxMode,
	})

	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", "/")
		w.WriteHeader(http.StatusOK)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {

	cookie, err := r.Cookie("session_token")
	if err != nil && !errors.Is(err, http.ErrNoCookie) {
		http.Error(w, "Unable to log out", http.StatusBadRequest)
		return
	}

	if err == nil {
		if err := h.service.revokeSession(r.Context(), cookie.Value); err != nil {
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
		Secure:   h.sessionCookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(1, 0).UTC(),
	})
	// The next page with browser analytics clears the previous user's identity.
	http.SetCookie(w, &http.Cookie{
		Name:     "bandplan_analytics_reset",
		Value:    "1",
		Path:     "/",
		Secure:   h.sessionCookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   365 * 24 * 60 * 60,
	})

	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", "/login")
		w.WriteHeader(http.StatusOK)
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)

}
