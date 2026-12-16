package handlers

import (
	"bandplan/internal/auth"
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandlerBandImageAddRejectsOtherMethods(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/band/image/add", nil)
	recorder := httptest.NewRecorder()

	handler := Handler{}
	handler.HandlerBandImageAdd(recorder, request)

	response := recorder.Result()
	defer response.Body.Close()

	if response.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("status code = %d; want %d", response.StatusCode, http.StatusMethodNotAllowed)
	}
}

func TestHandlerBandImageAddMissingAuthContext(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/band/image/add", nil)
	recorder := httptest.NewRecorder()

	handler := Handler{}
	handler.HandlerBandImageAdd(recorder, request)

	response := recorder.Result()
	defer response.Body.Close()

	if response.StatusCode != http.StatusInternalServerError {
		t.Errorf("status code = %d; want %d", response.StatusCode, http.StatusInternalServerError)
	}
}

func TestHandlerBandImageAddMissingBandID(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	request := httptest.NewRequest(http.MethodPost, "/band/image/add", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request = request.WithContext(auth.WithContext(request.Context(), AuthContext{}))
	recorder := httptest.NewRecorder()

	handler := Handler{}
	handler.HandlerBandImageAdd(recorder, request)

	response := recorder.Result()
	defer response.Body.Close()

	if response.StatusCode != http.StatusBadRequest {
		t.Errorf("status code = %d; want %d", response.StatusCode, http.StatusBadRequest)
	}
}
