package middleware

import (
	"bandplan/src/handlers"
	"bandplan/src/helpers"
	requestlog "bandplan/src/logging"
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/google/uuid"
)

func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, band, err := helpers.HelperGetAuthenticatedUserAndBand(r)
		if err != nil {
			if errors.Is(err, helpers.ErrNoBand) {
				if r.Header.Get("HX-Request") == "true" {
					w.Header().Set("HX-Redirect", "/band/create")
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				http.Redirect(w, r, "/band/create", http.StatusSeeOther)
				return
			}
			logAuthFailure(r, err,
				"Unable to authorize user",
				"request_id", requestlog.GetRequestID(r.Context()),
				"path", r.URL.Path,
				"hx_header", r.Header.Get("HX-Request"),
				"err", err,
			)
			if r.Header.Get("HX-Request") == "true" {
				w.Header().Set("HX-Redirect", "/login")
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		auth := handlers.AuthContext{
			User:        user,
			CurrentBand: band,
		}

		ctx := context.WithValue(
			r.Context(),
			handlers.AuthContextKey,
			auth,
		)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := handlers.HelperGetAuthenticatedUser(r)
		if err != nil {
			logAuthFailure(r, err,
				"middleware - RequireUser",
				"request_id", requestlog.GetRequestID(r.Context()),
				"path", r.URL.Path,
				"error", err,
			)
			if r.Header.Get("HX-Request") == "true" {
				w.Header().Set("HX-Redirect", "/login")
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		auth := handlers.AuthContext{User: user}
		ctx := context.WithValue(r.Context(), handlers.AuthContextKey, auth)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func logAuthFailure(r *http.Request, err error, message string, args ...any) {
	level := slog.LevelError
	if errors.Is(err, http.ErrNoCookie) || errors.Is(err, sql.ErrNoRows) {
		level = slog.LevelDebug
	}
	slog.Log(r.Context(), level, message, args...)
}

func MiddlewareRecover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				// Preserve net/http's intentional connection-abort behavior.
				if recovered == http.ErrAbortHandler {
					panic(recovered)
				}

				slog.ErrorContext(r.Context(),
					"panic recovered",
					"request_id", requestlog.GetRequestID(r.Context()),
					"method", r.Method,
					"path", safeRequestLogPath(r),
					"panic", recovered,
					"stack", string(debug.Stack()),
				)

				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()

		next.ServeHTTP(w, r)
	})
}

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := uuid.NewString()

		w.Header().Set("X-Request-ID", requestID)

		ctx := context.WithValue(
			r.Context(),
			requestlog.RequestIDKey,
			requestID,
		)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func ClientIP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			http.Error(w, "Invalid client address", http.StatusBadRequest)
			return
		}

		ip := net.ParseIP(host)
		if ip == nil {
			http.Error(w, "Invalid client address", http.StatusBadRequest)
			return
		}

		ctx := requestlog.WithClientIP(r.Context(), ip.String())
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func RequestLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		start := time.Now()
		requestID := requestlog.GetRequestID(r.Context())

		if _, ok := r.Context().Value(handlers.AuthContextKey).(handlers.AuthContext); ok {
			slog.Info(r.Method+" "+safeRequestLogPath(r)+"  started - ", "request_id", requestID)
		}

		next.ServeHTTP(w, r)

		duration := time.Since(start).Round(100 * time.Microsecond)

		slog.Info(
			r.Method+" "+safeRequestLogPath(r)+"  completed - ",
			"request_id", requestID,
			"duration", duration,
		)
	})
}

// Subscription URLs are bearer credentials; never include their tokens in logs.
func safeRequestLogPath(r *http.Request) string {
	if strings.HasPrefix(r.URL.Path, "/calendar/feed/") || strings.HasPrefix(r.URL.Path, "/calendar/feeds/") {
		return "/calendar/feeds/[redacted]"
	}
	return r.URL.Path
}
