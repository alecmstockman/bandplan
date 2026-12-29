package todos

import (
	"bandplan/internal/auth"
	"bandplan/internal/database"
	"bandplan/internal/helpers"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"bandplan/internal/pages"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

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

	data, err := h.service.listsPage(r.Context(), authCtx.CurrentBand, authCtx.User)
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
			"unable to load todo lists page data",
			"request_id", requestlog.GetRequestID(r.Context()),
			"path", r.URL.Path,
			"user_id", authCtx.User.UserID,
			"band_id", authCtx.CurrentBand.BandID,
			"error", err,
		)
		http.Error(w, "Unable to load todo lists page", http.StatusInternalServerError)
		return
	}
	data.CSRFToken = csrf.Token(r)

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

func (h *Handler) ListCreate(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	data, err := h.service.listCreate(r.Context(), authCtx.CurrentBand, authCtx.User)
	if err != nil {
		slog.Error(
			"unable to load notifications",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		return
	}

	data.CSRFToken = csrf.Token(r)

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
		Name:        name,
		Description: &description,
		DueDate:     dueDate,
		DueTime:     dueTime,
		DueTimezone: dueTimezone,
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

	err = h.service.listAdd(r.Context(), authCtx.User, authCtx.CurrentBand, newToDoList, r.PostForm["todo-assignee-user-id"])
	if errors.Is(err, errCreateTodoListForbidden) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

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

	data, err := h.service.listEdit(r.Context(), authCtx.User, authCtx.CurrentBand, listID)
	if err != nil {
		logger := slog.With("request_id", requestlog.GetRequestID(r.Context()), "list_id", listID)
		switch {
		case errors.Is(err, database.ErrTodoListNotFound):
			http.NotFound(w, r)
		case errors.Is(err, errEditTodoListForbidden):
			http.Error(w, "Forbidden", http.StatusForbidden)
		case errors.Is(err, errLoadTodoNotifications):
			logger.ErrorContext(r.Context(), "unable to load notifications", "error", err)
			http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		case errors.Is(err, errLoadTodoListAssignments):
			logger.ErrorContext(r.Context(), "unable to get to-do list assignees", "error", err)
			http.Error(w, "Unable to load to-do list assignees", http.StatusInternalServerError)
		default:
			logger.ErrorContext(r.Context(), "unable to get todo list for editing", "path", r.URL.Path, "error", err)
			http.Error(w, "Unable to load to do list", http.StatusInternalServerError)
		}
		return
	}
	data.CSRFToken = csrf.Token(r)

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

	err = h.service.listUpdate(r.Context(), authCtx.User, authCtx.CurrentBand, updatedList, r.PostForm["todo-assignee-user-id"])
	if errors.Is(err, errEditTodoListForbidden) || errors.Is(err, errCreateTodoListForbidden) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	if errors.Is(err, database.ErrTodoListNotFound) {
		if !errors.Is(err, errLoadTodoList) {
			slog.Error(
				"todo list not found",
				"request_id", requestlog.GetRequestID(r.Context()),
				"error", err,
			)
		}
		http.NotFound(w, r)
		return
	}
	if errors.Is(err, errLoadTodoList) {
		slog.Error(
			"unable to load todo list for update",
			"request_id", requestlog.GetRequestID(r.Context()),
			"list_id", listID,
			"error", err,
		)
		http.Error(w, "Unable to update to do list", http.StatusInternalServerError)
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

	err = h.service.listDelete(r.Context(), authCtx.User, authCtx.CurrentBand, listID)
	if err != nil {
		switch {
		case errors.Is(err, database.ErrTodoListNotFound):
			http.NotFound(w, r)
		case errors.Is(err, errLoadTodoList):
			http.Error(w, "Unable to load to do list", http.StatusInternalServerError)
		case errors.Is(err, errDeleteTodoListForbidden):
			http.Error(w, "Forbidden", http.StatusForbidden)
		case errors.Is(err, ErrPrimaryTodoList):
			http.Error(w, "Primary to do lists cannot be deleted", http.StatusForbidden)
		default:
			slog.Error(
				"unable to delete todo list",
				"request_id", requestlog.GetRequestID(r.Context()),
				"path", r.URL.Path,
				"list_id", listID,
				"error", err,
			)
			http.Error(w, "Unable to delete to do list", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/todos", http.StatusSeeOther)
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

	data, err := h.service.listInfo(r.Context(), authCtx.User, authCtx.CurrentBand, listID)
	if err != nil {
		var lookupErr *todoListInfoLookupError
		switch {
		case errors.Is(err, database.ErrTodoListNotFound):
			http.NotFound(w, r)
		case errors.Is(err, errLoadTodoNotifications):
			http.Error(w, "Unable to load notifications", http.StatusInternalServerError)
		case errors.As(err, &lookupErr):
			http.Error(w, "Unable to load "+lookupErr.resource, http.StatusInternalServerError)
		default:
			slog.Error("unable to load to-do list info", "error", err)
			http.Error(w, "Unable to load to do list", http.StatusInternalServerError)
		}
		return
	}

	returnTo := pages.InternalBackURL(r.URL.Query().Get("return"), "/todos")
	query := url.Values{"todo-id": {listID}, "return": {returnTo}}.Encode()
	data.BackURL = "/todo?" + query
	data.RelatedReturnURL = "/todo/info?" + query

	if err := h.tmpl.ExecuteTemplate(w, "todo-info.html", data); err != nil {
		slog.Error(
			"unable to render to-do list info",
			"error", err,
		)
		http.Error(w, "Unable to load to do list info", http.StatusInternalServerError)
	}
}

func (h *Handler) All(w http.ResponseWriter, r *http.Request) {
	h.renderTodoList(w, r, TodoViewAll)
}

func (h *Handler) Active(w http.ResponseWriter, r *http.Request) {
	h.renderTodoList(w, r, TodoViewActive)
}

func (h *Handler) Completed(w http.ResponseWriter, r *http.Request) {
	h.renderTodoList(w, r, TodoViewCompleted)
}

func (h *Handler) renderTodoList(w http.ResponseWriter, r *http.Request, view TodoListView) {
	ctx := r.Context()
	authCtx, err := auth.FromContext(ctx)
	if err != nil {
		slog.Error("unable to load auth context",
			"request_id", requestlog.GetRequestID(ctx),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	query := r.URL.Query()
	listID := query.Get("todo-id")

	data, err := h.service.loadToDoListData(ctx, authCtx.CurrentBand, authCtx.User, listID, view, query.Get("add-task") == "1")
	if errors.Is(err, errNoPrimaryTodoList) {
		http.Redirect(w, r, "/todo/create", http.StatusSeeOther)
		return
	}

	if errors.Is(err, database.ErrTodoListNotFound) {
		http.NotFound(w, r)
		return
	}

	logger := slog.With("request_id", requestlog.GetRequestID(ctx), "path", r.URL.Path)

	if errors.Is(err, errLoadTodoListAssignees) {
		logger.ErrorContext(ctx, "unable to load to-do item assignees", "error", err)
		http.Error(w, "Unable to load to-do item assignees", http.StatusInternalServerError)
		return
	}
	if err != nil {
		logger.ErrorContext(ctx, "unable to load todo list", "list_id", listID, "error", err)
		http.Error(w, "Unable to load todo list", http.StatusInternalServerError)
		return
	}

	data.CSRFToken = csrf.Token(r)
	data.BackURL = pages.InternalBackURL(query.Get("return"), "/todos")
	if err := h.tmpl.ExecuteTemplate(w, "todo.html", data); err != nil {
		logger.ErrorContext(ctx, "unable to load todo.html", "error", err)
	}
}
