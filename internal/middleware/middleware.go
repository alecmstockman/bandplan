package middleware

import (
	"bandplan/internal/analytics"
	"bandplan/internal/auth"
	requestlog "bandplan/internal/logging"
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

// LimitChecklistForms runs before CSRF reads and caches the submitted form.
func LimitChecklistForms(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && (r.URL.Path == "/checklist/add" || r.URL.Path == "/checklist/update") {
			const limit = 32 * 1024
			r.Body = http.MaxBytesReader(w, r.Body, limit)
			err := r.ParseForm()
			if err == nil && strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "multipart/form-data") {
				err = r.ParseMultipartForm(limit)
			}
			if err != nil {
				var sizeErr *http.MaxBytesError
				if errors.As(err, &sizeErr) {
					http.Error(w, "Checklist form exceeds 32 KB", http.StatusRequestEntityTooLarge)
				} else {
					http.Error(w, "Invalid form", http.StatusBadRequest)
				}
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func RequireAuth(service *auth.Service, next http.Handler) http.Handler {
	// Recover handler panics with the authenticated request context. The outer
	// route recovery still handles panics raised while authenticating.
	next = MiddlewareRecover(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, band, err := service.AuthenticatedUserAndBand(r)
		if err != nil {
			if errors.Is(err, auth.ErrNoBand) {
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
		authContext := auth.Context{
			User:        user,
			CurrentBand: band,
		}

		ctx := auth.WithContext(r.Context(), authContext)
		// Carry the stable user id so PostHog captures made during this request
		// can be attributed to the signed-in user.
		ctx = analytics.WithDistinctID(ctx, user.UserID)
		observeBandPage(w, r.WithContext(ctx), next, func() {
			analytics.Capture(ctx, "band_page_viewed", map[string]any{"band_id": band.BandID})
		})
	})
}

func RequireUser(service *auth.Service, next http.Handler) http.Handler {
	next = MiddlewareRecover(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := service.AuthenticatedUser(r)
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

		ctx := auth.WithContext(r.Context(), auth.Context{User: user})
		ctx = analytics.WithDistinctID(ctx, user.UserID)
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

		if _, err := auth.FromContext(r.Context()); err == nil {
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
