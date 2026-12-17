package events

import (
	"bandplan/internal/auth"
	requestlog "bandplan/internal/logging"
	"bandplan/src/database"
	"bandplan/src/models"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/gorilla/csrf"
)

func (h *Handler) HandlerEventNotes(w http.ResponseWriter, r *http.Request) {
	h.handlerEventNotes(w, r, false)
}

func (h *Handler) HandlerEventNotesEdit(w http.ResponseWriter, r *http.Request) {
	h.handlerEventNotes(w, r, true)
}

func (h *Handler) HandlerEventNotesUpdate(w http.ResponseWriter, r *http.Request) {
	h.handlerEventNotes(w, r, false)
}

func (h *Handler) handlerEventNotes(w http.ResponseWriter, r *http.Request, editing bool) {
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

	updating := r.Method == http.MethodPost
	if (editing || updating) && !authCtx.User.Permissions.EditEvents {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	eventID := strings.TrimSpace(r.URL.Query().Get("event-id"))
	if updating {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		if err := r.ParseForm(); err != nil {
			var sizeErr *http.MaxBytesError
			if errors.As(err, &sizeErr) {
				http.Error(w, "Event notes are too large", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "Invalid event notes", http.StatusBadRequest)
			return
		}
		eventID = strings.TrimSpace(r.PostForm.Get("event-id"))
	}
	if eventID == "" {
		http.Error(w, "Event ID is required", http.StatusBadRequest)
		return
	}

	event, err := database.EventsTableGetEventByEventIDAndBandID(eventID, authCtx.CurrentBand.BandID)
	if err != nil {
		h.eventNotesError(w, r, eventID, err)
		return
	}

	if updating {
		value := r.PostForm.Get("value")
		if err := database.EventsTableUpdateEventNotes(
			r.Context(), eventID, authCtx.CurrentBand.BandID, authCtx.User.UserID, value,
		); err != nil {
			h.eventNotesError(w, r, eventID, err)
			return
		}
		event.Notes = value
		pageURL := "/event/notes?event-id=" + url.QueryEscape(eventID)
		if r.Header.Get("HX-Request") != "true" {
			http.Redirect(w, r, pageURL, http.StatusSeeOther)
			return
		}
		w.Header().Set("HX-Replace-Url", pageURL)
	}

	data := models.EventNotesPageData{
		CSRFToken: csrf.Token(r),
		CanEdit:   authCtx.User.Permissions.EditEvents,
		Editing:   editing,
		Event:     event,
	}
	if err := h.tmpl.ExecuteTemplate(w, "event-notes.html", data); err != nil {
		h.eventNotesError(w, r, eventID, err)
	}
}

func (h *Handler) eventNotesError(w http.ResponseWriter, r *http.Request, eventID string, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	slog.Error("unable to load or update event notes",
		"request_id", requestlog.GetRequestID(r.Context()),
		"event_id", eventID, "path", r.URL.Path, "error", err)
	http.Error(w, "Unable to load or update event notes", http.StatusInternalServerError)
}
