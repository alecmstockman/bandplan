package notifications

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRender(t *testing.T) {
	for _, name := range []string{"notifications.html", "notification-settings.html"} {
		t.Run(name, func(t *testing.T) {
			for _, fail := range []bool{false, true} {
				source := `Hello {{.Name}}`
				if fail {
					source = `partial page {{.Missing}}`
				}
				handler := NewHandler(template.Must(template.New(name).Parse(source)))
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
