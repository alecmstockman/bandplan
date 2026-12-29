package middleware

import (
	"net/http"
	"strings"
)

// observeBandPage tracks successful authenticated HTML document navigations.
// Background HTMX requests, API calls, prefetches and redirects are not visits.
func observeBandPage(w http.ResponseWriter, r *http.Request, next http.Handler, capture func()) {
	if r.Method != http.MethodGet ||
		r.Header.Get("HX-Request") == "true" ||
		!strings.Contains(r.Header.Get("Accept"), "text/html") ||
		(r.Header.Get("Sec-Fetch-Dest") != "" && r.Header.Get("Sec-Fetch-Dest") != "document") ||
		strings.Contains(r.Header.Get("Sec-Purpose"), "prefetch") ||
		strings.Contains(r.Header.Get("Purpose"), "prefetch") {
		next.ServeHTTP(w, r)
		return
	}
	observed := &bandPageResponse{ResponseWriter: w}
	next.ServeHTTP(observed, r)
	if observed.status >= 200 && observed.status < 300 && observed.wroteBody &&
		strings.HasPrefix(strings.ToLower(observed.contentType), "text/html") {
		capture()
	}
}

type bandPageResponse struct {
	http.ResponseWriter
	status      int
	contentType string
	wroteBody   bool
}

func (w *bandPageResponse) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *bandPageResponse) WriteHeader(status int) {
	if w.status == 0 && status >= 200 {
		w.status = status
		w.contentType = w.Header().Get("Content-Type")
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *bandPageResponse) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
		w.contentType = w.Header().Get("Content-Type")
	}
	if w.contentType == "" && len(b) > 0 {
		w.contentType = http.DetectContentType(b)
	}
	n, err := w.ResponseWriter.Write(b)
	if n > 0 && err == nil {
		w.wroteBody = true
	}
	return n, err
}
