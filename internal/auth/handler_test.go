package auth

import (
	"bandplan/internal/tokens"
	"database/sql"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestLoginSuccess(t *testing.T) {
	const (
		email    = "user@example.com"
		password = "test-password"
		userID   = "user-id"
	)

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create database mock: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	passwordHash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("hash test password: %v", err)
	}
	now := time.Now()

	mock.ExpectQuery(`FROM users u`).
		WithArgs(email).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "user_id", "name", "first_name", "last_name",
			"display_name", "email", "slug", "password_hash",
			"profile_image_id", "profile_image_path", "timezone",
			"is_email_verified", "legal_accepted", "legal_accepted_at",
			"terms_version", "privacy_version", "last_login", "created_at", "updated_at",
		}).AddRow(
			1, userID, "Test User", "Test", "User",
			"Test User", email, "test-user", passwordHash,
			"", "", "UTC",
			true, true, now,
			"", "", now, now, now,
		))

	mock.ExpectQuery(`SELECT is_email_verified FROM users`).
		WithArgs(userID).
		WillReturnRows(sqlmock.NewRows([]string{"is_email_verified"}).AddRow(true))

	mock.ExpectQuery(`INSERT INTO sessions`).
		WithArgs(userID, nil, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "user_id", "band_id", "created_at", "expires_at",
		}).AddRow(1, userID, nil, now, now.Add(30*24*time.Hour)))

	handler := NewHandler(nil, NewService(allowAllLoginLimiter{}, NewStore(db)), true)
	form := url.Values{
		"email":    {email},
		"password": {password},
	}
	req := httptest.NewRequest(http.MethodPost, "/login/enter", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	handler.Login(recorder, req)

	if recorder.Code != http.StatusSeeOther {
		t.Fatalf("status = %d; want %d; body = %q",
			recorder.Code, http.StatusSeeOther, recorder.Body.String())
	}
	if got := recorder.Header().Get("Location"); got != "/" {
		t.Errorf("Location = %q; want /", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("database expectations: %v", err)
	}

	response := recorder.Result()
	defer response.Body.Close()

	cookies := response.Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies; want one session cookie", len(cookies))
	}
	cookie := cookies[0]
	if cookie.Name != "session_token" || cookie.Value == "" {
		t.Errorf("expected a nonempty session_token cookie; got name %q", cookie.Name)
	}
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("cookie flags: HttpOnly=%t, Secure=%t, SameSite=%v; want true, true, Lax",
			cookie.HttpOnly, cookie.Secure, cookie.SameSite)
	}
}

func TestLoginMissingEmail(t *testing.T) {
	handler := NewHandler(nil, NewService(nil, nil), true)

	form := url.Values{"password": {"test-password"}}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	handler.Login(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d; want %d", recorder.Code, http.StatusUnauthorized)
	}
	if got := recorder.Body.String(); got != "* Invalid email or password *" {
		t.Errorf("body = %q; want generic invalid credentials message", got)
	}
	if got := recorder.Header().Get("Set-Cookie"); got != "" {
		t.Errorf("Set-Cookie = %q; want no cookie after failed login", got)
	}
}

func TestLoginUnknownEmail(t *testing.T) {
	const email = "unknown@example.com"

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create database mock: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	mock.ExpectQuery(`FROM users u`).
		WithArgs(email).
		WillReturnError(sql.ErrNoRows)

	handler := NewHandler(nil, NewService(allowAllLoginLimiter{}, NewStore(db)), true)
	form := url.Values{
		"email":    {email},
		"password": {"test-password"},
	}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	handler.Login(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d; want %d; body = %q",
			recorder.Code, http.StatusUnauthorized, recorder.Body.String())
	}
	if got := recorder.Body.String(); got != "* Invalid email or password *" {
		t.Errorf("body = %q; want generic invalid credentials message", got)
	}
	if len(recorder.Header().Values("Set-Cookie")) != 0 {
		t.Error("unexpected Set-Cookie header for an unknown email")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("database expectations: %v", err)
	}
}

func TestLoginEmailVerification(t *testing.T) {
	const (
		email    = "user@example.com"
		password = "test-password"
		userID   = "user-id"
	)

	passwordHash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("hash test password: %v", err)
	}

	tmpl, err := template.ParseFiles("../../templates/auth/login-not-verified.html")
	if err != nil {
		t.Fatalf("parse verification template: %v", err)
	}

	for _, tc := range []struct {
		name       string
		verified   bool
		wantStatus int
	}{
		{"unverified", false, http.StatusUnauthorized},
		{"verified", true, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("create database mock: %v", err)
			}
			t.Cleanup(func() { _ = db.Close() })

			now := time.Now()
			mock.ExpectQuery(`FROM users u`).
				WithArgs(email).
				WillReturnRows(sqlmock.NewRows([]string{
					"id", "user_id", "name", "first_name", "last_name",
					"display_name", "email", "slug", "password_hash",
					"profile_image_id", "profile_image_path", "timezone",
					"is_email_verified", "legal_accepted", "legal_accepted_at",
					"terms_version", "privacy_version", "last_login", "created_at", "updated_at",
				}).AddRow(
					1, userID, "Test User", "Test", "User",
					"Test User", email, "test-user", passwordHash,
					"", "", "UTC", tc.verified, true, now,
					"", "", now, now, now,
				))

			mock.ExpectQuery(`SELECT is_email_verified FROM users`).
				WithArgs(userID).
				WillReturnRows(sqlmock.NewRows([]string{"is_email_verified"}).AddRow(tc.verified))

			if tc.verified {
				mock.ExpectQuery(`INSERT INTO sessions`).
					WithArgs(userID, nil, sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnRows(sqlmock.NewRows([]string{
						"id", "user_id", "band_id", "created_at", "expires_at",
					}).AddRow(1, userID, nil, now, now.Add(30*24*time.Hour)))
			}

			handler := NewHandler(tmpl, NewService(allowAllLoginLimiter{}, NewStore(db)), true)
			form := url.Values{"email": {email}, "password": {password}}
			req := httptest.NewRequest(http.MethodPost, "/login/enter", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("HX-Request", "true")
			recorder := httptest.NewRecorder()

			handler.Login(recorder, req)

			if recorder.Code != tc.wantStatus {
				t.Fatalf("status = %d; want %d; body = %q",
					recorder.Code, tc.wantStatus, recorder.Body.String())
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("database expectations: %v", err)
			}

			response := recorder.Result()
			defer response.Body.Close()
			cookies := response.Cookies()

			if !tc.verified {
				if !strings.Contains(recorder.Body.String(), "Resend Verification Link") {
					t.Error("expected the email verification prompt")
				}
				if len(cookies) != 0 {
					t.Error("unexpected cookie for an unverified user")
				}
				return
			}

			if got := response.Header.Get("HX-Redirect"); got != "/" {
				t.Errorf("HX-Redirect = %q; want /", got)
			}
			if len(cookies) != 1 {
				t.Fatalf("got %d cookies; want one session cookie", len(cookies))
			}
			cookie := cookies[0]
			if cookie.Name != "session_token" || cookie.Value == "" {
				t.Error("expected a nonempty session_token cookie")
			}
			if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode {
				t.Errorf("cookie flags: HttpOnly=%t, Secure=%t, SameSite=%v; want true, true, Lax",
					cookie.HttpOnly, cookie.Secure, cookie.SameSite)
			}
		})
	}
}

func TestLoginWrongPassword(t *testing.T) {
	const email = "user@example.com"

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create database mock: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	passwordHash, err := HashPassword("test-password")
	if err != nil {
		t.Fatalf("hash test password: %v", err)
	}
	now := time.Now()

	mock.ExpectQuery(`FROM users u`).
		WithArgs(email).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "user_id", "name", "first_name", "last_name",
			"display_name", "email", "slug", "password_hash",
			"profile_image_id", "profile_image_path", "timezone",
			"is_email_verified", "legal_accepted", "legal_accepted_at",
			"terms_version", "privacy_version", "last_login", "created_at", "updated_at",
		}).AddRow(
			1, "user-id", "Test User", "Test", "User",
			"Test User", email, "test-user", passwordHash,
			"", "", "UTC",
			true, true, now,
			"", "", now, now, now,
		))

	handler := NewHandler(nil, NewService(allowAllLoginLimiter{}, NewStore(db)), true)
	form := url.Values{
		"email":    {email},
		"password": {"wrong-password"},
	}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	handler.Login(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d; want %d; body = %q",
			recorder.Code, http.StatusUnauthorized, recorder.Body.String())
	}
	if got := recorder.Body.String(); got != "* Invalid email or password *" {
		t.Errorf("body = %q; want generic invalid credentials message", got)
	}
	if got := recorder.Header().Values("Set-Cookie"); len(got) != 0 {
		t.Error("unexpected Set-Cookie header after failed login")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("database expectations: %v", err)
	}
}

type allowAllLoginLimiter struct{}

func (allowAllLoginLimiter) Allow(string) bool { return true }
func (allowAllLoginLimiter) Reset(string)      {}

func TestLoginMissingPassword(t *testing.T) {
	handler := NewHandler(nil, NewService(allowAllLoginLimiter{}, nil), true)

	form := url.Values{"email": {"testemail@email.com"}}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	handler.Login(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d; want %d", recorder.Code, http.StatusUnauthorized)
	}
	if got := recorder.Body.String(); got != "* Invalid email or password *" {
		t.Errorf("body = %q; want generic invalid credentials message", got)
	}
	if got := recorder.Header().Get("Set-Cookie"); got != "" {
		t.Errorf("Set-Cookie = %q; want no cookie after failed login", got)
	}
}

func TestLoginTooLongPassword(t *testing.T) {
	handler := NewHandler(nil, NewService(allowAllLoginLimiter{}, nil), true)

	form := url.Values{
		"email":    {"testemail@email.com"},
		"password": {"te"},
	}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	handler.Login(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d; want %d", recorder.Code, http.StatusUnauthorized)
	}
	if got := recorder.Body.String(); got != "* Invalid email or password *" {
		t.Errorf("body = %q; want generic invalid credentials message", got)
	}
	if got := recorder.Header().Get("Set-Cookie"); got != "" {
		t.Errorf("Set-Cookie = %q; want no cookie after failed login", got)
	}
}

func TestLoginTooShortPassword(t *testing.T) {
	handler := NewHandler(nil, NewService(allowAllLoginLimiter{}, nil), true)

	password := strings.Repeat("a", 256)

	form := url.Values{
		"email":    {"testemail@email.com"},
		"password": {password},
	}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	handler.Login(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d; want %d", recorder.Code, http.StatusUnauthorized)
	}
	if got := recorder.Body.String(); got != "* Invalid email or password *" {
		t.Errorf("body = %q; want generic invalid credentials message", got)
	}
	if got := recorder.Header().Get("Set-Cookie"); got != "" {
		t.Errorf("Set-Cookie = %q; want no cookie after failed login", got)
	}
}

func TestLoginSessionInsertFails(t *testing.T) {
	const (
		email    = "user@example.com"
		password = "test-password"
		userID   = "user-id"
	)

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create database mock: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	passwordHash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("hash test password: %v", err)
	}
	now := time.Now()

	mock.ExpectQuery(`FROM users u`).
		WithArgs(email).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "user_id", "name", "first_name", "last_name",
			"display_name", "email", "slug", "password_hash",
			"profile_image_id", "profile_image_path", "timezone",
			"is_email_verified", "legal_accepted", "legal_accepted_at",
			"terms_version", "privacy_version", "last_login", "created_at", "updated_at",
		}).AddRow(
			1, userID, "Test User", "Test", "User",
			"Test User", email, "test-user", passwordHash,
			"", "", "UTC", true, true, now,
			"", "", now, now, now,
		))

	mock.ExpectQuery(`SELECT is_email_verified FROM users`).
		WithArgs(userID).
		WillReturnRows(sqlmock.NewRows([]string{"is_email_verified"}).AddRow(true))

	mock.ExpectQuery(`INSERT INTO sessions`).
		WithArgs(userID, nil, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnError(sql.ErrConnDone)

	handler := NewHandler(nil, NewService(allowAllLoginLimiter{}, NewStore(db)), true)
	form := url.Values{"email": {email}, "password": {password}}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	handler.Login(recorder, req)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d; want %d; body = %q",
			recorder.Code, http.StatusInternalServerError, recorder.Body.String())
	}
	if len(recorder.Header().Values("Set-Cookie")) != 0 {
		t.Error("unexpected Set-Cookie header after session insert failed")
	}
	if got := recorder.Header().Get("HX-Redirect"); got != "" {
		t.Errorf("HX-Redirect = %q; want no redirect", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("database expectations: %v", err)
	}
}

type denyingLoginLimiter struct{}

func (denyingLoginLimiter) Allow(string) bool { return false }
func (denyingLoginLimiter) Reset(string)      {}

func TestLoginRateLimited(t *testing.T) {
	handler := NewHandler(nil, NewService(denyingLoginLimiter{}, nil), true)

	form := url.Values{
		"email":    {"user@example.com"},
		"password": {"test-password"},
	}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	handler.Login(recorder, req)

	if recorder.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d; want %d", recorder.Code, http.StatusTooManyRequests)
	}
	if got := recorder.Header().Get("Retry-After"); got != "30" {
		t.Errorf("Retry-After = %q; want 30", got)
	}
	if got := recorder.Header().Get("Set-Cookie"); got != "" {
		t.Errorf("Set-Cookie = %q; want no cookie after rate-limited login", got)
	}

}

func TestLoginBodyTooLarge(t *testing.T) {
	handler := NewHandler(nil, nil, true)

	form := url.Values{
		"email":    {"user@example.com"},
		"password": {"test-password"},
		"padding":  {strings.Repeat("a", 16*1024)},
	}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	handler.Login(recorder, req)

	if recorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d; want %d; body = %q",
			recorder.Code, http.StatusRequestEntityTooLarge, recorder.Body.String())
	}
	if len(recorder.Header().Values("Set-Cookie")) != 0 {
		t.Error("unexpected Set-Cookie header for an oversized request")
	}
}

func TestLogoutSuccess(t *testing.T) {
	const token = "test-session-token"

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create database mock: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	mock.ExpectExec(`DELETE FROM sessions`).
		WithArgs(tokens.HashSessionToken(token)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	handler := NewHandler(nil, NewService(nil, NewStore(db)), true)
	req := httptest.NewRequest(http.MethodPost, "/logout", nil)
	req.AddCookie(&http.Cookie{Name: "session_token", Value: token})
	recorder := httptest.NewRecorder()

	handler.Logout(recorder, req)

	if recorder.Code != http.StatusSeeOther {
		t.Fatalf("status = %d; want %d", recorder.Code, http.StatusSeeOther)
	}
	if got := recorder.Header().Get("Location"); got != "/login" {
		t.Errorf("Location = %q; want /login", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("database expectations: %v", err)
	}

	response := recorder.Result()
	defer response.Body.Close()

	cookie := requireResponseCookie(t, response, "session_token")
	if cookie.Value != "" || cookie.MaxAge >= 0 || cookie.Path != "/" {
		t.Errorf("expected an empty session cookie marked for deletion at path /; got MaxAge=%d, Path=%q",
			cookie.MaxAge, cookie.Path)
	}

	resetCookie := requireResponseCookie(t, response, "bandplan_analytics_reset")
	if resetCookie.Value != "1" {
		t.Errorf("analytics reset cookie = %q; want 1", resetCookie.Value)
	}
}

func TestLogoutHTMX(t *testing.T) {
	const token = "test-session-token"

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create database mock: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	mock.ExpectExec(`DELETE FROM sessions`).
		WithArgs(tokens.HashSessionToken(token)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	handler := NewHandler(nil, NewService(nil, NewStore(db)), true)
	req := httptest.NewRequest(http.MethodPost, "/logout", nil)
	req.AddCookie(&http.Cookie{Name: "session_token", Value: token})
	req.Header.Set("HX-Request", "true")
	recorder := httptest.NewRecorder()

	handler.Logout(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d; want %d", recorder.Code, http.StatusOK)
	}
	if got := recorder.Header().Get("HX-Redirect"); got != "/login" {
		t.Errorf("HX-Redirect = %q; want /login", got)
	}
	if got := recorder.Header().Get("Location"); got != "" {
		t.Errorf("Location = %q; want no standard redirect", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("database expectations: %v", err)
	}
}

func TestLogoutWithoutSessionCookie(t *testing.T) {
	handler := NewHandler(nil, nil, true)
	req := httptest.NewRequest(http.MethodPost, "/logout", nil)
	recorder := httptest.NewRecorder()

	handler.Logout(recorder, req)

	if recorder.Code != http.StatusSeeOther {
		t.Fatalf("status = %d; want %d", recorder.Code, http.StatusSeeOther)
	}
	if got := recorder.Header().Get("Location"); got != "/login" {
		t.Errorf("Location = %q; want /login", got)
	}

	response := recorder.Result()
	defer response.Body.Close()

	cookie := requireResponseCookie(t, response, "session_token")
	if cookie.Value != "" || cookie.MaxAge >= 0 || cookie.Path != "/" {
		t.Errorf("expected an empty session cookie marked for deletion at path /; got MaxAge=%d, Path=%q",
			cookie.MaxAge, cookie.Path)
	}
}

func TestLogoutSessionDeleteFails(t *testing.T) {
	const token = "test-session-token"

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create database mock: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	mock.ExpectExec(`DELETE FROM sessions`).
		WithArgs(tokens.HashSessionToken(token)).
		WillReturnError(sql.ErrConnDone)

	handler := NewHandler(nil, NewService(nil, NewStore(db)), true)
	req := httptest.NewRequest(http.MethodPost, "/logout", nil)
	req.AddCookie(&http.Cookie{Name: "session_token", Value: token})
	recorder := httptest.NewRecorder()

	handler.Logout(recorder, req)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d; want %d", recorder.Code, http.StatusInternalServerError)
	}
	if len(recorder.Header().Values("Set-Cookie")) != 0 {
		t.Error("unexpected Set-Cookie header after session deletion failed")
	}
	if got := recorder.Header().Get("Location"); got != "" {
		t.Errorf("Location = %q; want no redirect", got)
	}
	if got := recorder.Header().Get("HX-Redirect"); got != "" {
		t.Errorf("HX-Redirect = %q; want no redirect", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("database expectations: %v", err)
	}
}

func requireResponseCookie(t *testing.T, response *http.Response, name string) *http.Cookie {
	t.Helper()

	for _, cookie := range response.Cookies() {
		if cookie.Name == name {
			return cookie
		}
	}
	t.Fatalf("response is missing cookie %q", name)
	return nil
}
