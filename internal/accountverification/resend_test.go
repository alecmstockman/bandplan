package accountverification

import (
	"bandplan/internal/tokens"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestResendReportsDeliveryFailure(t *testing.T) {
	// Missing email configuration exercises the send failure without a network call.
	t.Setenv("APP_BASE_URL", "")
	token := strings.Repeat("a", 64)
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery(`SELECT evt.user_id, evt.email`).
		WithArgs(tokens.HashRegistrationCode(token)).
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "email"}).AddRow("user-1", "user@example.com"))
	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO email_verification_tokens`).
		WithArgs("user-1", "user@example.com", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectRollback()

	form := url.Values{"token": {token}}
	req := httptest.NewRequest(http.MethodPost, "/email/verification/resend", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	NewHandler(nil, NewService(NewStore(db))).Resend(response, req)

	if response.Code != http.StatusServiceUnavailable || !strings.Contains(response.Body.String(), "Please try again") {
		t.Fatalf("response = %d %q; want 503 with retry message", response.Code, response.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestResendKeepsGenericResponseForUnknownEmail(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectQuery(`FROM users u WHERE LOWER\(email\) = \$1`).
		WithArgs("unknown@example.com").
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	form := url.Values{"email": {"unknown@example.com"}}
	req := httptest.NewRequest(http.MethodPost, "/email/verification/resend", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	NewHandler(nil, NewService(NewStore(db))).Resend(response, req)

	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "If an unverified account exists") {
		t.Fatalf("response = %d %q; want generic confirmation", response.Code, response.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
