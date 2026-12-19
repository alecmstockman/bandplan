package home

import (
	"bandplan/internal/auth"
	requestlog "bandplan/internal/logging"
	"html/template"
	"log"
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

func (h *Handler) Page(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}
	user := authCtx.User
	band := authCtx.CurrentBand

	data, err := h.service.Page(r.Context(), user, band)
	if err != nil {
		slog.Error(
			"unable to get homepage data",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
		return
	}

	err = h.tmpl.ExecuteTemplate(w, "index.html", data)
	if err != nil {
		log.Println("   template err:", err)
		return
	}
}
