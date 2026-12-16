package bands

import (
	"bandplan/internal/auth"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandlersMissingAuthContext(t *testing.T) {
	handler := &Handler{}
	tests := []struct {
		method  string
		path    string
		handler http.HandlerFunc
	}{
		{http.MethodGet, "/bands", handler.BandsPage},
		{http.MethodGet, "/band?band-id=band-id", handler.Page},
		{http.MethodGet, "/band/edit?band-id=band-id", handler.Edit},
		{http.MethodPost, "/band/update", handler.Update},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			request := httptest.NewRequest(tt.method, tt.path, nil)
			recorder := httptest.NewRecorder()

			tt.handler(recorder, request)

			if recorder.Code != http.StatusInternalServerError {
				t.Errorf("status code = %d; want %d", recorder.Code, http.StatusInternalServerError)
			}
		})
	}
}

func TestPageMissingBandID(t *testing.T) {
	handler := &Handler{}
	tests := []struct {
		path    string
		handler http.HandlerFunc
	}{
		{"/band", handler.Page},
		{"/band/edit", handler.Edit},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, tt.path, nil)
			request = request.WithContext(auth.WithContext(request.Context(), auth.Context{}))
			recorder := httptest.NewRecorder()

			tt.handler(recorder, request)

			if recorder.Code != http.StatusBadRequest {
				t.Errorf("status code = %d; want %d", recorder.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestUpdateMissingBandID(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/band/update", strings.NewReader("band-name=Band&timezone=UTC"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request = request.WithContext(auth.WithContext(request.Context(), auth.Context{}))
	recorder := httptest.NewRecorder()

	(&Handler{}).Update(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status code = %d; want %d", recorder.Code, http.StatusBadRequest)
	}
}
