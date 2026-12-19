package goals

import (
	"bandplan/internal/auth"
	requestlog "bandplan/internal/logging"
	"html/template"
	"log/slog"
	"net/http"

	"github.com/gorilla/csrf"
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
		slog.Error("unable to load notifications",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		return
	}

	if err := h.tmpl.ExecuteTemplate(w, "goals.html", data); err != nil {
		slog.Error("unable to render goals page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load goals page", http.StatusInternalServerError)
	}
}

func (h *Handler) CreatePage(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	data, err := h.service.CreatePage(r.Context(), authCtx.User, authCtx.CurrentBand)
	if err != nil {
		slog.Error("unable to load notifications",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		return
	}
	data.CSRFToken = csrf.Token(r)

	if err := h.tmpl.ExecuteTemplate(w, "goals-create.html", data); err != nil {
		slog.Error("unable to execute goals-create.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to load goals list creation page", http.StatusInternalServerError)
	}
}

func (h *Handler) Add(w http.ResponseWriter, r *http.Request) {
	if _, err := auth.FromContext(r.Context()); err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}
}
