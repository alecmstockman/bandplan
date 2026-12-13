package handlers

import (
	"bandplan/src/database"
	"bandplan/src/models"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"
)

func readEventChecklistTemplates(r *http.Request) []models.EventChecklistTemplate {
	attachments := []models.EventChecklistTemplate{}
	names := r.PostForm["event-checklist-name"]
	for i, id := range r.PostForm["event-checklist-template"] {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		attachment := models.EventChecklistTemplate{TemplateID: id}
		if i < len(names) {
			attachment.Name = strings.TrimSpace(names[i])
		}
		attachments = append(attachments, attachment)
	}
	return attachments
}

func (h Handler) HandlerEventChecklistAdd(w http.ResponseWriter, r *http.Request) {
	h.handleEventChecklistAction(w, r, "add")
}

func (h Handler) HandlerEventChecklistDelete(w http.ResponseWriter, r *http.Request) {
	h.handleEventChecklistAction(w, r, "delete")
}

func (h Handler) HandlerEventChecklistTemplateRemove(w http.ResponseWriter, r *http.Request) {
	h.handleEventChecklistAction(w, r, "remove-template")
}

func (h Handler) handleEventChecklistAction(w http.ResponseWriter, r *http.Request, action string) {
	auth, err := HelperGetAuthContext(r)
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}
	permissions := auth.User.Permissions
	if !permissions.EditEvents ||
		(action == "add" && !permissions.CreateTodos) ||
		(action == "delete" && !permissions.DeleteTodos) ||
		(action == "remove-template" && !permissions.EditTodos) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32*1024)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}
	eventID := strings.TrimSpace(r.PostForm.Get("event-id"))
	if eventID == "" {
		http.Error(w, "Event ID is required", http.StatusBadRequest)
		return
	}
	scope := models.EventRecurrenceUpdate(r.PostForm.Get("scope"))
	if scope == "" {
		scope = models.EventRecurrenceUpdateThis
	}
	if scope != models.EventRecurrenceUpdateThis && scope != models.EventRecurrenceUpdateFuture && scope != models.EventRecurrenceUpdateAll {
		http.Error(w, "Invalid recurrence scope", http.StatusBadRequest)
		return
	}
	switch action {
	case "add":
		attachment := models.EventChecklistTemplate{
			TemplateID: strings.TrimSpace(r.PostForm.Get("template-id")),
			Name:       strings.TrimSpace(r.PostForm.Get("checklist-name")),
		}
		if attachment.TemplateID == "" || utf8.RuneCountInString(attachment.Name) > 120 {
			http.Error(w, "Choose a template and a name of at most 120 characters", http.StatusBadRequest)
			return
		}
		err = database.EventChecklistsAdd(r.Context(), eventID, auth.CurrentBand.BandID, auth.User.UserID, attachment, scope)
	case "delete":
		err = database.EventChecklistDelete(r.Context(), eventID, strings.TrimSpace(r.PostForm.Get("checklist-id")), auth.CurrentBand.BandID)
	case "remove-template":
		err = database.EventSeriesChecklistTemplateRemove(r.Context(), eventID,
			strings.TrimSpace(r.PostForm.Get("attachment-id")), auth.CurrentBand.BandID, scope)
	}
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if errors.Is(err, database.ErrInvalidEventChecklist) {
		http.Error(w, "Invalid band template, name, or recurrence scope", http.StatusBadRequest)
		return
	}
	if errors.Is(err, database.ErrEventChecklistForbidden) {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	if err != nil {
		slog.Error("unable to update event checklists", "event_id", eventID, "action", action, "error", err)
		http.Error(w, "Unable to update event checklists", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/event?event-id="+url.QueryEscape(eventID)+"#event-checklists", http.StatusSeeOther)
}
