package notifications

import (
	"bandplan/internal/auth"
	"html/template"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNotificationsHandlerMissingAuthContext(t *testing.T) {
	handler := Handler{}
	tests := []struct {
		method string
		path   string
		handle http.HandlerFunc
	}{
		{http.MethodPost, "/push/subscription", handler.PushSubscription},
		{http.MethodGet, "/notifications", handler.Page},
		{http.MethodPost, "/notification", handler.Open},
		{http.MethodPost, "/notifications/mark-read", handler.MarkAllRead},
		{http.MethodGet, "/settings/notifications", handler.SettingsPage},
		{http.MethodPost, "/settings/notifications", handler.Update},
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

func TestOpenRejectsMissingNotificationID(t *testing.T) {
	handler := NewHandler(nil, nil)
	request := httptest.NewRequest(http.MethodPost, "/notification", nil)
	request = request.WithContext(auth.WithContext(request.Context(), auth.Context{}))
	recorder := httptest.NewRecorder()

	handler.Open(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status code = %d; want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestRender(t *testing.T) {
	for _, name := range []string{"notifications.html", "notification-settings.html"} {
		t.Run(name, func(t *testing.T) {
			for _, fail := range []bool{false, true} {
				source := `Hello {{.Name}}`
				if fail {
					source = `partial page {{.Missing}}`
				}
				handler := NewHandler(template.Must(template.New(name).Parse(source)), NewService(nil, nil))
				recorder := httptest.NewRecorder()
				request := httptest.NewRequest(http.MethodGet, "/", nil)

				handler.render(recorder, request, name, struct{ Name string }{"BandPlan"}, "Unable to load page")

				wantCode := http.StatusOK
				wantBody := "Hello BandPlan"
				wantContentType := "text/html; charset=utf-8"
				if fail {
					wantCode = http.StatusInternalServerError
					wantBody = "Unable to load page\n"
					wantContentType = "text/plain; charset=utf-8"
				}
				if recorder.Code != wantCode {
					t.Errorf("fail=%v: status = %d; want %d", fail, recorder.Code, wantCode)
				}
				if got := recorder.Body.String(); got != wantBody {
					t.Errorf("fail=%v: body = %q; want %q", fail, got, wantBody)
				}
				if got := recorder.Header().Get("Content-Type"); got != wantContentType {
					t.Errorf("fail=%v: Content-Type = %q; want %q", fail, got, wantContentType)
				}
			}
		})
	}
}
