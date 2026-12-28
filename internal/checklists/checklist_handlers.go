package checklists

import (
	"bandplan/internal/auth"
	"bandplan/internal/database"
	"bandplan/internal/helpers"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"bandplan/internal/pages"
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/gorilla/csrf"
)

func (h *Handler) ChecklistsPage(w http.ResponseWriter, r *http.Request) {
	log.Print("- HandlerChecklistsPage")

	auth, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	user := auth.User
	band := auth.CurrentBand

	notifications, err := database.NotifTableGetNotificationsByUserID(r.Context(), h.service.store.db, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load notifications",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		return
	}

	checklists, err := h.service.store.ChecklistListsTableGetChecklists(r.Context(), band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load checklists",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load checklists", http.StatusInternalServerError)
		return
	}

	view := r.URL.Query().Get("view")
	if view != "templates" && view != "completed" {
		view = "active"
	}
	filtered := make([]models.Checklist, 0, len(checklists))
	for _, checklist := range checklists {
		if (view == "templates" && checklist.IsTemplate) ||
			(view == "active" && !checklist.IsTemplate && !checklist.IsComplete) ||
			(view == "completed" && !checklist.IsTemplate && checklist.IsComplete) {
			filtered = append(filtered, checklist)
		}
	}
	data := models.ChecklistsPageData{
		View:          view,
		CSRFToken:     csrf.Token(r),
		User:          user,
		Band:          band,
		Checklists:    filtered,
		Notifications: notifications,
	}

	err = h.tmpl.ExecuteTemplate(w, "checklists.html", data)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {

	auth, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	user := auth.User
	band := auth.CurrentBand

	notifications, err := database.NotifTableGetNotificationsByUserID(r.Context(), h.service.store.db, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load notifications",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		return
	}

	songs, err := database.SongsTableGetSongNameAndID(r.Context(), h.service.store.db, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to get song names and IDs",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
	}

	setlists, err := database.SetlistsTableGetSetlistNamesAndIDs(r.Context(), h.service.store.db, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to get setlist names and IDs",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
	}

	events, err := database.EventsTableGetEventNameAndID(r.Context(), h.service.store.db, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to get event names and IDs",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
	}

	members, err := database.BandMembersGetMemberNameAndID(r.Context(), h.service.store.db, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to get band member names and IDs",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
	}

	checklist := models.Checklist{IsTemplate: r.URL.Query().Get("template") == "true"}
	sourceTemplateID := strings.TrimSpace(r.URL.Query().Get("source-template-id"))
	if sourceTemplateID != "" {
		source, err := h.service.store.ChecklistListsTableGetChecklistByID(r.Context(), sourceTemplateID, band.BandID, user.UserID)
		if errors.Is(err, ErrChecklistNotFound) || (err == nil && !source.IsTemplate) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, "Unable to load template", http.StatusInternalServerError)
			return
		}
		items, err := h.service.store.ChecklistItemsTableGetItems(r.Context(), sourceTemplateID)
		if err != nil {
			http.Error(w, "Unable to load template items", http.StatusInternalServerError)
			return
		}
		checklist = models.Checklist{
			Name: source.Name, Description: source.Description,
			UserID: source.UserID, BandID: source.BandID, Items: items,
		}
		if checklist.BandID != nil && !user.Permissions.CreateTodos {
			checklist.BandID = nil
			checklist.UserID = &user.UserID
		}
	}
	data := models.ChecklistCreatePageData{
		SourceTemplateID: sourceTemplateID,
		CSRFToken:        csrf.Token(r),
		User:             user,
		Band:             band,
		Checklist:        checklist,
		Songs:            songs,
		Setlists:         setlists,
		Events:           events,
		Members:          members,
		Notifications:    notifications,
	}

	err = h.tmpl.ExecuteTemplate(w, "checklist-create.html", data)
	if err != nil {
		slog.Error(
			"unable to execute checklist-create.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to load checklist creation page", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) Add(w http.ResponseWriter, r *http.Request) {
	auth, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	user := auth.User
	band := auth.CurrentBand

	name := strings.TrimSpace(r.FormValue("checklist-name"))
	if name == "" {
		http.Error(w, "Checklist name is required", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(name) > 120 {
		http.Error(w, "Checklist name is too long", http.StatusBadRequest)
		return
	}

	dueDate, dueTime, dueTimezone, err := helpers.ParseOptionalDueFields(
		strings.TrimSpace(r.FormValue("checklist-due-date")),
		strings.TrimSpace(r.FormValue("checklist-due-time")),
		strings.TrimSpace(r.FormValue("checklist-due-timezone")),
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	newChecklist := models.Checklist{
		IsTemplate:  r.FormValue("is-template") == "true",
		ChecklistID: uuid.New().String(),
		Name:        name,
		Description: strings.TrimSpace(r.FormValue("checklist-description")),
		DueDate:     dueDate,
		DueTime:     dueTime,
		DueTimezone: dueTimezone,
		CreatedBy:   auth.User.UserID,
		UpdatedBy:   auth.User.UserID,
	}
	if newChecklist.IsTemplate {
		newChecklist.Items, err = parseNewTemplateItems(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	switch strings.TrimSpace(r.FormValue("checklist-owner")) {
	case "Personal:" + auth.User.UserID:
		userID := auth.User.UserID
		newChecklist.UserID = &userID
	case "Band:" + auth.CurrentBand.BandID:
		bandID := auth.CurrentBand.BandID
		newChecklist.BandID = &bandID
	default:
		http.Error(w, "Invalid checklist owner", http.StatusBadRequest)
		return
	}

	optionalValue := func(field string) *string {
		value := strings.TrimSpace(r.FormValue(field))
		if value == "" || value == "none" {
			return nil
		}
		return &value
	}

	if newChecklist.BandID != nil && !auth.User.Permissions.CreateTodos {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	if newChecklist.BandID != nil {
		newChecklist.AssignedTo = optionalValue("checklist-assigned-to")
	}
	newChecklist.SongID = optionalValue("checklist-song")
	newChecklist.SetlistID = optionalValue("checklist-setlist")
	if optionalValue("checklist-event") != nil {
		http.Error(w, "Add event checklists from a template on the event page", http.StatusBadRequest)
		return
	}

	err = h.service.store.CreateChecklist(
		r.Context(),
		newChecklist,
		auth.CurrentBand.BandID,
		auth.User.UserID,
		strings.TrimSpace(r.FormValue("source-template-id")),
	)
	if errors.Is(err, ErrChecklistNotFound) {
		http.NotFound(w, r)
		return
	}
	if errors.Is(err, ErrInvalidChecklistReferences) {
		http.Error(w, "Invalid checklist selection", http.StatusBadRequest)
		return
	}
	if err != nil {
		slog.Error(
			"unable to create checklist",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to create checklist", http.StatusInternalServerError)
		return
	}

	if newChecklist.UserID != nil || newChecklist.IsTemplate {
		redirectURL := "/checklist?checklist-id=" + url.QueryEscape(newChecklist.ChecklistID)
		if newChecklist.IsTemplate {
			redirectURL += "&return=" + url.QueryEscape("/checklists?view=templates")
		}
		http.Redirect(w, r, redirectURL, http.StatusSeeOther)
		return
	}

	parentType := "checklist"
	notification := models.Notification{
		BandID:     &band.BandID,
		UserID:     user.UserID,
		Type:       models.NotificationChecklistCreated,
		ItemID:     newChecklist.ChecklistID,
		Body:       models.NotifBodyChecklistCreated,
		Message:    &newChecklist.Description,
		ParentID:   &newChecklist.ChecklistID,
		ParentType: &parentType,
		ParentName: newChecklist.Name,
		DueDate:    newChecklist.DueDate,
		CreatedBy:  user.UserID,
	}

	recipientIDs, err := h.service.notifications.CreateBandNotification(r.Context(), notification)
	if err != nil {
		slog.Error(
			"unable to create notification",
			"request_id", requestlog.GetRequestID(r.Context()),
			"type", notification.Type,
			"error", err,
		)
	} else {
		for _, recipientID := range recipientIDs {
			if h.service.hub != nil {
				h.service.hub.PublishNotification(band.BandID, recipientID)
			}
		}

		go func(userIDs []string) {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()

			for _, userID := range userIDs {
				_, err := h.service.notifications.SendPushToUser(ctx, band.BandID, userID, models.PushChecklistCreated, newChecklist.ChecklistID)
				if err != nil {
					slog.Warn(
						"unable to send event created push",
						"user_id", userID,
						"error", err,
					)
				}
			}
		}(recipientIDs)
	}

	http.Redirect(w, r, "/checklist?checklist-id="+url.QueryEscape(newChecklist.ChecklistID), http.StatusSeeOther)
}

func (h *Handler) Page(w http.ResponseWriter, r *http.Request) {
	auth, err := auth.FromContext(r.Context())
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	checklistID := strings.TrimSpace(r.URL.Query().Get("checklist-id"))
	if checklistID == "" {
		http.Error(w, "Checklist ID is required", http.StatusBadRequest)
		return
	}

	checklist, err := h.service.store.ChecklistListsTableGetChecklistByID(
		r.Context(),
		checklistID,
		auth.CurrentBand.BandID,
		auth.User.UserID,
	)
	if errors.Is(err, ErrChecklistNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error(
			"unable to load checklist",
			"error", err,
		)
		http.Error(w, "Unable to load checklist", http.StatusInternalServerError)
		return
	}

	items, err := h.service.store.ChecklistItemsTableGetItems(r.Context(), checklistID)
	if err != nil {
		slog.Error(
			"unable to load checklist items",
			"error", err,
		)
		http.Error(w, "Unable to load checklist", http.StatusInternalServerError)
		return
	}
	checklist.Items = items

	data, err := h.loadChecklistPageData(r, auth.User, auth.CurrentBand, checklist)
	if err != nil {
		slog.Error(
			"unable to load checklist options",
			"error", err,
		)
		http.Error(w, "Unable to load checklist", http.StatusInternalServerError)
		return
	}
	data.BackURL = checklistBackURL(r)

	if err := h.tmpl.ExecuteTemplate(w, "checklist.html", data); err != nil {
		slog.Error(
			"unable to render checklist",
			"error", err,
		)
		http.Error(w, "Unable to load checklist", http.StatusInternalServerError)
	}
}

func checklistBackURL(r *http.Request) string {
	return pages.InternalBackURL(r.URL.Query().Get("return"), "/checklists")
}

func checklistDetailURL(r *http.Request, checklistID string) string {
	query := url.Values{"checklist-id": {checklistID}, "return": {checklistBackURL(r)}}
	return "/checklist?" + query.Encode()
}

func (h *Handler) Edit(w http.ResponseWriter, r *http.Request) {
	auth, err := auth.FromContext(r.Context())
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	checklistID := strings.TrimSpace(r.URL.Query().Get("checklist-id"))
	if checklistID == "" {
		http.Error(w, "Checklist ID is required", http.StatusBadRequest)
		return
	}
	checklist, err := h.service.store.ChecklistListsTableGetChecklistByID(
		r.Context(),
		checklistID,
		auth.CurrentBand.BandID,
		auth.User.UserID,
	)
	if errors.Is(err, ErrChecklistNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error(
			"unable to load checklist for editing",
			"error", err,
		)
		http.Error(w, "Unable to load checklist", http.StatusInternalServerError)
		return
	}

	if checklist.BandID != nil && !auth.User.Permissions.EditTodos {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	songs, setlists, events, members, err := h.loadChecklistOptions(r.Context(), auth.User, auth.CurrentBand)
	if err != nil {
		http.Error(w, "Unable to load checklist options", http.StatusInternalServerError)
		return
	}
	notifications, err := database.NotifTableGetNotificationsByUserID(
		r.Context(),
		h.service.store.db,
		auth.CurrentBand.BandID,
		auth.User.UserID,
	)
	if err != nil {
		http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		return
	}

	data := models.ChecklistCreatePageData{
		BackURL:       checklistBackURL(r),
		CSRFToken:     csrf.Token(r),
		User:          auth.User,
		Band:          auth.CurrentBand,
		Checklist:     checklist,
		Songs:         songs,
		Setlists:      setlists,
		Events:        events,
		Members:       members,
		Notifications: notifications,
	}
	if err := h.tmpl.ExecuteTemplate(w, "checklist-create.html", data); err != nil {
		slog.Error(
			"unable to render checklist edit page",
			"error", err,
		)
		http.Error(w, "Unable to load checklist edit page", http.StatusInternalServerError)
	}
}

func (h *Handler) Info(w http.ResponseWriter, r *http.Request) {
	auth, err := auth.FromContext(r.Context())
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	checklistID := strings.TrimSpace(r.URL.Query().Get("checklist-id"))
	if checklistID == "" {
		http.Error(w, "Checklist ID is required", http.StatusBadRequest)
		return
	}

	checklist, err := h.service.store.ChecklistListsTableGetChecklistByID(
		r.Context(),
		checklistID,
		auth.CurrentBand.BandID,
		auth.User.UserID,
	)
	if errors.Is(err, ErrChecklistNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error(
			"unable to load checklist info",
			"error", err,
		)
		http.Error(w, "Unable to load checklist", http.StatusInternalServerError)
		return
	}

	items, err := h.service.store.ChecklistItemsTableGetItems(r.Context(), checklistID)
	if err != nil {
		http.Error(w, "Unable to load checklist items", http.StatusInternalServerError)
		return
	}
	checklist.ItemCount = len(items)
	for _, item := range items {
		if item.IsComplete {
			checklist.CompletedCount++
		}
	}

	songs, setlists, events, members, err := h.loadChecklistOptions(r.Context(), auth.User, auth.CurrentBand)
	if err != nil {
		http.Error(w, "Unable to load checklist information", http.StatusInternalServerError)
		return
	}
	notifications, err := database.NotifTableGetNotificationsByUserID(
		r.Context(),
		h.service.store.db,
		auth.CurrentBand.BandID,
		auth.User.UserID,
	)
	if err != nil {
		http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		return
	}

	assigneeLabel := "None"
	if checklist.UserID != nil {
		assigneeLabel = "Personal"
	} else if checklist.AssignedTo != nil {
		for _, member := range members {
			if member.UserID == *checklist.AssignedTo {
				assigneeLabel = member.DisplayName
				break
			}
		}
	}

	infoQuery := url.Values{"checklist-id": {checklistID}, "return": {checklistBackURL(r)}}

	data := models.ChecklistInfoPageData{
		User:             auth.User,
		Band:             auth.CurrentBand,
		Checklist:        checklist,
		AssigneeLabel:    assigneeLabel,
		Songs:            songs,
		Setlists:         setlists,
		Events:           events,
		BackURL:          checklistDetailURL(r, checklistID),
		RelatedReturnURL: "/checklist/info?" + infoQuery.Encode(),
		Notifications:    notifications,
	}

	if err := h.tmpl.ExecuteTemplate(w, "checklist-info.html", data); err != nil {
		slog.Error(
			"unable to render checklist info",
			"error", err,
		)
		http.Error(w, "Unable to load checklist info", http.StatusInternalServerError)
	}
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	auth, err := auth.FromContext(r.Context())
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	user := auth.User
	band := auth.CurrentBand

	checklistID := strings.TrimSpace(r.FormValue("checklist-id"))
	name := strings.TrimSpace(r.FormValue("checklist-name"))
	if checklistID == "" || name == "" {
		http.Error(w, "Checklist ID and name are required", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(name) > 120 {
		http.Error(w, "Checklist name is too long", http.StatusBadRequest)
		return
	}

	dueDate, dueTime, dueTimezone, err := helpers.ParseOptionalDueFields(
		strings.TrimSpace(r.FormValue("checklist-due-date")),
		strings.TrimSpace(r.FormValue("checklist-due-time")),
		strings.TrimSpace(r.FormValue("checklist-due-timezone")),
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	checklist := models.Checklist{
		ChecklistID: checklistID,
		Name:        name,
		Description: strings.TrimSpace(r.FormValue("checklist-description")),
		AssignedTo:  optionalChecklistValue(r, "checklist-assigned-to"),
		SongID:      optionalChecklistValue(r, "checklist-song"),
		SetlistID:   optionalChecklistValue(r, "checklist-setlist"),
		EventID:     optionalChecklistValue(r, "checklist-event"),
		DueDate:     dueDate,
		DueTime:     dueTime,
		DueTimezone: dueTimezone,
		UpdatedBy:   auth.User.UserID,
	}
	switch strings.TrimSpace(r.FormValue("checklist-owner")) {
	case "Personal:" + auth.User.UserID:
		userID := auth.User.UserID
		checklist.UserID = &userID
	case "Band:" + auth.CurrentBand.BandID:
		bandID := auth.CurrentBand.BandID
		checklist.BandID = &bandID
	default:
		http.Error(w, "Invalid checklist owner", http.StatusBadRequest)
		return
	}
	if checklist.UserID != nil {
		checklist.AssignedTo = nil
	}

	existingChecklist, err := h.service.store.ChecklistListsTableGetChecklistByID(r.Context(), checklistID, auth.CurrentBand.BandID, auth.User.UserID)
	if errors.Is(err, ErrChecklistNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load checklist", http.StatusInternalServerError)
		return
	}
	if existingChecklist.BandID != nil && !auth.User.Permissions.EditTodos {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	if checklist.BandID != nil && existingChecklist.BandID == nil && !auth.User.Permissions.CreateTodos {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	if existingChecklist.EventID != nil {
		if checklist.BandID == nil || existingChecklist.BandID == nil || *checklist.BandID != *existingChecklist.BandID {
			http.Error(w, "Event checklists must remain owned by the event's band", http.StatusBadRequest)
			return
		}
		// Event attachments cannot be detached or moved through checklist editing.
		if checklist.EventID != nil && *checklist.EventID != *existingChecklist.EventID {
			http.Error(w, "Event checklist attachments cannot be moved", http.StatusBadRequest)
			return
		}
		checklist.EventID = existingChecklist.EventID
	} else if checklist.EventID != nil {
		http.Error(w, "Add event checklists from a template on the event page", http.StatusBadRequest)
		return
	}

	err = h.service.store.ChecklistListsTableUpdateChecklist(
		r.Context(),
		checklist,
		auth.CurrentBand.BandID,
		auth.User.UserID,
	)
	if errors.Is(err, ErrChecklistNotFound) {
		http.NotFound(w, r)
		return
	}
	if errors.Is(err, ErrInvalidChecklistReferences) {
		http.Error(w, "Invalid checklist selection", http.StatusBadRequest)
		return
	}
	if err != nil {
		slog.Error(
			"unable to update checklist",
			"error", err,
		)
		http.Error(w, "Unable to update checklist", http.StatusInternalServerError)
		return
	}

	parentType := "checklist"
	notification := models.Notification{
		BandID:     &band.BandID,
		ItemID:     checklistID,
		Type:       models.NotificationChecklistUpdated,
		Body:       models.NotifBodyChecklistUpdated,
		Message:    &checklist.Description,
		ParentID:   &checklistID,
		ParentType: &parentType,
		ParentName: checklist.Name,
		DueDate:    checklist.DueDate,
		CreatedBy:  user.UserID,
	}

	if checklist.AssignedTo != nil {
		notification.UserID = *checklist.AssignedTo

		recipientID, err := h.service.notifications.CreateUserNotification(r.Context(), notification)
		if err != nil {
			slog.Error(
				"unable to create notification",
				"request_id", requestlog.GetRequestID(r.Context()),
				"type", notification.Type,
				"error", err,
			)
		} else {
			if h.service.hub != nil {
				h.service.hub.PublishNotification(band.BandID, recipientID)
			}

			go func(userID string) {
				ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				defer cancel()

				_, err := h.service.notifications.SendPushToUser(ctx, band.BandID, userID, models.PushChecklistUpdated, checklistID)
				if err != nil {
					slog.Warn(
						"unable to send task assignment push",
						"user_id", userID,
						"error", err,
					)
				}
			}(recipientID)
		}

	} else if checklist.BandID != nil {
		notification.BandID = checklist.BandID

		recipientIDs, err := h.service.notifications.CreateBandNotification(r.Context(), notification)
		if err != nil {
			slog.Error(
				"unable to create notification",
				"request_id", requestlog.GetRequestID(r.Context()),
				"type", notification.Type,
				"error", err,
			)
		}
		for _, recipientID := range recipientIDs {
			if h.service.hub != nil {
				h.service.hub.PublishNotification(band.BandID, recipientID)
			}
		}
	}

	http.Redirect(w, r, checklistDetailURL(r, checklistID), http.StatusSeeOther)
}

func (h *Handler) Duplicate(w http.ResponseWriter, r *http.Request) {
	auth, err := auth.FromContext(r.Context())
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	checklistID := strings.TrimSpace(r.FormValue("checklist-id"))
	if checklistID == "" {
		http.Error(w, "Checklist ID is required", http.StatusBadRequest)
		return
	}
	checklist, err := h.service.store.ChecklistListsTableGetChecklistByID(r.Context(), checklistID, auth.CurrentBand.BandID, auth.User.UserID)
	if errors.Is(err, ErrChecklistNotFound) {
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

	newChecklistID, err := h.service.store.ChecklistListsTableDuplicateChecklist(
		r.Context(),
		checklistID,
		auth.CurrentBand.BandID,
		auth.User.UserID,
		r.FormValue("save-as-template") == "true",
	)
	if errors.Is(err, ErrChecklistNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error(
			"unable to duplicate checklist",
			"error", err,
		)
		http.Error(w, "Unable to duplicate checklist", http.StatusInternalServerError)
		return
	}

	redirectURL := "/checklist/edit?checklist-id=" + url.QueryEscape(newChecklistID)
	if checklist.BandID != nil && !auth.User.Permissions.EditTodos {
		redirectURL = "/checklist?checklist-id=" + url.QueryEscape(newChecklistID)
	}
	if r.FormValue("save-as-template") == "true" {
		redirectURL += "&return=" + url.QueryEscape("/checklists?view=templates")
	}
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	auth, err := auth.FromContext(r.Context())
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	checklistID := strings.TrimSpace(r.FormValue("checklist-id"))
	if checklistID == "" {
		http.Error(w, "Checklist ID is required", http.StatusBadRequest)
		return
	}
	checklist, err := h.service.store.ChecklistListsTableGetChecklistByID(r.Context(), checklistID, auth.CurrentBand.BandID, auth.User.UserID)
	if errors.Is(err, ErrChecklistNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load checklist", http.StatusInternalServerError)
		return
	}
	if checklist.BandID != nil && !auth.User.Permissions.DeleteTodos {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	if checklist.EventID != nil && !auth.User.Permissions.EditEvents {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	err = h.service.store.ChecklistListsTableDeleteChecklist(
		r.Context(),
		checklistID,
		auth.CurrentBand.BandID,
		auth.User.UserID,
	)
	if errors.Is(err, ErrChecklistNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error(
			"unable to delete checklist",
			"error", err,
		)
		http.Error(w, "Unable to delete checklist", http.StatusInternalServerError)
		return
	}

	if checklist.EventID != nil {
		http.Redirect(w, r, "/event?event-id="+url.QueryEscape(*checklist.EventID)+"#event-checklists", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/checklists", http.StatusSeeOther)
}

func (h *Handler) ChecklistReset(w http.ResponseWriter, r *http.Request) {
	auth, err := auth.FromContext(r.Context())
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	checklistID := strings.TrimSpace(r.FormValue("checklist-id"))
	if checklistID == "" {
		http.Error(w, "Checklist ID is required", http.StatusBadRequest)
		return
	}

	checklist, err := h.service.store.ChecklistListsTableGetChecklistByID(r.Context(), checklistID, auth.CurrentBand.BandID, auth.User.UserID)
	if errors.Is(err, ErrChecklistNotFound) {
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

	err = h.service.store.ChecklistItemsTableResetChecklist(
		r.Context(),
		checklistID,
		auth.CurrentBand.BandID,
		auth.User.UserID,
	)
	if errors.Is(err, ErrChecklistNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error(
			"unable to reset checklist",
			"request_id", requestlog.GetRequestID(r.Context()),
			"checklist_id", checklistID,
			"error", err,
		)
		http.Error(w, "Unable to reset checklist", http.StatusInternalServerError)
		return
	}

	http.Redirect(
		w,
		r,
		checklistDetailURL(r, checklistID),
		http.StatusSeeOther,
	)
}

func (h *Handler) loadChecklistPageData(
	r *http.Request,
	user models.User,
	band models.Band,
	checklist models.Checklist,
) (models.ChecklistPageData, error) {
	songs, setlists, events, members, err := h.loadChecklistOptions(r.Context(), user, band)
	if err != nil {
		return models.ChecklistPageData{}, err
	}
	return models.ChecklistPageData{
		CSRFToken: csrf.Token(r),
		User:      user,
		Band:      band,
		Checklist: checklist,
		Songs:     songs,
		Setlists:  setlists,
		Events:    events,
		Members:   members,
	}, nil
}

func (h *Handler) loadChecklistOptions(
	ctx context.Context,
	user models.User,
	band models.Band,
) ([]models.Song, []models.Setlist, []models.Event, []models.User, error) {
	songs, err := database.SongsTableGetSongNameAndID(ctx, h.service.store.db, band.BandID, user.UserID)
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("load songs: %w", err)
	}
	setlists, err := database.SetlistsTableGetSetlistNamesAndIDs(ctx, h.service.store.db, band.BandID, user.UserID)
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("load setlists: %w", err)
	}
	events, err := database.EventsTableGetEventNameAndID(ctx, h.service.store.db, band.BandID, user.UserID)
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("load events: %w", err)
	}
	members, err := database.BandMembersGetMemberNameAndID(ctx, h.service.store.db, band.BandID, user.UserID)
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("load members: %w", err)
	}
	return songs, setlists, events, members, nil
}

func optionalChecklistValue(r *http.Request, field string) *string {
	value := strings.TrimSpace(r.FormValue(field))
	if value == "" || value == "none" {
		return nil
	}
	return &value
}

func parseNewTemplateItems(r *http.Request) ([]models.ChecklistItem, error) {
	names := r.PostForm["template-item-name"]
	bodies := r.PostForm["template-item-description"]
	if len(names) != len(bodies) {
		return nil, errors.New("Invalid template items")
	}
	items := make([]models.ChecklistItem, 0, len(names))
	for i, name := range names {
		name = strings.TrimSpace(name)
		body := strings.TrimSpace(bodies[i])
		if name == "" && body == "" {
			continue
		}
		if name == "" {
			return nil, fmt.Errorf("Item %d needs a name", i+1)
		}
		if utf8.RuneCountInString(name) > 120 {
			return nil, fmt.Errorf("Item %d name is too long", i+1)
		}
		items = append(items, models.ChecklistItem{Name: name, Body: body, Position: len(items)})
	}
	return items, nil
}
