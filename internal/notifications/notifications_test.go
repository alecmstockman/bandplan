package notifications

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandlerMissingAuthContext(t *testing.T) {
	handler := NewHandler(nil, NewService(nil))
	for _, tt := range []struct {
		name   string
		method string
		handle http.HandlerFunc
	}{
		{name: "page", method: http.MethodGet, handle: handler.SettingsPage},
		{name: "update", method: http.MethodPost, handle: handler.Update},
	} {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(tt.method, "/settings/notifications", nil)
			recorder := httptest.NewRecorder()

			tt.handle(recorder, request)

			if recorder.Code != http.StatusInternalServerError {
				t.Errorf("status code = %d; want %d", recorder.Code, http.StatusInternalServerError)
			}
		})
	}
}
