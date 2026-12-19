package promotion

import (
	"bandplan/internal/auth"
	requestlog "bandplan/internal/logging"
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

func (h *Handler) Page(w http.ResponseWriter, r *http.Request) {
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

	data, err := h.service.Page(r.Context(), authCtx.User, authCtx.CurrentBand)
	if err != nil {
		slog.Error(
			"unable to load notifications",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		return
	}

	if err := h.tmpl.ExecuteTemplate(w, "promotion.html", data); err != nil {
		slog.Error(
			"unable to render promotion page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load promotion page", http.StatusInternalServerError)
	}
}
