package calendar

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCalendarHandlerMissingAuthContext(t *testing.T) {
	handler := Handler{}
	tests := []struct {
		method string
		path   string
		handle http.HandlerFunc
	}{
		{http.MethodGet, "/calendar", handler.Page},
		{http.MethodGet, "/calendar/subscribe", handler.Subscribe},
		{http.MethodGet, "/calendar/events", handler.Events},
		{http.MethodPost, "/api/calendar/feeds", handler.Feeds},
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
