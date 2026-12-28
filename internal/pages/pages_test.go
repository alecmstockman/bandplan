package pages

import (
	"errors"
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func pagesMux(tmpl *template.Template) *http.ServeMux {
	h := NewHandler(tmpl)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /terms", h.Terms)
	mux.HandleFunc("GET /privacy", h.Privacy)
	mux.HandleFunc("GET /install", h.Install)
	return mux
}

func TestPages(t *testing.T) {
	tmpl := template.Must(template.New("").Parse(`
		{{define "legal-footer"}}{{end}}
	`))
	tmpl = template.Must(tmpl.ParseFiles(
		"../../templates/partials/head.html",
		"../../templates/auth/terms.html",
		"../../templates/auth/privacy.html",
		"../../templates/auth/webapp-instructions.html",
	))
	mux := pagesMux(tmpl)

	for _, path := range []string{"/terms", "/privacy", "/install"} {
		t.Run(path, func(t *testing.T) {
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
			if w.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200; body = %q", w.Code, w.Body.String())
			}
			if got := w.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
				t.Errorf("Content-Type = %q", got)
			}
			if !strings.Contains(strings.ToLower(w.Body.String()), "<!doctype html>") {
				t.Error("missing rendered HTML document")
			}

			w = httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(http.MethodPost, path, nil))
			if w.Code != http.StatusMethodNotAllowed {
				t.Errorf("POST status = %d, want 405", w.Code)
			}
		})
	}
}

func TestPagesRenderError(t *testing.T) {
	for _, failDuringRender := range []bool{false, true} {
		name := "missing template"
		tmpl := template.New("")
		if failDuringRender {
			name = "partial render"
			tmpl = template.Must(tmpl.Funcs(template.FuncMap{
				"fail": func() (string, error) { return "", errors.New("render failed") },
			}).Parse(`
				{{define "terms.html"}}partial output{{fail}}{{end}}
				{{define "privacy.html"}}partial output{{fail}}{{end}}
				{{define "webapp-instructions.html"}}partial output{{fail}}{{end}}
			`))
		}
		t.Run(name, func(t *testing.T) {
			mux := pagesMux(tmpl)
			for _, tc := range []struct {
				path string
				body string
			}{
				{"/terms", "Unable to load page\n"},
				{"/privacy", "Unable to load privacy page\n"},
				{"/install", "Unable to load page\n"},
			} {
				t.Run(tc.path, func(t *testing.T) {
					w := httptest.NewRecorder()
					mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
					if w.Code != http.StatusInternalServerError {
						t.Fatalf("status = %d, want 500", w.Code)
					}
					if got := w.Body.String(); got != tc.body {
						t.Errorf("body = %q, want %q", got, tc.body)
					}
				})
			}
		})
	}
}
