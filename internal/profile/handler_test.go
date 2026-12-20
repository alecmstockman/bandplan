package profile

import (
	"bandplan/internal/auth"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestProfileHandlerMissingAuthContext(t *testing.T) {
	handler := Handler{}
	tests := []struct {
		method string
		path   string
		handle http.HandlerFunc
	}{
		{http.MethodGet, "/profile", handler.Page},
		{http.MethodGet, "/profile/edit", handler.Edit},
		{http.MethodPost, "/profile/update", handler.Update},
		{http.MethodGet, "/profile/email-verification-sent", handler.VerificationEmailSent},
		{http.MethodPost, "/profile/add", handler.AddPicture},
		{http.MethodGet, "/profile/user", handler.MemberPage},
		{http.MethodPost, "/profile/feedback", handler.Feedback},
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
