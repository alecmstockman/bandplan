package setlists

import (
	"bandplan/internal/auth"
	"bandplan/internal/models"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/gorilla/csrf"
)

func (h *Handler) BreakNotesEdit(w http.ResponseWriter, r *http.Request) {
	h.editItemText(w, r, true)
}

func (h *Handler) TransitionTextEdit(w http.ResponseWriter, r *http.Request) {
	h.editItemText(w, r, false)
}

func (h *Handler) editItemText(w http.ResponseWriter, r *http.Request, isBreak bool) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}
	if !authCtx.User.Permissions.EditSetlists {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	kind, field, label := "transition", r.FormValue("field"), "Notes"
	if isBreak {
		kind, field = "break", "notes"
	}
	if field != "notes" && field != "lyrics" {
		http.Error(w, "Invalid text field", http.StatusBadRequest)
		return
	}
	if field == "lyrics" {
		label = "Lyrics"
	}
	idKey := kind + "-id"
	id := strings.TrimSpace(r.FormValue(idKey))
	if id == "" {
		http.Error(w, "Missing item ID", http.StatusBadRequest)
		return
	}
	setlistID := strings.TrimSpace(r.FormValue("setlist-id"))
	params := url.Values{idKey: {id}}
	if setlistID != "" {
		params.Set("setlist-id", setlistID)
	}
	backURL := "/" + kind + "/" + field + "?" + params.Encode()

	var title, value string
	var updated bool
	if isBreak {
		item, loadErr := h.service.store.BreaksTableGetBreakByID(r.Context(), id, authCtx.CurrentBand.BandID)
		err = loadErr
		if err == nil {
			title, value = item.Title, item.Notes
			if r.Method == http.MethodPost {
				item.Notes = r.PostFormValue("value")
				item.UpdatedBy = authCtx.User.UserID
				updated, err = h.service.store.BreaksTableUpdateBreak(r.Context(), item)
			}
		}
	} else {
		item, loadErr := h.service.store.TransitionsTableGetTransitionByID(r.Context(), id, authCtx.CurrentBand.BandID, authCtx.User.UserID)
		err = loadErr
		if err == nil {
			title, value = item.Title, item.Notes
			if field == "lyrics" {
				value = item.Lyrics
			}
			if r.Method == http.MethodPost {
				if field == "lyrics" {
					item.Lyrics = r.PostFormValue("value")
				} else {
					item.Notes = r.PostFormValue("value")
				}
				updated, err = h.service.store.TransitionsTableUpdateTransition(r.Context(), item, authCtx.CurrentBand.BandID, authCtx.User.UserID)
			}
		}
	}
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error(
			"unable to load or update setlist item text",
			"kind", kind,
			"item_id", id,
			"error", err,
		)
		http.Error(w, "Unable to load or save text", http.StatusInternalServerError)
		return
	}
	if r.Method == http.MethodPost {
		if !updated {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, backURL, http.StatusSeeOther)
		return
	}

	data := struct {
		Title, Label, Value, BackURL, Action, IDKey, ID, Field, SetlistID, CSRFToken string
		User                                                                         models.User
	}{
		Title: title, Label: label, Value: value, BackURL: backURL,
		Action: r.URL.Path, IDKey: idKey, ID: id, Field: field,
		SetlistID: setlistID, CSRFToken: csrf.Token(r),
		User: authCtx.User,
	}
	if err := h.tmpl.ExecuteTemplate(w, "setlist-item-text-edit.html", data); err != nil {
		slog.Error(
			"unable to render setlist item text editor",
			"error", err,
		)
		http.Error(w, "Unable to load text editor", http.StatusInternalServerError)
	}
}
