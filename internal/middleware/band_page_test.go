package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestObserveBandPage(t *testing.T) {
	for _, tc := range []struct {
		name, method, accept, hx, dest, purpose, contentType string
		status                                               int
		want                                                 bool
	}{
		{"HTML navigation", "GET", "text/html", "", "document", "", "text/html", 200, true},
		{"implicit HTML", "GET", "text/html", "", "", "", "", 200, true},
		{"HTMX polling", "GET", "text/html", "true", "", "", "text/html", 200, false},
		{"API", "GET", "application/json", "", "", "", "application/json", 200, false},
		{"image", "GET", "text/html", "", "image", "", "text/html", 200, false},
		{"prefetch", "GET", "text/html", "", "document", "prefetch", "text/html", 200, false},
		{"post", "POST", "text/html", "", "document", "", "text/html", 200, false},
		{"redirect", "GET", "text/html", "", "document", "", "text/html", 303, false},
		{"error", "GET", "text/html", "", "document", "", "text/html", 500, false},
		{"download", "GET", "text/html", "", "document", "", "application/pdf", 200, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, "/home", nil)
			r.Header.Set("Accept", tc.accept)
			r.Header.Set("HX-Request", tc.hx)
			r.Header.Set("Sec-Fetch-Dest", tc.dest)
			r.Header.Set("Sec-Purpose", tc.purpose)
			w := httptest.NewRecorder()
			captured := 0
			observeBandPage(w, r, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if tc.contentType != "" {
					w.Header().Set("Content-Type", tc.contentType)
				}
				if tc.status != 200 {
					w.WriteHeader(tc.status)
				}
				_, _ = w.Write([]byte("<html>BandPlan</html>"))
			}), func() { captured++ })
			if (captured == 1) != tc.want || captured > 1 {
				t.Fatalf("captured %d times, want capture=%v", captured, tc.want)
			}
			if w.Code != tc.status {
				t.Fatalf("status = %d, want %d", w.Code, tc.status)
			}
		})
	}
}
