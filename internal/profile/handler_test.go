package profile

import (
	"bandplan/internal/auth"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestFeedbackMissingAuthContext(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/profile/feedback", nil)
	recorder := httptest.NewRecorder()

	handler := Handler{}
	handler.Feedback(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status code = %d; want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestFeedbackRejectsInvalidLength(t *testing.T) {
	for _, tt := range []struct {
		name     string
		feedback string
	}{
		{"blank feedback", "   "},
		{"long feedback", strings.Repeat("a", 4001)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			form := url.Values{"feedback": {tt.feedback}}
			request := httptest.NewRequest(http.MethodPost, "/profile/feedback", strings.NewReader(form.Encode()))
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			request = request.WithContext(auth.WithContext(request.Context(), auth.Context{}))
			recorder := httptest.NewRecorder()

			handler := Handler{}
			handler.Feedback(recorder, request)

			if recorder.Code != http.StatusBadRequest {
				t.Errorf("status code = %d; want %d", recorder.Code, http.StatusBadRequest)
			}
		})
	}
}
