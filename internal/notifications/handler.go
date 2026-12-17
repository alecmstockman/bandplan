package notifications

import (
	requestlog "bandplan/internal/logging"
	"bytes"
	"html/template"
	"log/slog"
	"net/http"
)

type Handler struct {
	tmpl    *template.Template
	service *Service
}

func NewHandler(tmpl *template.Template, service *Service) *Handler {
	return &Handler{tmpl: tmpl, service: service}
}

func (h *Handler) render(w http.ResponseWriter, r *http.Request, name string, data any, errorMessage string) {
	var page bytes.Buffer
	if err := h.tmpl.ExecuteTemplate(&page, name, data); err != nil {
		slog.Error("unable to render notification page",
			"request_id", requestlog.GetRequestID(r.Context()),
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
