package health

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheck(t *testing.T) {
	handler := &Handler{}
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		t.Run(method, func(t *testing.T) {
			w := httptest.NewRecorder()
			handler.Check(w, httptest.NewRequest(method, "/health", nil))
			wantStatus, wantBody := http.StatusOK, "ok"
			if method != http.MethodGet {
				wantStatus, wantBody = http.StatusMethodNotAllowed, "Method not allowed\n"
			}
			if w.Code != wantStatus {
				t.Errorf("status = %d, want %d", w.Code, wantStatus)
			}
			if got := w.Body.String(); got != wantBody {
				t.Errorf("body = %q, want %q", got, wantBody)
			}
		})
	}
}
