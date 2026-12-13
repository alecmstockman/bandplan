package pages

import (
	"bytes"
	"html/template"
	"log/slog"
	"net/http"
)

type Handler struct {
	tmpl *template.Template
}

func NewHandler(tmpl *template.Template) *Handler {
	return &Handler{tmpl: tmpl}
}

func (h *Handler) Terms(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, "terms.html", "Unable to load page")
}

func (h *Handler) Privacy(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, "privacy.html", "Unable to load privacy page")
}

func (h *Handler) Install(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, "webapp-instructions.html", "Unable to load page")
}

func (h *Handler) render(w http.ResponseWriter, r *http.Request, name, errorMessage string) {
	var page bytes.Buffer
	if err := h.tmpl.ExecuteTemplate(&page, name, nil); err != nil {
		slog.Error("unable to render public page",
			"path", r.URL.Path,
			"template", name,
			"error", err,
		)
		http.Error(w, errorMessage, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(page.Bytes())
}
