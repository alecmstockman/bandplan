package todos

import (
	"bandplan/internal/auth"
	"bandplan/internal/database"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/gorilla/csrf"
)

func readItemWriteInput(r *http.Request, itemID, listID, name string) itemWriteInput {
	optionalValue := func(field string) *string {
		value := strings.TrimSpace(r.FormValue(field))
		if value == "" || value == "none" {
			return nil
		}
		return &value
	}

	return itemWriteInput{
		item: models.ToDoItem{
			ItemID:     itemID,
			ToDoListID: listID,
			Name:       name,
			Body:       strings.TrimSpace(r.FormValue("todo-item-description")),
			SongID:     optionalValue("todo-item-song"),
			SetlistID:  optionalValue("todo-item-setlist"),
			EventID:    optionalValue("todo-item-event"),
		},
		assigneeIDs: r.PostForm["todo-item-assignee-user-id"],
		dueDate:     strings.TrimSpace(r.FormValue("todo-item-due-date")),
		dueTime:     strings.TrimSpace(r.FormValue("todo-item-due-time")),
		dueTimezone: strings.TrimSpace(r.FormValue("todo-item-due-timezone")),
	}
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

	data, err := h.service.loadItemDetail(r.Context(), itemPageInput{
		itemID: itemID,
		listID: listID,
		band:   authCtx.CurrentBand,
		user:   authCtx.User,
	})
	if errors.Is(err, ErrTodoItemNotFound) {
		http.NotFound(w, r)
		return
	}
	if errors.Is(err, errLoadTodoNotifications) {
		slog.Error(
			"unable to load notifications",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		return
	}
	if err != nil {
		slog.Error(
			"unable to load todo item page data",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"item_id", itemID,
			"list_id", listID,
			"error", err,
		)
		http.Error(w, "Unable to load todo item", http.StatusInternalServerError)
		return
	}

	data.CSRFToken = csrf.Token(r)

	if r.URL.Query().Get("return") == "calendar" {
		data.BackURL = "/calendar"
		data.ReturnTo = "calendar"
	}

	itemPageQuery := url.Values{}
	itemPageQuery.Set("item-id", data.Item.ItemID)
	itemPageQuery.Set("list-id", data.Item.ToDoListID)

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

func (h *Handler) ItemAdd(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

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

	name := strings.TrimSpace(r.FormValue("todo-item-name"))
	if name == "" {
		http.Error(w, "To do item name is required", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(name) > 120 {
		http.Error(w, "To do item name is too long", http.StatusBadRequest)
		return
	}

	input := readItemWriteInput(r, "", listID, name)
	err = h.service.itemAdd(r.Context(), authCtx.User, authCtx.CurrentBand, input)
	var dueErr invalidTodoItemDueFields
	switch {
	case err == nil:
		redirectURL := "/todo?todo-id=" + url.QueryEscape(listID) + "&toast=todo-task-created"
		http.Redirect(w, r, redirectURL, http.StatusSeeOther)
	case errors.Is(err, database.ErrTodoListNotFound):
		http.NotFound(w, r)
	case errors.Is(err, errLoadTodoItemList):
		http.Error(w, "Unable to load to do list", http.StatusInternalServerError)
	case errors.Is(err, errCreateTodoItemForbidden):
		http.Error(w, "Forbidden", http.StatusForbidden)
	case errors.As(err, &dueErr):
		http.Error(w, dueErr.Error(), http.StatusBadRequest)
	case errors.Is(err, ErrInvalidTodoItemReferences):
		http.Error(w, "Invalid to do item selection", http.StatusBadRequest)
	default:
		slog.Error(
			"unable to create todo item",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"user_id", authCtx.User.UserID,
			"list_id", listID,
			"error", err,
		)
		http.Error(w, "Unable to create to do item", http.StatusInternalServerError)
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

	listID := strings.TrimSpace(r.FormValue("todo-id"))
	itemID := strings.TrimSpace(r.FormValue("todo-item-id"))
	if listID == "" || itemID == "" {
		http.Error(w, "To do item and list are required", http.StatusBadRequest)
		return
	}

	data, err := h.service.loadItemEdit(r.Context(), itemPageInput{
		itemID: itemID,
		listID: listID,
		user:   authCtx.User,
		band:   authCtx.CurrentBand,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrTodoItemNotFound), errors.Is(err, database.ErrTodoListNotFound):
			http.NotFound(w, r)
		case errors.Is(err, errLoadTodoItemList):
			http.Error(w, "Unable to load to do list", http.StatusInternalServerError)
		case errors.Is(err, errUpdateTodoItemForbidden):
			http.Error(w, "Forbidden", http.StatusForbidden)
		default:
			slog.Error(
				"unable to load todo item edit data",
				"request_id", requestlog.GetRequestID(r.Context()),
				"path", r.URL.Path,
				"item_id", itemID,
				"list_id", listID,
				"error", err,
			)
			http.Error(w, "Unable to load todo item", http.StatusInternalServerError)
		}
		return
	}
	data.CSRFToken = csrf.Token(r)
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

	input := readItemWriteInput(r, itemID, listID, name)
	updatedItem, list, err := h.service.itemUpdate(r.Context(), user, band, input, completion)
	if err != nil {
		var dueErr invalidTodoItemDueFields
		switch {
		case errors.As(err, &dueErr):
			http.Error(w, dueErr.Error(), http.StatusBadRequest)
		case errors.Is(err, database.ErrTodoListNotFound):
			http.NotFound(w, r)
		case errors.Is(err, errLoadTodoItemList):
			http.Error(w, "Unable to load to do list", http.StatusInternalServerError)
		case errors.Is(err, errUpdateTodoItemForbidden):
			http.Error(w, "Forbidden", http.StatusForbidden)
		case errors.Is(err, ErrTodoItemNotFound) && !errors.Is(err, errLoadPreviousTodoItem):
			http.NotFound(w, r)
		case errors.Is(err, ErrInvalidTodoItemReferences):
			http.Error(w, "Invalid to do item selection", http.StatusBadRequest)
		default:
			slog.Error(
				"unable to update todo item",
				"request_id", requestlog.GetRequestID(r.Context()),
				"path", r.URL.Path,
				"item_id", itemID,
				"list_id", listID,
				"error", err,
			)
			message := "Unable to update to do item"
			switch {
			case errors.Is(err, errLoadPreviousTodoItem):
				message = "Unable to load authenticated user"
			case errors.Is(err, errLoadPreviousTodoAssignees):
				message = "Unable to load task assignees"
			}
			http.Error(w, message, http.StatusInternalServerError)
		}
		return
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

	data, err := h.service.loadItemPageData(r.Context(), user, band, updatedItem, list)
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
	data.CSRFToken = csrf.Token(r)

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

	err = h.service.itemDelete(r.Context(), authCtx.User, authCtx.CurrentBand, todoItemID, todoListID)
	if err != nil {
		switch {
		case errors.Is(err, database.ErrTodoListNotFound), errors.Is(err, ErrTodoItemNotFound):
			http.NotFound(w, r)
		case errors.Is(err, errLoadTodoItemList):
			http.Error(w, "Unable to load to do list", http.StatusInternalServerError)
		case errors.Is(err, errDeleteTodoItemForbidden):
			http.Error(w, "Forbidden", http.StatusForbidden)
		default:
			slog.Error(
				"unable to delete to-do item",
				"request_id", requestlog.GetRequestID(r.Context()),
				"item_id", todoItemID,
				"error", err,
			)
			http.Error(w, "Unable to delete item", http.StatusInternalServerError)
		}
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

	todoItemID := strings.TrimSpace(r.URL.Query().Get("item-id"))
	todoListID := strings.TrimSpace(r.URL.Query().Get("list-id"))
	if todoItemID == "" || todoListID == "" {
		http.Error(w, "Item ID and list ID are required", http.StatusBadRequest)
		return
	}

	err = h.service.setItemCompletion(r.Context(), authCtx.User, authCtx.CurrentBand, todoItemID, todoListID, complete)
	if err != nil {
		switch {
		case errors.Is(err, ErrTodoItemNotFound), errors.Is(err, database.ErrTodoListNotFound):
			http.NotFound(w, r)
		case errors.Is(err, errLoadTodoItemList):
			http.Error(w, "Unable to load to do list", http.StatusInternalServerError)
		case errors.Is(err, errUpdateTodoItemForbidden):
			http.Error(w, "Forbidden", http.StatusForbidden)
		default:
			slog.Error(
				"unable to update to-do item completion",
				"request_id", requestlog.GetRequestID(r.Context()),
				"item_id", todoItemID,
				"error", err,
			)
			http.Error(w, "Unable to update task status", http.StatusInternalServerError)
		}
		return
	}

	redirectURL := "/todo?todo-id=" + url.QueryEscape(todoListID)
	if complete && r.URL.Query().Get("return") == "home" {
		redirectURL = "/home"
		if r.Header.Get("HX-Request") == "true" {
			redirectURL = "/home?section=tasks"
		}
	}
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}
