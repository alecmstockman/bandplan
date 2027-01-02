package help

import (
	"errors"
	"html"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

func helpMux(t *testing.T) *http.ServeMux {
	t.Helper()
	tmpl := template.Must(template.New("").Parse(`
		{{define "profile_head"}}<head><title>Help</title></head>{{end}}
		{{define "svg_back"}}{{end}}
		{{define "svg_chevron_right"}}{{end}}
	`))
	tmpl, err := tmpl.ParseFiles("../../templates/profile/help.html")
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(tmpl)
	mux := http.NewServeMux()
	mux.Handle("GET /help", h)
	mux.Handle("GET /help/{feature}", h)
	return mux
}

func TestHelpHandlerMissingAuthContext(t *testing.T) {
	t.Run("GET /help", testHelpIndex)
	t.Run("GET /help/{feature}", testHelpTopics)
}

func testHelpIndex(t *testing.T) {
	w := httptest.NewRecorder()
	helpMux(t).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/help", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if got := w.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	body := w.Body.String()
	for _, topic := range helpTopics {
		if !strings.Contains(body, `href="/help/`+topic.Slug+`"`) {
			t.Errorf("missing link for %s", topic.Slug)
		}
	}
	if !strings.Contains(body, `href="/install"`) {
		t.Error("missing installation guide link")
	}
	if !strings.Contains(body, `href="/" aria-label="Back"`) {
		t.Error("missing default back link")
	}
}

func testHelpTopics(t *testing.T) {
	mux := helpMux(t)
	for _, topic := range helpTopics {
		t.Run(topic.Slug, func(t *testing.T) {
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/help/"+topic.Slug, nil))
			if w.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", w.Code)
			}
			body := html.UnescapeString(w.Body.String())
			for _, section := range topic.Sections {
				if !strings.Contains(body, section.Title) {
					t.Errorf("missing section %q", section.Title)
				}
				for _, paragraph := range strings.Split(section.Body, "\n") {
					if !strings.Contains(body, paragraph) {
						t.Errorf("missing content in section %q", section.Title)
					}
				}
			}
			if !strings.Contains(body, `href="`+topic.Feature+`"`) {
				t.Error("missing feature link")
			}
			if !strings.Contains(body, `href="/help" aria-label="Back to Help"`) {
				t.Error("missing help index link")
			}
		})
	}
}

func TestHelpUnknownTopic(t *testing.T) {
	w := httptest.NewRecorder()
	helpMux(t).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/help/unknown", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

func TestHelpReturnLinks(t *testing.T) {
	mux := helpMux(t)
	for _, returnTo := range []string{"/songs", "/event?event-id=123&return=calendar"} {
		t.Run(returnTo, func(t *testing.T) {
			query := "?" + url.Values{"return": {returnTo}}.Encode()
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/help"+query, nil))
			body := html.UnescapeString(w.Body.String())
			if !strings.Contains(body, `href="`+returnTo+`" aria-label="Back"`) {
				t.Error("missing return link")
			}
			if !hasReturnLink(body, "/help/songs", returnTo) {
				t.Error("topic link did not preserve return destination")
			}

			w = httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/help/songs"+query, nil))
			body = html.UnescapeString(w.Body.String())
			if !strings.Contains(body, `href="/help`+query+`" aria-label="Back to Help"`) {
				t.Error("help index link did not preserve return destination")
			}
		})
	}
}

func hasReturnLink(body, path, returnTo string) bool {
	for _, match := range regexp.MustCompile(`href="([^"]*)"`).FindAllStringSubmatch(body, -1) {
		link, err := url.Parse(html.UnescapeString(match[1]))
		if err == nil && link.Path == path && link.Query().Get("return") == returnTo {
			return true
		}
	}
	return false
}

func TestHelpRejectsUnsafeReturnLinks(t *testing.T) {
	mux := helpMux(t)
	for _, returnTo := range []string{
		"", "https://example.com", "//example.com", "songs",
		`/\example.com`, "/%2fexample.com", "/%5cexample.com", "/bad%zz",
	} {
		t.Run(returnTo, func(t *testing.T) {
			w := httptest.NewRecorder()
			target := "/help?" + url.Values{"return": {returnTo}}.Encode()
			mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, target, nil))
			body := w.Body.String()
			if !strings.Contains(body, `href="/" aria-label="Back"`) {
				t.Error("unsafe return destination was not replaced with default")
			}
			if strings.Contains(body, "?return=") {
				t.Error("unsafe return destination was preserved in topic links")
			}
		})
	}
}

func TestHelpRenderError(t *testing.T) {
	tmpl := template.Must(template.New("help.html").Funcs(template.FuncMap{
		"fail": func() (string, error) { return "", errors.New("render failed") },
	}).Parse(`partial output{{fail}}`))
	w := httptest.NewRecorder()
	NewHandler(tmpl).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/help", nil))

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", w.Code)
	}
	if got := w.Body.String(); got != "Unable to load help\n" {
		t.Errorf("body = %q, want error without partial output", got)
	}
}
