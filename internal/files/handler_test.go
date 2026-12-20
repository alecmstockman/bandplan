package files

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFilesHandlerMissingAuthContext(t *testing.T) {
	handler := Handler{}
	tests := []struct {
		method string
		path   string
		handle http.HandlerFunc
	}{
		{http.MethodGet, "/files", handler.List},
		{http.MethodGet, "/files/view", handler.Page},
		{http.MethodPost, "/files/upload", handler.Upload},
		{http.MethodPost, "/files/delete", handler.Delete},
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
