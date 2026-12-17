package checklists

import (
	"bandplan/internal/auth"
	"bandplan/src/database"
	"bandplan/src/helpers"
	"bandplan/src/models"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gorilla/csrf"
)

func (h *Handler) ItemAdd(w http.ResponseWriter, r *http.Request) {
	auth, err := auth.FromContext(r.Context())
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	checklistID := strings.TrimSpace(r.FormValue("checklist-id"))
	name := strings.TrimSpace(r.FormValue("checklist-item-name"))
	if checklistID == "" || name == "" {
		http.Error(w, "Checklist and item name are required", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(name) > 120 {
		http.Error(w, "Checklist item name is too long", http.StatusBadRequest)
		return
	}

	checklist, err := database.ChecklistListsTableGetChecklistByID(
		checklistID,
		auth.User.UserID,
		auth.CurrentBand.BandID,
	)
	if errors.Is(err, database.ErrChecklistNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load checklist", http.StatusInternalServerError)
		return
	}

	if checklist.BandID != nil && !auth.User.Permissions.CreateTodos {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	dueDate, dueTime, dueTimezone, err := helpers.ParseOptionalDueFields(
		strings.TrimSpace(r.FormValue("checklist-item-due-date")),
		strings.TrimSpace(r.FormValue("checklist-item-due-time")),
		strings.TrimSpace(r.FormValue("checklist-item-due-timezone")),
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	item := models.ChecklistItem{
		ChecklistID: checklistID,
		Name:        name,
		Body:        strings.TrimSpace(r.FormValue("checklist-item-description")),
		SongID:      optionalChecklistValue(r, "checklist-item-song"),
		SetlistID:   optionalChecklistValue(r, "checklist-item-setlist"),
		EventID:     optionalChecklistValue(r, "checklist-item-event"),
		AssignedTo:  optionalChecklistValue(r, "checklist-item-assigned-to"),
		DueDate:     dueDate,
		DueTime:     dueTime,
		DueTimezone: dueTimezone,
		CreatedBy:   auth.User.UserID,
		UpdatedBy:   auth.User.UserID,
	}
	if checklist.UserID != nil {
		item.AssignedTo = nil
	}

	err = database.ChecklistItemsTableCreateItem(
		item,
		auth.User.UserID,
		auth.CurrentBand.BandID,
	)
	if errors.Is(err, database.ErrInvalidChecklistItemReferences) {
		http.Error(w, "Invalid checklist item selection", http.StatusBadRequest)
		return
	}
	if err != nil {
		slog.Error(
			"unable to create checklist item",
			"error", err,
		)
		http.Error(w, "Unable to create checklist item", http.StatusInternalServerError)
		return
	}

	http.Redirect(
		w,
		r,
		checklistDetailURL(r, checklistID),
		http.StatusSeeOther,
	)
}

func (h *Handler) ItemEdit(w http.ResponseWriter, r *http.Request) {
	auth, err := auth.FromContext(r.Context())
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	checklistID := strings.TrimSpace(r.FormValue("checklist-id"))
	itemID := strings.TrimSpace(r.FormValue("checklist-item-id"))
	if checklistID == "" || itemID == "" {
		http.Error(w, "Checklist and item are required", http.StatusBadRequest)
		return
	}

	item, err := database.ChecklistItemsTableGetItemByID(
		itemID,
		checklistID,
		auth.User.UserID,
		auth.CurrentBand.BandID,
	)
	if errors.Is(err, database.ErrChecklistItemNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load checklist item", http.StatusInternalServerError)
		return
	}

	checklist, err := database.ChecklistListsTableGetChecklistByID(
		checklistID,
		auth.User.UserID,
		auth.CurrentBand.BandID,
	)
	if errors.Is(err, database.ErrChecklistNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load checklist", http.StatusInternalServerError)
		return
	}

	if checklist.BandID != nil && !auth.User.Permissions.EditTodos {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	data, err := loadChecklistItemPageData(
		r,
		auth.User,
		auth.CurrentBand,
		item,
		checklist.UserID != nil,
		checklist.IsTemplate,
	)
	if err != nil {
		http.Error(w, "Unable to load checklist item", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "checklist_item_edit", data); err != nil {
		slog.Error(
			"unable to render checklist item edit",
			"error", err,
		)
	}
}

func (h *Handler) ItemUpdate(w http.ResponseWriter, r *http.Request) {
	auth, err := auth.FromContext(r.Context())
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	checklistID := strings.TrimSpace(r.FormValue("checklist-id"))
	itemID := strings.TrimSpace(r.FormValue("checklist-item-id"))
	name := strings.TrimSpace(r.FormValue("checklist-item-name"))
	if checklistID == "" || itemID == "" || name == "" {
		http.Error(w, "Checklist, item, and name are required", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(name) > 120 {
		http.Error(w, "Checklist item name is too long", http.StatusBadRequest)
		return
	}

	checklist, err := database.ChecklistListsTableGetChecklistByID(
		checklistID,
		auth.User.UserID,
		auth.CurrentBand.BandID,
	)
	if errors.Is(err, database.ErrChecklistNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load checklist", http.StatusInternalServerError)
		return
	}

	if checklist.BandID != nil && !auth.User.Permissions.EditTodos {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	var completion *bool
	switch r.PostForm.Get("checklist-item-status") {
	case "":
	case "true":
		value := true
		completion = &value
	case "false":
		value := false
		completion = &value
	default:
		http.Error(w, "Invalid checklist item status", http.StatusBadRequest)
		return
	}
	if checklist.IsTemplate && completion != nil {
		http.Error(w, "Template items cannot be checked off", http.StatusBadRequest)
		return
	}

	dueDate, dueTime, dueTimezone, err := helpers.ParseOptionalDueFields(
		strings.TrimSpace(r.FormValue("checklist-item-due-date")),
		strings.TrimSpace(r.FormValue("checklist-item-due-time")),
		strings.TrimSpace(r.FormValue("checklist-item-due-timezone")),
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	item := models.ChecklistItem{
		ItemID:      itemID,
		ChecklistID: checklistID,
		Name:        name,
		Body:        strings.TrimSpace(r.FormValue("checklist-item-description")),
		SongID:      optionalChecklistValue(r, "checklist-item-song"),
		SetlistID:   optionalChecklistValue(r, "checklist-item-setlist"),
		EventID:     optionalChecklistValue(r, "checklist-item-event"),
		AssignedTo:  optionalChecklistValue(r, "checklist-item-assigned-to"),
		DueDate:     dueDate,
		DueTime:     dueTime,
		DueTimezone: dueTimezone,
		UpdatedBy:   auth.User.UserID,
	}
	if checklist.UserID != nil {
		item.AssignedTo = nil
	}

	updated, err := database.ChecklistItemsTableUpdateItem(
		item,
		auth.User.UserID,
		auth.CurrentBand.BandID,
		completion,
	)
	if errors.Is(err, database.ErrChecklistItemNotFound) {
		http.NotFound(w, r)
		return
	}
	if errors.Is(err, database.ErrInvalidChecklistItemReferences) {
		http.Error(w, "Invalid checklist item selection", http.StatusBadRequest)
		return
	}
	if err != nil {
		slog.Error(
			"unable to update checklist item",
			"error", err,
		)
		http.Error(w, "Unable to update checklist item", http.StatusInternalServerError)
		return
	}

	data, err := loadChecklistItemPageData(
		r,
		auth.User,
		auth.CurrentBand,
		updated,
		checklist.UserID != nil,
		checklist.IsTemplate,
	)
	if err != nil {
		http.Error(w, "Unable to load updated checklist item", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "checklist_item_update", data); err != nil {
		slog.Error(
			"unable to render updated checklist item",
			"error", err,
		)
	}
}

func (h *Handler) ItemComplete(w http.ResponseWriter, r *http.Request) {
	h.ItemCompletion(w, r, true)
}

func (h *Handler) ItemReopen(w http.ResponseWriter, r *http.Request) {
	h.ItemCompletion(w, r, false)
}

func (h *Handler) ItemCompletion(w http.ResponseWriter, r *http.Request, complete bool) {
	auth, err := auth.FromContext(r.Context())
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	itemID := strings.TrimSpace(r.URL.Query().Get("item-id"))
	checklistID := strings.TrimSpace(r.URL.Query().Get("checklist-id"))
	if itemID == "" || checklistID == "" {
		http.Error(w, "Checklist and item are required", http.StatusBadRequest)
		return
	}

	checklist, err := database.ChecklistListsTableGetChecklistByID(checklistID, auth.User.UserID, auth.CurrentBand.BandID)
	if errors.Is(err, database.ErrChecklistNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load checklist", http.StatusInternalServerError)
		return
	}
	if checklist.BandID != nil && !auth.User.Permissions.EditTodos {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	if checklist.IsTemplate {
		http.Error(w, "Template items cannot be checked off", http.StatusBadRequest)
		return
	}

	err = database.ChecklistItemsTableSetCompletion(
		itemID,
		checklistID,
		auth.User.UserID,
		auth.CurrentBand.BandID,
		complete,
	)
	if errors.Is(err, database.ErrChecklistItemNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to update checklist item", http.StatusInternalServerError)
		return
	}

	http.Redirect(
		w,
		r,
		checklistDetailURL(r, checklistID),
		http.StatusSeeOther,
	)
}

func loadChecklistItemPageData(
	r *http.Request,
	user models.User,
	band models.Band,
	item models.ChecklistItem,
	isPersonalChecklist bool,
	isTemplateChecklist bool,
) (models.ChecklistItemPage, error) {
	songs, setlists, events, members, err := loadChecklistOptions(user, band)
	if err != nil {
		return models.ChecklistItemPage{}, err
	}
	return models.ChecklistItemPage{
		CSRFToken:           csrf.Token(r),
		BackURL:             checklistBackURL(r),
		RelatedReturnURL:    checklistDetailURL(r, item.ChecklistID),
		User:                user,
		Band:                band,
		Item:                item,
		IsPersonalChecklist: isPersonalChecklist,
		IsTemplateChecklist: isTemplateChecklist,
		Songs:               songs,
		Setlists:            setlists,
		Events:              events,
		Members:             members,
	}, nil
}
