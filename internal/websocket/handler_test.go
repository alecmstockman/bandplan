package websocket

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWebsocketHandlerMissingAuthContext(t *testing.T) {
	handler := Handler{}
	tests := []struct {
		method string
		path   string
		handle http.HandlerFunc
	}{
		{http.MethodGet, "/ws/chat", handler.Chat},
		{http.MethodGet, "/ws/notifications", handler.Notifications},
	}

	for _, test := range tests {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, nil)
			recorder := httptest.NewRecorder()

			test.handle(recorder, request)

			if recorder.Code != http.StatusUnauthorized {
				t.Errorf("status code = %d; want %d", recorder.Code, http.StatusUnauthorized)
			}
		})
	}
}
