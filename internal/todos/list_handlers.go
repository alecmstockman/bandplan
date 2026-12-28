package todos

import (
	"bandplan/internal/analytics"
	"bandplan/internal/auth"
	"bandplan/internal/database"
	"bandplan/internal/helpers"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"bandplan/internal/pages"
	"context"
	"database/sql"
	"errors"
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

func (h *Handler) ListsPage(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	user := authCtx.User
	band := authCtx.CurrentBand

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

	lists, err := h.service.store.getTodoListOverview(r.Context(), band, user)
	if err != nil {
		slog.Error(
			"unable to load user todo lists",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to load todo lists", http.StatusInternalServerError)
		return
	}

	data := models.ToDoListsPageData{
		CSRFToken:     csrf.Token(r),
		User:          user,
		Band:          band,
		ListCount:     len(lists),
		Notifications: notifications,
	}
	for _, list := range lists {
		switch {
		case list.IsPrimaryBand:
			data.PrimaryBandList = list
		case list.IsPrimaryUser:
			data.PrimaryUserList = list
		default:
			data.Items = append(data.Items, list)
		}
	}

	err = h.tmpl.ExecuteTemplate(w, "todo-lists.html", data)
	if err != nil {
		slog.Error(
			"unable to load todo-lists.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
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

	user := authCtx.User
	band := authCtx.CurrentBand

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

	data := models.ToDoListCreatePageData{
		CSRFToken:     csrf.Token(r),
		User:          user,
		Band:          band,
		ToDoList:      models.ToDoList{},
		Songs:         songs,
		Setlists:      setlists,
		Events:        events,
		Members:       members,
		Notifications: notifications,
	}

	err = h.tmpl.ExecuteTemplate(w, "todo-create.html", data)
	if err != nil {
		slog.Error(
			"unable to execute todo-create.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to load to do list creation page", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) ListAdd(w http.ResponseWriter, r *http.Request) {

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	user := authCtx.User
	band := authCtx.CurrentBand

	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)

	if err := r.ParseForm(); err != nil {
		var sizeErr *http.MaxBytesError
		if errors.As(err, &sizeErr) {
			http.Error(w, "Request too large", http.StatusRequestEntityTooLarge)
		} else {
			http.Error(w, "Invalid form", http.StatusBadRequest)
		}
		return
	}

	name := strings.TrimSpace(r.FormValue("todo-list-name"))
	if name == "" {
		http.Error(w, "To do list name is required", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(name) > 120 {
		http.Error(w, "To do list name is too long", http.StatusBadRequest)
		return
	}

	dueDate, dueTime, dueTimezone, err := helpers.ParseOptionalDueFields(
		strings.TrimSpace(r.FormValue("to-do-due-date")),
		strings.TrimSpace(r.FormValue("to-do-due-time")),
		strings.TrimSpace(r.FormValue("to-do-due-timezone")),
	)
	if err != nil {
		slog.Error(
			"unable to parse optional fields",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Invald time entry", http.StatusBadRequest)
		return
	}

	description := strings.TrimSpace(r.FormValue("todo-list-description"))

	newToDoList := models.ToDoList{
		ToDoListID:  uuid.New().String(),
		Name:        name,
		Description: &description,
		DueDate:     dueDate,
		DueTime:     dueTime,
		DueTimezone: dueTimezone,
		CreatedBy:   authCtx.User.UserID,
		UpdatedBy:   authCtx.User.UserID,
	}

	switch strings.TrimSpace(r.FormValue("to-do-list-owner")) {
	case "Personal:" + authCtx.User.UserID:
		newToDoList.UserID = &authCtx.User.UserID
	case "Band:" + authCtx.CurrentBand.BandID:
		newToDoList.BandID = &authCtx.CurrentBand.BandID
	default:
		http.Error(w, "Invalid to do list owner", http.StatusBadRequest)
		return
	}

	optionalValue := func(field string) *string {
		value := strings.TrimSpace(r.FormValue(field))
		if value == "" || value == "none" {
			return nil
		}
		return &value
	}

	newToDoList.SongID = optionalValue("to-do-song")
	newToDoList.SetlistID = optionalValue("to-do-setlist")
	newToDoList.EventID = optionalValue("to-do-event")

	if newToDoList.BandID != nil && !authCtx.User.Permissions.CreateTodos {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	assigneeIDs := []string{}
	if newToDoList.BandID != nil {
		seenAssigneeIDs := make(map[string]bool)
		for _, rawAssigneeID := range r.PostForm["todo-assignee-user-id"] {
			assigneeID := strings.TrimSpace(rawAssigneeID)
			if assigneeID == "" || seenAssigneeIDs[assigneeID] {
				continue
			}

			seenAssigneeIDs[assigneeID] = true
			assigneeIDs = append(assigneeIDs, assigneeID)
		}
	}

	err = h.service.store.createTodoList(
		r.Context(),
		newToDoList,
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
		assigneeIDs,
	)
	if errors.Is(err, ErrInvalidTodoListReferences) {
		slog.Error(
			"unable to assign todo list",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Invalid to do list selection", http.StatusBadRequest)
		return
	}
	if err != nil {
		slog.Error(
			"unable to create todo list",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to create to do list", http.StatusInternalServerError)
		return
	}

	analytics.Capture(r.Context(), "todo_list_created", map[string]any{
		"band_id":        band.BandID,
		"todo_list_id":   newToDoList.ToDoListID,
		"is_personal":    newToDoList.UserID != nil,
		"assignee_count": len(assigneeIDs),
		"has_due_date":   newToDoList.DueDate != nil,
	})

	parentType := "todo_list"
	notification := models.Notification{
		BandID:     &band.BandID,
		ItemID:     newToDoList.ToDoListID,
		Type:       models.NotificationTodoListAssigned,
		Body:       models.NotifBodyListAssigned,
		Message:    newToDoList.Description,
		ParentID:   &newToDoList.ToDoListID,
		ParentType: &parentType,
		ParentName: newToDoList.Name,
		DueDate:    newToDoList.DueDate,
		CreatedBy:  user.UserID,
	}

	if newToDoList.BandID != nil && len(assigneeIDs) > 0 {
		recipientIDs, err := h.service.notifications.CreateMemberNotifications(r.Context(), notification, assigneeIDs)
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
					_, err := h.service.notifications.SendPushToUser(ctx, band.BandID, userID, models.PushTodoAssigned, newToDoList.ToDoListID)
					if err != nil {
						slog.Warn(
							"unable to send to-do assignment push",
							"user_id", userID,
							"error", err,
						)
					}
				}
			}(recipientIDs)
		}

	} else if newToDoList.BandID != nil {

		notification.BandID = newToDoList.BandID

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

		go func(userIDs []string) {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()

			for _, userID := range userIDs {
				_, err := h.service.notifications.SendPushToUser(ctx, band.BandID, userID, models.PushTodoAssigned, newToDoList.ToDoListID)
				if err != nil {
					slog.Warn(
						"unable to send to-do assignment push",
						"user_id", userID,
						"error", err,
					)
				}
			}
		}(recipientIDs)
	}
	http.Redirect(w, r, "/todos", http.StatusSeeOther)
}

func (h *Handler) ListEdit(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	listID := strings.TrimSpace(r.URL.Query().Get("todo-id"))
	if listID == "" {
		http.Error(w, "To do list is required", http.StatusBadRequest)
		return
	}

	user := authCtx.User
	band := authCtx.CurrentBand
	list, err := h.service.store.getListByID(r.Context(), listID, band.BandID, user.UserID)
	if errors.Is(err, database.ErrTodoListNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error(
			"unable to get todo list for editing",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"list_id", listID,
			"error", err,
		)
		http.Error(w, "Unable to load to do list", http.StatusInternalServerError)
		return
	}

	if list.BandID != nil && !authCtx.User.Permissions.EditTodos {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	notifications, err := database.NotifTableGetNotificationsByUserID(r.Context(), h.service.store.db, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to load notifications", "request_id",
			requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		return
	}

	songs, err := database.SongsTableGetSongNameAndID(r.Context(), h.service.store.db, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to get song names and IDs", "request_id",
			requestlog.GetRequestID(r.Context()),
			"error", err,
		)
	}
	setlists, err := database.SetlistsTableGetSetlistNamesAndIDs(r.Context(), h.service.store.db, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to get setlist names and IDs", "request_id",
			requestlog.GetRequestID(r.Context()),
			"error", err,
		)
	}
	events, err := database.EventsTableGetEventNameAndID(r.Context(), h.service.store.db, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to get event names and IDs", "request_id",
			requestlog.GetRequestID(r.Context()),
			"error", err,
		)
	}
	members, err := database.BandMembersGetMemberNameAndID(r.Context(), h.service.store.db, band.BandID, user.UserID)
	if err != nil {
		slog.Error(
			"unable to get band member names and IDs", "request_id",
			requestlog.GetRequestID(r.Context()),
			"error", err,
		)
	}

	assigneeIDs, err := h.service.store.getListAssigneeIDs(r.Context(), listID, band.BandID)
	if err != nil {
		slog.Error(
			"unable to get to-do list assignees",
			"request_id", requestlog.GetRequestID(r.Context()),
			"list_id", listID,
			"error", err,
		)
		http.Error(w, "Unable to load to-do list assignees", http.StatusInternalServerError)
		return
	}

	data := models.ToDoListCreatePageData{
		CSRFToken:     csrf.Token(r),
		User:          user,
		Band:          band,
		ToDoList:      list,
		AssigneeIDs:   assigneeIDs,
		Songs:         songs,
		Setlists:      setlists,
		Events:        events,
		Members:       members,
		Notifications: notifications,
	}

	if err := h.tmpl.ExecuteTemplate(w, "todo-edit.html", data); err != nil {
		slog.Error(
			"unable to execute todo-edit.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
		http.Error(w, "Unable to load to do list edit page", http.StatusInternalServerError)
	}
}

func (h *Handler) Info(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	listID := strings.TrimSpace(r.URL.Query().Get("todo-id"))
	if listID == "" {
		http.Error(w, "To do list is required", http.StatusBadRequest)
		return
	}

	list, err := h.service.store.getListByID(r.Context(),
		listID,
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
	)
	if errors.Is(err, database.ErrTodoListNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error(
			"unable to load to-do list info",
			"error", err,
		)
		http.Error(w, "Unable to load to do list", http.StatusInternalServerError)
		return
	}

	songs, err := database.SongsTableGetSongNameAndID(r.Context(), h.service.store.db, authCtx.CurrentBand.BandID, authCtx.User.UserID)
	if err != nil {
		http.Error(w, "Unable to load song information", http.StatusInternalServerError)
		return
	}
	setlists, err := database.SetlistsTableGetSetlistNamesAndIDs(r.Context(), h.service.store.db, authCtx.CurrentBand.BandID, authCtx.User.UserID)
	if err != nil {
		http.Error(w, "Unable to load setlist information", http.StatusInternalServerError)
		return
	}
	events, err := database.EventsTableGetEventNameAndID(r.Context(), h.service.store.db, authCtx.CurrentBand.BandID, authCtx.User.UserID)
	if err != nil {
		http.Error(w, "Unable to load event information", http.StatusInternalServerError)
		return
	}
	members, err := database.BandMembersGetMemberNameAndID(r.Context(), h.service.store.db, authCtx.CurrentBand.BandID, authCtx.User.UserID)
	if err != nil {
		http.Error(w, "Unable to load member information", http.StatusInternalServerError)
		return
	}
	assigneeIDs, err := h.service.store.getListAssigneeIDs(
		r.Context(),
		listID,
		authCtx.CurrentBand.BandID,
	)
	if err != nil {
		http.Error(w, "Unable to load to-do list assignees", http.StatusInternalServerError)
		return
	}
	notifications, err := database.NotifTableGetNotificationsByUserID(
		r.Context(),
		h.service.store.db,
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
	)
	if err != nil {
		http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		return
	}

	assigneeLabel := "Personal"
	if list.UserID == nil {
		assigneeLabel = todoAssigneeLabel(assigneeIDs, members)
	}

	returnTo := pages.InternalBackURL(r.URL.Query().Get("return"), "/todos")
	detailQuery := url.Values{"todo-id": {listID}, "return": {returnTo}}
	infoQuery := url.Values{"todo-id": {listID}, "return": {returnTo}}

	data := models.ToDoListInfoPageData{
		User:             authCtx.User,
		Band:             authCtx.CurrentBand,
		ToDoList:         list,
		AssigneeLabel:    assigneeLabel,
		Songs:            songs,
		Setlists:         setlists,
		Events:           events,
		BackURL:          "/todo?" + detailQuery.Encode(),
		RelatedReturnURL: "/todo/info?" + infoQuery.Encode(),
		Notifications:    notifications,
	}

	if err := h.tmpl.ExecuteTemplate(w, "todo-info.html", data); err != nil {
		slog.Error(
			"unable to render to-do list info",
			"error", err,
		)
		http.Error(w, "Unable to load to do list info", http.StatusInternalServerError)
	}
}

func (h *Handler) ListUpdate(w http.ResponseWriter, r *http.Request) {

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	user := authCtx.User
	band := authCtx.CurrentBand

	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	if err := r.ParseForm(); err != nil {
		var sizeErr *http.MaxBytesError
		if errors.As(err, &sizeErr) {
			http.Error(w, "Request too large", http.StatusRequestEntityTooLarge)
		} else {
			http.Error(w, "Invalid form", http.StatusBadRequest)
		}
		return
	}

	listID := strings.TrimSpace(r.FormValue("todo-list-id"))
	if listID == "" {
		http.Error(w, "To do list is required", http.StatusBadRequest)
		return
	}

	name := strings.TrimSpace(r.FormValue("todo-list-name"))
	if name == "" {
		http.Error(w, "To do list name is required", http.StatusBadRequest)
		return
	}

	if utf8.RuneCountInString(name) > 120 {
		http.Error(w, "To do list name is too long", http.StatusBadRequest)
		return
	}

	dueDate, dueTime, dueTimezone, err := helpers.ParseOptionalDueFields(
		strings.TrimSpace(r.FormValue("to-do-due-date")),
		strings.TrimSpace(r.FormValue("to-do-due-time")),
		strings.TrimSpace(r.FormValue("to-do-due-timezone")),
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	description := strings.TrimSpace(r.FormValue("todo-list-description"))
	updatedList := models.ToDoList{
		ToDoListID:  listID,
		Name:        name,
		Description: &description,
		DueDate:     dueDate,
		DueTime:     dueTime,
		DueTimezone: dueTimezone,
		UpdatedBy:   authCtx.User.UserID,
	}

	switch strings.TrimSpace(r.FormValue("to-do-list-owner")) {
	case "Personal:" + authCtx.User.UserID:
		updatedList.UserID = &authCtx.User.UserID
	case "Band:" + authCtx.CurrentBand.BandID:
		updatedList.BandID = &authCtx.CurrentBand.BandID
	default:
		http.Error(w, "Invalid to do list owner", http.StatusBadRequest)
		return
	}

	optionalValue := func(field string) *string {
		value := strings.TrimSpace(r.FormValue(field))
		if value == "" || value == "none" {
			return nil
		}
		return &value
	}

	updatedList.SongID = optionalValue("to-do-song")
	updatedList.SetlistID = optionalValue("to-do-setlist")
	updatedList.EventID = optionalValue("to-do-event")

	existingList, err := h.service.store.getListByID(r.Context(),
		listID,
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
	)
	if errors.Is(err, database.ErrTodoListNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error(
			"unable to load todo list for update",
			"request_id", requestlog.GetRequestID(r.Context()),
			"list_id", listID,
			"error", err,
		)
		http.Error(w, "Unable to update to do list", http.StatusInternalServerError)
		return
	}

	assigneeIDs := []string{}
	if existingList.BandID != nil && !authCtx.User.Permissions.EditTodos {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	if updatedList.BandID != nil && existingList.BandID == nil && !authCtx.User.Permissions.CreateTodos {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	if updatedList.BandID != nil && !existingList.IsPrimaryBand {
		seenAssigneeIDs := make(map[string]bool)
		for _, rawAssigneeID := range r.PostForm["todo-assignee-user-id"] {
			assigneeID := strings.TrimSpace(rawAssigneeID)
			if assigneeID == "" || seenAssigneeIDs[assigneeID] {
				continue
			}

			seenAssigneeIDs[assigneeID] = true
			assigneeIDs = append(assigneeIDs, assigneeID)
		}
	}

	if existingList.IsPrimaryUser {
		err = h.service.store.updatePrimaryUserTodoList(
			r.Context(),
			updatedList,
			authCtx.CurrentBand.BandID,
			authCtx.User.UserID,
		)
	} else {
		err = h.service.store.updateTodoList(
			r.Context(),
			updatedList,
			authCtx.CurrentBand.BandID,
			authCtx.User.UserID,
			assigneeIDs,
		)
	}
	if errors.Is(err, database.ErrTodoListNotFound) {
		slog.Error(
			"todo list not found",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.NotFound(w, r)
		return
	}
	if errors.Is(err, ErrPrimaryTodoListOwnerChange) {
		slog.Error(
			"unable to chage primary todo list owner",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Primary to do list owner cannot be changed", http.StatusBadRequest)
		return
	}
	if errors.Is(err, ErrInvalidTodoListReferences) {
		slog.Error(
			"invalid todo list reference",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Invalid to do list selection", http.StatusBadRequest)
		return
	}
	if err != nil {
		slog.Error(
			"unable to update todo list",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"list_id", listID,
			"error", err,
		)
		http.Error(w, "Unable to update to do list", http.StatusInternalServerError)
		return
	}

	parentType := "todo_list"
	notification := models.Notification{
		BandID:     &band.BandID,
		ItemID:     updatedList.ToDoListID,
		Type:       models.NotificationTodoListUpdated,
		Body:       models.NotifBodyTodoListUpdated,
		Message:    updatedList.Description,
		ParentID:   &updatedList.ToDoListID,
		ParentType: &parentType,
		ParentName: updatedList.Name,
		DueDate:    updatedList.DueDate,
		CreatedBy:  user.UserID,
	}

	if updatedList.BandID != nil && len(assigneeIDs) > 0 {
		recipientIDs, err := h.service.notifications.CreateMemberNotifications(r.Context(), notification, assigneeIDs)
		if err != nil {
			slog.Error(
				"unable to create update todo list notification",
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
					_, err := h.service.notifications.SendPushToUser(ctx, band.BandID, userID, models.PushTodoAssigned, updatedList.ToDoListID)
					if err != nil {
						slog.Warn(
							"unable to send to-do assignment push",
							"user_id", userID,
							"error", err,
						)
					}
				}
			}(recipientIDs)
		}

	} else if updatedList.BandID != nil {

		notification.BandID = updatedList.BandID

		recipientIDs, err := h.service.notifications.CreateBandNotification(r.Context(), notification)
		if err != nil {
			slog.Error(
				"unable to create update todo list notification",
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

		go func(userIDs []string) {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()

			for _, userID := range userIDs {
				_, err := h.service.notifications.SendPushToUser(ctx, band.BandID, userID, models.PushTodoListUpdated, updatedList.ToDoListID)
				if err != nil {
					slog.Warn(
						"unable to send to-do assignment push",
						"user_id", userID,
						"error", err,
					)
				}
			}
		}(recipientIDs)
	}

	redirectURL := "/todo?todo-id=" + url.QueryEscape(listID)
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

func (h *Handler) ListDelete(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4*1024)
	if err := r.ParseForm(); err != nil {
		var sizeErr *http.MaxBytesError
		if errors.As(err, &sizeErr) {
			http.Error(w, "Request too large", http.StatusRequestEntityTooLarge)
		} else {
			http.Error(w, "Invalid form", http.StatusBadRequest)
		}
		return
	}

	listID := strings.TrimSpace(r.FormValue("todo-list-id"))
	if listID == "" {
		http.Error(w, "To do list is required", http.StatusBadRequest)
		return
	}

	list, err := h.service.store.getListByID(r.Context(), listID, authCtx.CurrentBand.BandID, authCtx.User.UserID)
	if errors.Is(err, database.ErrTodoListNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load to do list", http.StatusInternalServerError)
		return
	}
	if list.BandID != nil && !authCtx.User.Permissions.DeleteTodos {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	err = h.service.store.deleteList(
		r.Context(),
		listID,
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
	)
	if errors.Is(err, ErrPrimaryTodoList) {
		http.Error(w, "Primary to do lists cannot be deleted", http.StatusForbidden)
		return
	}
	if errors.Is(err, database.ErrTodoListNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error(
			"unable to delete todo list",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"list_id", listID,
			"error", err,
		)
		http.Error(w, "Unable to delete to do list", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/todos", http.StatusSeeOther)
}

func (h *Handler) All(w http.ResponseWriter, r *http.Request) {
	log.Print("- HandlerToDoListPageAll")

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	user := authCtx.User
	band := authCtx.CurrentBand

	todoListID := r.URL.Query().Get("todo-id")

	list, err := h.service.store.getListByID(r.Context(), todoListID, band.BandID, user.UserID)
	if errors.Is(err, database.ErrTodoListNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error(
			"unable to get todo list",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"list_id", list.ToDoListID,
			"error", err,
		)
		http.Error(w, "Unable to load todo list", http.StatusInternalServerError)
		return
	}

	listItems, err := h.service.store.getItemsByListID(r.Context(), list.ToDoListID)
	if err != nil {
		slog.Error(
			"unable to get todo list items",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"list_id", list.ToDoListID,
			"error", err,
		)
		http.Error(w, "Unable to load todo list", http.StatusInternalServerError)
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

	if err := h.service.loadToDoItemAssignees(r.Context(), list, band.BandID, listItems, members); err != nil {
		slog.Error(
			"unable to load to-do item assignees",
			"error", err,
		)
		http.Error(w, "Unable to load to-do item assignees", http.StatusInternalServerError)
		return
	}
	list.Items = listItems

	data := models.ToDoListPage{
		CSRFToken: csrf.Token(r),
		BackURL:   pages.InternalBackURL(r.URL.Query().Get("return"), "/todos"),
		View:      models.TodoViewAll,
		User:      user,
		Band:      band,
		List:      list,
		Songs:     songs,
		Setlists:  setlists,
		Events:    events,
		Members:   members,
	}

	err = h.tmpl.ExecuteTemplate(w, "todo.html", data)
	if err != nil {
		slog.Error(
			"unable to load todo.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
	}
}

func (h *Handler) Active(w http.ResponseWriter, r *http.Request) {
	log.Print("- HandlerToDoListPageActive")

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	user := authCtx.User
	band := authCtx.CurrentBand

	query := r.URL.Query()
	todoListID := query.Get("todo-id")

	var list models.ToDoList
	if todoListID == "" && query.Get("add-task") == "1" {
		list, err = h.service.store.getPrimaryBandListByBandID(r.Context(), band.BandID)
		if errors.Is(err, sql.ErrNoRows) {
			list, err = h.service.store.getPrimaryUserListByUserID(r.Context(), user.UserID)
		}
		if errors.Is(err, sql.ErrNoRows) {
			http.Redirect(w, r, "/todo/create", http.StatusSeeOther)
			return
		}
	} else {
		list, err = h.service.store.getListByID(r.Context(), todoListID, band.BandID, user.UserID)
	}
	if errors.Is(err, database.ErrTodoListNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error(
			"unable to get todo list",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"list_id", list.ToDoListID,
			"error", err,
		)
		http.Error(w, "Unable to load todo list", http.StatusInternalServerError)
		return
	}

	listItems, err := h.service.store.getActiveItemsByListID(r.Context(), list.ToDoListID)
	if err != nil {
		slog.Error(
			"unable to get todo list items",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"list_id", list.ToDoListID,
			"error", err,
		)
		http.Error(w, "Unable to load todo list", http.StatusInternalServerError)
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

	if err := h.service.loadToDoItemAssignees(r.Context(), list, band.BandID, listItems, members); err != nil {
		slog.Error(
			"unable to load to-do item assignees",
			"error", err,
		)
		http.Error(w, "Unable to load to-do item assignees", http.StatusInternalServerError)
		return
	}
	list.Items = listItems

	data := models.ToDoListPage{
		CSRFToken: csrf.Token(r),
		BackURL:   pages.InternalBackURL(r.URL.Query().Get("return"), "/todos"),
		View:      models.TodoViewActive,
		User:      user,
		Band:      band,
		List:      list,
		Songs:     songs,
		Setlists:  setlists,
		Events:    events,
		Members:   members,
	}

	err = h.tmpl.ExecuteTemplate(w, "todo.html", data)
	if err != nil {
		slog.Error(
			"unable to load todo.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
	}
}

func (h *Handler) Completed(w http.ResponseWriter, r *http.Request) {
	log.Print("- HandlerToDoListPageCompleted")

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	user := authCtx.User
	band := authCtx.CurrentBand

	todoListID := r.URL.Query().Get("todo-id")

	list, err := h.service.store.getListByID(r.Context(), todoListID, band.BandID, user.UserID)
	if errors.Is(err, database.ErrTodoListNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error(
			"unable to get todo list",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"list_id", list.ToDoListID,
			"error", err,
		)
		http.Error(w, "Unable to load todo list", http.StatusInternalServerError)
		return
	}

	listItems, err := h.service.store.getCompletedItemsByListID(r.Context(), list.ToDoListID)
	if err != nil {
		slog.Error(
			"unable to get todo list items",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"list_id", list.ToDoListID,
			"error", err,
		)
		http.Error(w, "Unable to load todo list", http.StatusInternalServerError)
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

	if err := h.service.loadToDoItemAssignees(r.Context(), list, band.BandID, listItems, members); err != nil {
		slog.Error(
			"unable to load to-do item assignees",
			"error", err,
		)
		http.Error(w, "Unable to load to-do item assignees", http.StatusInternalServerError)
		return
	}
	list.Items = listItems

	data := models.ToDoListPage{
		CSRFToken: csrf.Token(r),
		BackURL:   pages.InternalBackURL(r.URL.Query().Get("return"), "/todos"),
		View:      models.TodoViewCompleted,
		User:      user,
		Band:      band,
		List:      list,
		Songs:     songs,
		Setlists:  setlists,
		Events:    events,
		Members:   members,
	}

	err = h.tmpl.ExecuteTemplate(w, "todo.html", data)
	if err != nil {
		slog.Error(
			"unable to load todo.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
	}
}

func (s Service) loadToDoItemAssignees(
	ctx context.Context,
	list models.ToDoList,
	bandID string,
	items []models.ToDoItem,
	members []models.User,
) error {
	if list.UserID != nil {
		for i := range items {
			items[i].AssigneeIDs = map[string]bool{*list.UserID: true}
			items[i].AssigneeLabel = "Personal"
		}
		return nil
	}
	assigneesByItem, err := s.store.getItemAssigneesByListID(ctx, list.ToDoListID, bandID)
	if err != nil {
		return err
	}
	for i := range items {
		items[i].AssigneeIDs = assigneesByItem[items[i].ItemID]
		items[i].AssigneeLabel = todoAssigneeLabel(items[i].AssigneeIDs, members)
	}
	return nil
}
