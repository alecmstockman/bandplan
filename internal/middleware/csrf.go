package middleware

import (
	requestlog "bandplan/internal/logging"
	"log/slog"
	"net/http"

	"github.com/gorilla/csrf"
)

const csrfTokenCookieName = "csrf_token"

func CSRFTokenCookie(next http.Handler, secure bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{
			Name:     csrfTokenCookieName,
			Value:    csrf.Token(r),
			Path:     "/",
			Secure:   secure,
			HttpOnly: false,
			SameSite: http.SameSiteLaxMode,
		})

		next.ServeHTTP(w, r)
	})
}

func CSRFPlaintext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, csrf.PlaintextHTTPRequest(r))
	})
}

func CSRFErrorHandler(mux *http.ServeMux) http.Handler {
	return RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Log only the route pattern. URLs and form values may contain tokens.
		_, pattern := mux.Handler(r)
		reason := csrf.FailureReason(r)
		slog.Warn("CSRF request rejected",
			"request_id", requestlog.GetRequestID(r.Context()),
			"method", r.Method,
			"route", pattern,
			"reason", reason,
		)
		http.Error(w, "Forbidden - "+reason.Error(), http.StatusForbidden)
	}))
}
