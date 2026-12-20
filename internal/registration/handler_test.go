package registration

import (
	"bandplan/internal/database"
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

func TestRegistrationHandlerMissingAuthContext(t *testing.T) {
	handler := Handler{}
	tests := []struct {
		method string
		path   string
		handle http.HandlerFunc
	}{
		{http.MethodPost, "/admin/access-code", handler.CreateAccessCode},
	}

	for _, test := range tests {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, nil)
			recorder := httptest.NewRecorder()

			test.handle(recorder, request)

			if recorder.Code != http.StatusInternalServerError {
				t.Errorf("status code = %d; want %d", recorder.Code, http.StatusInternalServerError)
			}
		})
	}
}

func registrationRows(tokenHash, bandID string, expiresAt time.Time) *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "user_registration_id", "access_code_hash", "first_name",
		"last_name", "display_name", "band_id", "timezone", "email",
		"email_verified", "created_at", "updated_at", "expires_at",
	}).AddRow(
		"1", tokenHash, "", "Alex", "Smith", "Alex", bandID, "UTC",
		"alex@example.com", false, time.Now(), time.Now(), expiresAt,
	)
}

func registrationTestDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create database mock: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db, mock
}

func TestRegisterProfileRedirectAllowsSafeRefresh(t *testing.T) {
	for _, secure := range []bool{false, true} {
		t.Run(map[bool]string{false: "http", true: "https"}[secure], func(t *testing.T) {
			db, mock := registrationTestDB(t)
			expiresAt := time.Now().Add(10 * time.Minute).Truncate(time.Second)
			mock.ExpectExec(`DELETE FROM user_registrations`).
				WithArgs("alex@example.com").
				WillReturnResult(sqlmock.NewResult(0, 0))
			mock.ExpectQuery(`INSERT INTO user_registrations`).
				WithArgs(sqlmock.AnyArg(), "", "Alex", "Smith", "Alex", "", "UTC", "alex@example.com", sqlmock.AnyArg()).
				WillReturnRows(registrationRows("stored-token-hash", "", expiresAt))

			h := Handler{
				service:             NewService(db),
				sessionCookieSecure: secure,
				tmpl: template.Must(template.New("register-page3-band.html").
					Parse(`{{ .User.Email }}|{{ .RegistrationToken }}|{{ .Band.Name }}`)),
			}
			form := url.Values{
				"email": {"alex@example.com"}, "email-confirmation": {"alex@example.com"},
				"first-name": {"Alex"}, "last-name": {"Smith"}, "display-name": {"Alex"},
				"timezone": {"UTC"},
			}
			request := httptest.NewRequest(http.MethodPost, "/register/2-submit", strings.NewReader(form.Encode()))
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			recorder := httptest.NewRecorder()
			h.UserInfoSubmit(recorder, request)

			if recorder.Code != http.StatusSeeOther || recorder.Header().Get("Location") != "/register/3" {
				t.Fatalf("response = %d, Location %q; want 303 /register/3", recorder.Code, recorder.Header().Get("Location"))
			}
			cookies := recorder.Result().Cookies()
			if len(cookies) != 1 {
				t.Fatalf("cookies = %d; want 1", len(cookies))
			}
			cookie := cookies[0]
			if cookie.Name != "registration_token" || !tokens.ValidateTokenLength(cookie.Value) {
				t.Fatalf("missing valid registration cookie")
			}
			if cookie.Path != "/register" || !cookie.HttpOnly || cookie.Secure != secure || cookie.SameSite != http.SameSiteLaxMode {
				t.Fatalf("unexpected registration cookie attributes")
			}
			if !cookie.Expires.Equal(expiresAt) {
				t.Errorf("cookie expiry = %v; want %v", cookie.Expires, expiresAt)
			}
			if strings.Contains(recorder.Header().Get("Location"), cookie.Value) {
				t.Error("redirect exposes registration token")
			}

			// Following the redirect and refreshing must only read registration.
			for range 2 {
				mock.ExpectQuery(`FROM user_registrations`).
					WithArgs(tokens.HashRegistrationCode(cookie.Value)).
					WillReturnRows(registrationRows(tokens.HashRegistrationCode(cookie.Value), "", expiresAt))
				request := httptest.NewRequest(http.MethodGet, "/register/3", nil)
				request.AddCookie(cookie)
				recorder := httptest.NewRecorder()
				h.BandPage(recorder, request)
				if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "alex@example.com|"+cookie.Value) {
					t.Fatalf("band page response = %d: %s", recorder.Code, recorder.Body.String())
				}
				if recorder.Header().Get("Cache-Control") != "no-store" {
					t.Error("band page must not be cached")
				}
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRegisterBandPageFormTokenTakesPrecedenceOverCookie(t *testing.T) {
	db, mock := registrationTestDB(t)
	originalDB := database.DB
	database.DB = db
	t.Cleanup(func() { database.DB = originalDB })
	token := strings.Repeat("a", 64)
	bandID := "invited-band"
	mock.ExpectQuery(`FROM user_registrations`).
		WithArgs(tokens.HashRegistrationCode(token)).
		WillReturnRows(registrationRows(tokens.HashRegistrationCode(token), bandID, time.Now().Add(time.Minute)))
	mock.ExpectQuery(`FROM bands`).
		WithArgs(bandID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "band_id", "name", "slug", "email_address", "created_at", "created_by", "updated_at", "updated_by",
		}).AddRow(1, bandID, "Invited Band", "invited-band", "", time.Now(), "admin", time.Now(), "admin"))

	form := url.Values{"registration-id": {token}}
	request := httptest.NewRequest(http.MethodPost, "/register/3", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: "registration_token", Value: strings.Repeat("b", 64)})
	recorder := httptest.NewRecorder()
	h := Handler{
		service: NewService(db),
		tmpl:    template.Must(template.New("register-page3-band.html").Parse(`{{ .Band.Name }}`)),
	}
	h.BandPage(recorder, request)
	if recorder.Code != http.StatusOK || recorder.Body.String() != "Invited Band" {
		t.Fatalf("response = %d: %s", recorder.Code, recorder.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestRegisterBandPageRejectsExpiredCookieRegistration(t *testing.T) {
	db, mock := registrationTestDB(t)
	token := strings.Repeat("a", 64)
	mock.ExpectQuery(`FROM user_registrations`).
		WithArgs(tokens.HashRegistrationCode(token)).
		WillReturnRows(registrationRows(tokens.HashRegistrationCode(token), "", time.Now().Add(-time.Minute)))
	request := httptest.NewRequest(http.MethodGet, "/register/3", nil)
	request.AddCookie(&http.Cookie{Name: "registration_token", Value: token})
	recorder := httptest.NewRecorder()
	(&Handler{service: NewService(db)}).BandPage(recorder, request)
	if recorder.Code != http.StatusGone {
		t.Fatalf("status = %d; want 410", recorder.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestClearRegistrationCookie(t *testing.T) {
	h := Handler{sessionCookieSecure: true}
	recorder := httptest.NewRecorder()
	h.clearRegistrationCookie(recorder)
	cookies := recorder.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies = %d; want 1", len(cookies))
	}
	cookie := cookies[0]
	if cookie.Name != "registration_token" || cookie.Path != "/register" || cookie.Value != "" || cookie.MaxAge != -1 {
		t.Fatal("registration cookie must be deleted at its original path")
	}
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode {
		t.Fatal("unexpected cookie security attributes")
	}
}
