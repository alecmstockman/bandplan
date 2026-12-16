package handlers

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestHandlerBandEmailVerificationRejectsInvalidToken(t *testing.T) {
	form := url.Values{"token": {"invalid"}}
	request := httptest.NewRequest(http.MethodPost, "/band/email/verification", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	Handler{}.HandlerBandEmailVerification(recorder, request)

	response := recorder.Result()
	defer response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Errorf("status code = %d; want %d", response.StatusCode, http.StatusBadRequest)
	}
}
