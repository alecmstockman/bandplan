package todos

import (
	"bandplan/internal/analytics"
	"bandplan/internal/auth"
	"bandplan/internal/database"
	"bandplan/internal/helpers"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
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

	"github.com/gorilla/csrf"
)

func (h *Handler) ItemAdd(w http.ResponseWriter, r *http.Request) {
	log.Print("- HandlerToDoItemAdd")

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

	list, err := h.service.store.getListByID(r.Context(), listID, band.BandID, user.UserID)
	if errors.Is(err, database.ErrTodoListNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load to do list", http.StatusInternalServerError)
		return
	}
	if list.BandID != nil && !user.Permissions.CreateTodos {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	name := strings.TrimSpace(r.FormValue("todo-item-name"))
	if name == "" {
		http.Error(w, "To do item name is required", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(name) > 120 {
		http.Error(w, "To do item name is too long", http.StatusBadRequest)
		return
	}

	dueDate, dueTime, dueTimezone, err := helpers.ParseOptionalDueFields(
		strings.TrimSpace(r.FormValue("todo-item-due-date")),
		strings.TrimSpace(r.FormValue("todo-item-due-time")),
		strings.TrimSpace(r.FormValue("todo-item-due-timezone")),
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	optionalValue := func(field string) *string {
		value := strings.TrimSpace(r.FormValue(field))
		if value == "" || value == "none" {
			return nil
		}
		return &value
	}

	item := models.ToDoItem{
		ToDoListID:  listID,
		Name:        name,
		Body:        strings.TrimSpace(r.FormValue("todo-item-description")),
		SongID:      optionalValue("todo-item-song"),
		SetlistID:   optionalValue("todo-item-setlist"),
		EventID:     optionalValue("todo-item-event"),
		DueDate:     dueDate,
		DueTime:     dueTime,
		DueTimezone: dueTimezone,
		CreatedBy:   user.UserID,
		UpdatedBy:   user.UserID,
	}

	assigneeIDs := postedBandItemAssignees(r, list)
	itemID, err := h.service.store.createItem(
		r.Context(),
		item,
		band.BandID,
		user.UserID,
		assigneeIDs,
	)
	if errors.Is(err, ErrInvalidTodoItemReferences) {
		http.Error(w, "Invalid to do item selection", http.StatusBadRequest)
		return
	}
	if err != nil {
		slog.Error(
			"unable to create todo item",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"list_id", listID,
			"error", err,
		)
		http.Error(w, "Unable to create to do item", http.StatusInternalServerError)
		return
	}

	parentType := "todo_list"
	notif := models.Notification{
		BandID:     &band.BandID,
		UserID:     user.UserID,
		Type:       models.NotificationTaskAssigned,
		ItemID:     itemID,
		Body:       models.NotifBodyTaskAssigned,
		Message:    &item.Name,
		ParentID:   &list.ToDoListID,
		ParentType: &parentType,
		ParentName: list.Name,
		DueDate:    item.DueDate,
		CreatedBy:  user.UserID,
	}

	if list.BandID != nil && len(assigneeIDs) > 0 {
		recipientIDs, err := h.service.notifications.CreateMemberNotifications(r.Context(), notif, assigneeIDs)
		if err != nil {
			slog.Error(
				"unable to create notification",
				"request_id", requestlog.GetRequestID(r.Context()),
				"type", notif.Type,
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
					_, err := h.service.notifications.SendPushToUser(ctx, band.BandID, userID, models.PushTaskAssigned, listID)
					if err != nil {
						slog.Warn(
							"unable to send task assignment push",
							"user_id", userID,
							"error", err,
						)
					}
				}
			}(recipientIDs)
		}
	} else if list.BandID != nil {
		recipientIDs, err := h.service.notifications.CreateBandNotification(r.Context(), notif)
		if err != nil {
			slog.Error(
				"unable to create notification",
				"request_id", requestlog.GetRequestID(r.Context()),
				"type", notif.Type,
				"error", err,
			)
		} else if h.service.hub != nil {
			for _, recipientID := range recipientIDs {
				h.service.hub.PublishNotification(band.BandID, recipientID)
			}
		}

		go func(userIDs []string) {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()

			for _, userID := range userIDs {
				_, err := h.service.notifications.SendPushToUser(ctx, band.BandID, userID, models.PushTaskAssigned, listID)
				if err != nil {
					slog.Warn(
						"unable to send task assignment push",
						"user_id", userID,
						"error", err,
					)
				}
			}
		}(recipientIDs)
	}

	redirectURL := "/todo?todo-id=" + url.QueryEscape(listID) + "&toast=todo-task-created"
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

func (h *Handler) ItemPage(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	itemID := strings.TrimSpace(r.URL.Query().Get("item-id"))
	listID := strings.TrimSpace(r.URL.Query().Get("list-id"))
	if itemID == "" || listID == "" {
		http.Error(w, "To do item and list are required", http.StatusBadRequest)
		return
	}

	item, err := h.service.store.getItemByID(
		r.Context(),
		itemID,
		listID,
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
	)
	if errors.Is(err, ErrTodoItemNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error(
			"unable to get todo item page",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"item_id", itemID,
			"list_id", listID,
			"error", err,
		)
		http.Error(w, "Unable to load todo item", http.StatusInternalServerError)
		return
	}

	data, err := h.service.loadToDoItemPageData(r, authCtx.User, authCtx.CurrentBand, item)
	if err != nil {
		slog.Error(
			"unable to load todo item page data",
			"request_id", requestlog.GetRequestID(r.Context()),
			"item_id", itemID,
			"list_id", listID,
			"error", err,
		)
		http.Error(w, "Unable to load todo item", http.StatusInternalServerError)
		return
	}

	data.Notifications, err = database.NotifTableGetNotificationsByUserID(
		r.Context(),
		h.service.store.db,
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
	)
	if err != nil {
		slog.Error(
			"unable to load notifications",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		return
	}

	if r.URL.Query().Get("return") == "calendar" {
		data.BackURL = "/calendar"
		data.ReturnTo = "calendar"
	}
	itemPageQuery := url.Values{}
	itemPageQuery.Set("item-id", item.ItemID)
	itemPageQuery.Set("list-id", item.ToDoListID)
	if data.ReturnTo == "calendar" {
		itemPageQuery.Set("return", "calendar")
	}
	data.RelatedReturnURL = "/todo/item/page?" + itemPageQuery.Encode()

	if err := h.tmpl.ExecuteTemplate(w, "todo-item.html", data); err != nil {
		slog.Error(
			"unable to execute todo-item.html",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
	}
}

func (h *Handler) ItemEdit(w http.ResponseWriter, r *http.Request) {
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

	listID := strings.TrimSpace(r.FormValue("todo-id"))
	itemID := strings.TrimSpace(r.FormValue("todo-item-id"))
	if listID == "" || itemID == "" {
		http.Error(w, "To do item and list are required", http.StatusBadRequest)
		return
	}

	item, err := h.service.store.getItemByID(
		r.Context(),
		itemID,
		listID,
		band.BandID,
		user.UserID,
	)
	if errors.Is(err, ErrTodoItemNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error(
			"unable to get todo item",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"item_id", itemID,
			"list_id", listID,
			"error", err,
		)
		http.Error(w, "Unable to load todo item", http.StatusInternalServerError)
		return
	}

	list, err := h.service.store.getListByID(r.Context(), listID, band.BandID, user.UserID)
	if errors.Is(err, database.ErrTodoListNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load to do list", http.StatusInternalServerError)
		return
	}
	if list.BandID != nil && !user.Permissions.EditTodos {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	data, err := h.service.loadToDoItemPageData(r, user, band, item)
	if err != nil {
		slog.Error(
			"unable to load todo item edit data",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"item_id", itemID,
			"list_id", listID,
			"error", err,
		)
		http.Error(w, "Unable to load todo item", http.StatusInternalServerError)
		return
	}
	switch r.FormValue("return") {
	case "task-page", "task-page-calendar":
		data.ReturnTo = r.FormValue("return")
	}

	err = h.tmpl.ExecuteTemplate(w, "todo_item_edit", data)
	if err != nil {
		slog.Error(
			"unable to execute todo_item_edit template",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"error", err,
		)
	}
}

func (h *Handler) ItemUpdate(w http.ResponseWriter, r *http.Request) {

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

	itemID := strings.TrimSpace(r.FormValue("todo-item-id"))
	if itemID == "" {
		http.Error(w, "To do item is required", http.StatusBadRequest)
		return
	}

	listID := strings.TrimSpace(r.FormValue("todo-list-id"))
	if listID == "" {
		http.Error(w, "To do list is required", http.StatusBadRequest)
		return
	}

	name := strings.TrimSpace(r.FormValue("todo-item-name"))
	if name == "" {
		http.Error(w, "To do item name is required", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(name) > 120 {
		http.Error(w, "To do item name is too long", http.StatusBadRequest)
		return
	}

	var completion *bool
	switch r.PostForm.Get("todo-item-status") {
	case "":
	case "true":
		value := true
		completion = &value
	case "false":
		value := false
		completion = &value
	default:
		http.Error(w, "Invalid task status", http.StatusBadRequest)
		return
	}

	dueDate, dueTime, dueTimezone, err := helpers.ParseOptionalDueFields(
		strings.TrimSpace(r.FormValue("todo-item-due-date")),
		strings.TrimSpace(r.FormValue("todo-item-due-time")),
		strings.TrimSpace(r.FormValue("todo-item-due-timezone")),
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	list, err := h.service.store.getListByID(r.Context(), listID, band.BandID, user.UserID)
	if errors.Is(err, database.ErrTodoListNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load to do list", http.StatusInternalServerError)
		return
	}
	if list.BandID != nil && !user.Permissions.EditTodos {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	previousTask, err := h.service.store.getItemByID(r.Context(), itemID, listID, authCtx.CurrentBand.BandID, authCtx.User.UserID)
	if err != nil {
		slog.Error(
			"unable to load previous task information",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}
	previousAssigneeIDs, err := h.service.todoItemAssigneeIDs(r.Context(), list, itemID, band.BandID)
	if err != nil {
		slog.Error(
			"unable to load previous task assignees",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load task assignees", http.StatusInternalServerError)
		return
	}
	previousTask.AssigneeIDs = previousAssigneeIDs

	optionalValue := func(field string) *string {
		value := strings.TrimSpace(r.FormValue(field))
		if value == "" || value == "none" {
			return nil
		}
		return &value
	}

	item := models.ToDoItem{
		ItemID:      itemID,
		ToDoListID:  listID,
		Name:        name,
		Body:        strings.TrimSpace(r.FormValue("todo-item-description")),
		SongID:      optionalValue("todo-item-song"),
		SetlistID:   optionalValue("todo-item-setlist"),
		EventID:     optionalValue("todo-item-event"),
		DueDate:     dueDate,
		DueTime:     dueTime,
		DueTimezone: dueTimezone,
		UpdatedBy:   authCtx.User.UserID,
	}

	assigneeIDs := postedBandItemAssignees(r, list)
	updatedItem, err := h.service.store.updateItem(
		r.Context(),
		item,
		authCtx.CurrentBand.BandID,
		authCtx.User.UserID,
		completion,
		assigneeIDs,
	)
	if errors.Is(err, ErrTodoItemNotFound) {
		http.NotFound(w, r)
		return
	}
	if errors.Is(err, ErrInvalidTodoItemReferences) {
		http.Error(w, "Invalid to do item selection", http.StatusBadRequest)
		return
	}
	if err != nil {
		slog.Error(
			"unable to update todo item",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"item_id", itemID,
			"list_id", listID,
			"error", err,
		)
		http.Error(w, "Unable to update to do item", http.StatusInternalServerError)
		return
	}

	var notifBody models.NotificationBody
	var notifType models.NotificationType

	assignmentsChanged := !assigneeMapsEqual(previousTask.AssigneeIDs, updatedItem.AssigneeIDs)
	if !assignmentsChanged {
		notifBody = models.NotifBodyTaskUpdated
		notifType = models.NotificationTaskUpdated
	} else {
		notifBody = models.NotifBodyTaskAssigned
		notifType = models.NotificationTaskAssigned
	}

	parentType := "todo_list"
	notification := models.Notification{
		BandID:     &band.BandID,
		Type:       notifType,
		ItemID:     updatedItem.ItemID,
		Body:       notifBody,
		Message:    &updatedItem.Name,
		ParentID:   &list.ToDoListID,
		ParentType: &parentType,
		ParentName: list.Name,
		DueDate:    updatedItem.DueDate,
		CreatedBy:  user.UserID,
	}

	if list.BandID != nil && len(assigneeIDs) > 0 {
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
					h.service.hub.PublishNotification(authCtx.CurrentBand.BandID, recipientID)
				}
			}

			if assignmentsChanged {
				go func(userIDs []string) {
					ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
					defer cancel()

					for _, userID := range userIDs {
						_, err := h.service.notifications.SendPushToUser(ctx, band.BandID, userID, models.PushTaskAssigned, listID)
						if err != nil {
							slog.Warn(
								"unable to send task assignment push",
								"user_id", userID,
								"error", err,
							)
						}
					}
				}(recipientIDs)
			}
		}
	}

	switch r.PostForm.Get("return") {
	case "task-page", "task-page-calendar":
		query := url.Values{}
		query.Set("item-id", itemID)
		query.Set("list-id", listID)
		if r.PostForm.Get("return") == "task-page-calendar" {
			query.Set("return", "calendar")
		}
		redirectURL := "/todo/item/page?" + query.Encode()
		if r.Header.Get("HX-Request") == "true" {
			w.Header().Set("HX-Redirect", redirectURL)
			w.WriteHeader(http.StatusOK)
		} else {
			http.Redirect(w, r, redirectURL, http.StatusSeeOther)
		}
		return
	}

	if completion != nil || r.Header.Get("HX-Request") != "true" {
		listPath := "/todo"
		if completion != nil && updatedItem.IsComplete {
			listPath = "/todo/completed"
		}
		redirectURL := listPath + "?todo-id=" + url.QueryEscape(listID)
		if r.Header.Get("HX-Request") == "true" {
			w.Header().Set("HX-Redirect", redirectURL)
			w.WriteHeader(http.StatusOK)
		} else {
			http.Redirect(w, r, redirectURL, http.StatusSeeOther)
		}
		return
	}

	data, err := h.service.loadToDoItemPageData(r, authCtx.User, authCtx.CurrentBand, updatedItem)
	if err != nil {
		slog.Error(
			"unable to load updated todo item data",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"item_id", itemID,
			"list_id", listID,
			"error", err,
		)
		http.Error(w, "Unable to load updated to do item", http.StatusInternalServerError)
		return
	}

	if err := h.tmpl.ExecuteTemplate(w, "todo_item_update", data); err != nil {
		slog.Error(
			"unable to execute todo_item_update template",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"item_id", itemID,
			"list_id", listID,
			"error", err,
		)
	}
}

func (h *Handler) ItemDelete(w http.ResponseWriter, r *http.Request) {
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

	todoItemID := strings.TrimSpace(r.FormValue("item-id"))
	todoListID := strings.TrimSpace(r.FormValue("list-id"))
	if todoItemID == "" || todoListID == "" {
		http.Error(w, "Item ID and list ID are required", http.StatusBadRequest)
		return
	}

	list, err := h.service.store.getListByID(r.Context(), todoListID, band.BandID, user.UserID)
	if errors.Is(err, database.ErrTodoListNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load to do list", http.StatusInternalServerError)
		return
	}
	if list.BandID != nil && !user.Permissions.DeleteTodos {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	err = h.service.store.deleteItem(r.Context(), todoItemID, todoListID, band.BandID, user.UserID)
	if err != nil {
		if errors.Is(err, ErrTodoItemNotFound) {
			http.NotFound(w, r)
			return
		}
		slog.Error(
			"unable to delete to-do item",
			"request_id", requestlog.GetRequestID(r.Context()),
			"item_id", todoItemID,
			"error", err,
		)
		http.Error(w, "Unable to delete item", http.StatusInternalServerError)
		return
	}

	if r.Header.Get("HX-Request") == "true" && r.FormValue("return") == "list-row" {
		w.WriteHeader(http.StatusOK)
		return
	}

	redirectURL := "/todo?todo-id=" + url.QueryEscape(todoListID)
	if r.FormValue("return") == "calendar" {
		redirectURL = "/calendar"
	}
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

func (h *Handler) ItemComplete(w http.ResponseWriter, r *http.Request) {
	h.setToDoItemCompletion(w, r, true)
}

func (h *Handler) ItemReopen(w http.ResponseWriter, r *http.Request) {
	h.setToDoItemCompletion(w, r, false)
}

func (h *Handler) setToDoItemCompletion(w http.ResponseWriter, r *http.Request, complete bool) {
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

	todoItemID := strings.TrimSpace(r.URL.Query().Get("item-id"))
	todoListID := strings.TrimSpace(r.URL.Query().Get("list-id"))
	if todoItemID == "" || todoListID == "" {
		http.Error(w, "Item ID and list ID are required", http.StatusBadRequest)
		return
	}

	list, err := h.service.store.getListByID(r.Context(), todoListID, band.BandID, user.UserID)
	if errors.Is(err, database.ErrTodoListNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load to do list", http.StatusInternalServerError)
		return
	}
	if list.BandID != nil && !user.Permissions.EditTodos {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	err = h.service.store.setItemCompletion(r.Context(), todoItemID, todoListID, band.BandID, user.UserID, complete)
	if err != nil {
		if errors.Is(err, ErrTodoItemNotFound) {
			http.NotFound(w, r)
			return
		}
		slog.Error(
			"unable to update to-do item completion",
			"request_id", requestlog.GetRequestID(r.Context()),
			"item_id", todoItemID,
			"error", err,
		)
		http.Error(w, "Unable to update task status", http.StatusInternalServerError)
		return
	}

	if complete {
		analytics.Capture(r.Context(), "todo_item_completed", map[string]any{
			"band_id":      band.BandID,
			"todo_list_id": todoListID,
			"todo_item_id": todoItemID,
			"is_personal":  list.UserID != nil,
		})
	}

	redirectURL := "/todo?todo-id=" + url.QueryEscape(todoListID)
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

func (s Service) loadToDoItemPageData(r *http.Request, user models.User, band models.Band, item models.ToDoItem) (models.ToDoItemPage, error) {
	list, err := s.store.getListByID(r.Context(), item.ToDoListID, band.BandID, user.UserID)
	if err != nil {
		return models.ToDoItemPage{}, fmt.Errorf("load task list: %w", err)
	}

	songs, err := database.SongsTableGetSongNameAndID(r.Context(), s.store.db, band.BandID, user.UserID)
	if err != nil {
		return models.ToDoItemPage{}, fmt.Errorf("load song options: %w", err)
	}

	setlists, err := database.SetlistsTableGetSetlistNamesAndIDs(r.Context(), s.store.db, band.BandID, user.UserID)
	if err != nil {
		return models.ToDoItemPage{}, fmt.Errorf("load setlist options: %w", err)
	}

	events, err := database.EventsTableGetEventNameAndID(r.Context(), s.store.db, band.BandID, user.UserID)
	if err != nil {
		return models.ToDoItemPage{}, fmt.Errorf("load event options: %w", err)
	}

	members, err := database.BandMembersGetMemberNameAndID(r.Context(), s.store.db, band.BandID, user.UserID)
	if err != nil {
		return models.ToDoItemPage{}, fmt.Errorf("load band member options: %w", err)
	}
	assigneeIDs, err := s.todoItemAssigneeIDs(r.Context(), list, item.ItemID, band.BandID)
	if err != nil {
		return models.ToDoItemPage{}, fmt.Errorf("load task assignees: %w", err)
	}
	item.AssigneeIDs = assigneeIDs
	item.AssigneeLabel = todoAssigneeLabel(assigneeIDs, members)

	return models.ToDoItemPage{
		IsPersonalList:   list.UserID != nil,
		CSRFToken:        csrf.Token(r),
		BackURL:          "/todo?todo-id=" + url.QueryEscape(item.ToDoListID),
		RelatedReturnURL: "/todo?todo-id=" + url.QueryEscape(item.ToDoListID),
		User:             user,
		Band:             band,
		Item:             item,
		AssigneeIDs:      assigneeIDs,
		Songs:            songs,
		Setlists:         setlists,
		Events:           events,
		Members:          members,
	}, nil
}

func (s Service) todoItemAssigneeIDs(ctx context.Context, list models.ToDoList, itemID, bandID string) (map[string]bool, error) {
	if list.UserID != nil {
		return map[string]bool{*list.UserID: true}, nil
	}
	return s.store.getItemAssigneeIDs(ctx, itemID, bandID)
}

func postedBandItemAssignees(r *http.Request, list models.ToDoList) []string {
	if list.BandID == nil {
		return nil
	}
	assigneeIDs := []string{}
	seenAssigneeIDs := make(map[string]bool)
	for _, rawAssigneeID := range r.PostForm["todo-item-assignee-user-id"] {
		assigneeID := strings.TrimSpace(rawAssigneeID)
		if assigneeID == "" || seenAssigneeIDs[assigneeID] {
			continue
		}
		seenAssigneeIDs[assigneeID] = true
		assigneeIDs = append(assigneeIDs, assigneeID)
	}
	return assigneeIDs
}

func assigneeMapsEqual(left, right map[string]bool) bool {
	if len(left) != len(right) {
		return false
	}
	for assigneeID := range left {
		if !right[assigneeID] {
			return false
		}
	}
	return true
}

func todoAssigneeLabel(assigneeIDs map[string]bool, members []models.User) string {
	if len(assigneeIDs) == 0 {
		return "Band"
	}
	if len(assigneeIDs) > 1 {
		return fmt.Sprintf("%d members", len(assigneeIDs))
	}
	for _, member := range members {
		if assigneeIDs[member.UserID] {
			return member.DisplayName
		}
	}
	return "Unavailable"
}
