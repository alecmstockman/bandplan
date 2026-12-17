package bands

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestEmailVerificationRejectsInvalidToken(t *testing.T) {
	form := url.Values{"token": {"invalid"}}
	request := httptest.NewRequest(http.MethodPost, "/band/email/verification", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	handler := Handler{}
	handler.EmailVerification(recorder, request)

	response := recorder.Result()
	defer response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Errorf("status code = %d; want %d", response.StatusCode, http.StatusBadRequest)
	}
}
