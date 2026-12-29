package todos

import (
	"bandplan/internal/analytics"
	"bandplan/internal/database"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
)

var (
	errNoPrimaryTodoList       = errors.New("no primary todo list")
	errLoadTodoListAssignees   = errors.New("unable to load to-do item assignees")
	errLoadTodoList            = errors.New("unable to load to do list")
	errDeleteTodoListForbidden = errors.New("cannot delete this to do list")
	errCreateTodoListForbidden = errors.New("cannot create a band to do list")
	errEditTodoListForbidden   = errors.New("cannot edit this to do list")
	errLoadTodoListAssignments = errors.New("unable to load to-do list assignees")
)

type todoListInfoLookupError struct {
	resource string
	err      error
}

func (e *todoListInfoLookupError) Error() string {
	return fmt.Sprintf("unable to load %s: %v", e.resource, e.err)
}

func (e *todoListInfoLookupError) Unwrap() error {
	return e.err
}

func (s Service) loadToDoItemAssignees(ctx context.Context, list models.ToDoList, bandID string, items []models.ToDoItem, members []models.User) error {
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

func (s Service) listsPage(ctx context.Context, band models.Band, user models.User) (ToDoListsPageData, error) {
	notifications, err := database.NotifTableGetNotificationsByUserID(ctx, s.store.db, band.BandID, user.UserID)
	if err != nil {
		return ToDoListsPageData{}, fmt.Errorf("%w: %w", errLoadTodoNotifications, err)
	}

	lists, err := s.store.getTodoListOverview(ctx, band, user)
	if err != nil {
		return ToDoListsPageData{}, fmt.Errorf("unable to load todo lists: %w", err)
	}

	data := ToDoListsPageData{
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

	return data, nil
}

func (s Service) listCreate(ctx context.Context, band models.Band, user models.User) (ToDoListCreatePageData, error) {
	notifications, err := database.NotifTableGetNotificationsByUserID(ctx, s.store.db, band.BandID, user.UserID)
	if err != nil {
		return ToDoListCreatePageData{}, fmt.Errorf("%w: %w", errLoadTodoNotifications, err)
	}

	options := s.loadTodoListOptions(ctx, band, user)
	return ToDoListCreatePageData{
		User:          user,
		Band:          band,
		Songs:         options.songs,
		Setlists:      options.setlists,
		Events:        options.events,
		Members:       options.members,
		Notifications: notifications,
	}, nil
}

func (s Service) listAdd(ctx context.Context, user models.User, band models.Band, list models.ToDoList, rawAssigneeIDs []string) error {
	if list.BandID != nil && !user.Permissions.CreateTodos {
		return errCreateTodoListForbidden
	}

	var assigneeIDs []string
	if list.BandID != nil {
		assigneeIDs = normalizeTodoItemAssignees(rawAssigneeIDs)
	}
	list.ToDoListID = uuid.NewString()
	list.CreatedBy = user.UserID
	list.UpdatedBy = user.UserID
	if err := s.store.createTodoList(ctx, list, band.BandID, user.UserID, assigneeIDs); err != nil {
		return err
	}

	analytics.Capture(ctx, "todo_list_created", map[string]any{
		"band_id":        band.BandID,
		"todo_list_id":   list.ToDoListID,
		"is_personal":    list.UserID != nil,
		"assignee_count": len(assigneeIDs),
		"has_due_date":   list.DueDate != nil,
	})
	if list.BandID != nil {
		s.deliverListNotification(ctx, list, assigneeIDs, models.NotificationTodoListAssigned,
			models.NotifBodyListAssigned, models.PushTodoAssigned, "unable to create notification")
	}
	return nil
}

func (s Service) listEdit(ctx context.Context, user models.User, band models.Band, listID string) (ToDoListCreatePageData, error) {
	list, err := s.store.getListByID(ctx, listID, band.BandID, user.UserID)
	if err != nil {
		return ToDoListCreatePageData{}, fmt.Errorf("%w: %w", errLoadTodoList, err)
	}
	if list.BandID != nil && !user.Permissions.EditTodos {
		return ToDoListCreatePageData{}, errEditTodoListForbidden
	}
	notifications, err := database.NotifTableGetNotificationsByUserID(ctx, s.store.db, band.BandID, user.UserID)
	if err != nil {
		return ToDoListCreatePageData{}, fmt.Errorf("%w: %w", errLoadTodoNotifications, err)
	}

	options := s.loadTodoListOptions(ctx, band, user)
	assigneeIDs, err := s.store.getListAssigneeIDs(ctx, listID, band.BandID)
	if err != nil {
		return ToDoListCreatePageData{}, fmt.Errorf("%w: %w", errLoadTodoListAssignments, err)
	}

	return ToDoListCreatePageData{
		User:          user,
		Band:          band,
		ToDoList:      list,
		AssigneeIDs:   assigneeIDs,
		Songs:         options.songs,
		Setlists:      options.setlists,
		Events:        options.events,
		Members:       options.members,
		Notifications: notifications,
	}, nil
}

func (s Service) listUpdate(ctx context.Context, user models.User, band models.Band, updatedList models.ToDoList, rawAssigneeIDs []string) error {
	existingList, err := s.store.getListByID(ctx, updatedList.ToDoListID, band.BandID, user.UserID)
	if err != nil {
		return fmt.Errorf("%w: %w", errLoadTodoList, err)
	}
	if existingList.BandID != nil && !user.Permissions.EditTodos {
		return errEditTodoListForbidden
	}
	if updatedList.BandID != nil && existingList.BandID == nil && !user.Permissions.CreateTodos {
		return errCreateTodoListForbidden
	}

	var assigneeIDs []string
	if updatedList.BandID != nil && !existingList.IsPrimaryBand {
		assigneeIDs = normalizeTodoItemAssignees(rawAssigneeIDs)
	}
	updatedList.UpdatedBy = user.UserID
	if existingList.IsPrimaryUser {
		err = s.store.updatePrimaryUserTodoList(ctx, updatedList, band.BandID, user.UserID)
	} else {
		err = s.store.updateTodoList(ctx, updatedList, band.BandID, user.UserID, assigneeIDs)
	}
	if err != nil {
		return err
	}

	if updatedList.BandID != nil {
		s.deliverListNotification(ctx, updatedList, assigneeIDs, models.NotificationTodoListUpdated,
			models.NotifBodyTodoListUpdated, models.PushTodoListUpdated, "unable to create update todo list notification")
	}
	return nil
}

func (s Service) listDelete(ctx context.Context, user models.User, band models.Band, listID string) error {
	list, err := s.store.getListByID(ctx, listID, band.BandID, user.UserID)
	if err != nil {
		return fmt.Errorf("%w: %w", errLoadTodoList, err)
	}
	if list.BandID != nil && !user.Permissions.DeleteTodos {
		return errDeleteTodoListForbidden
	}

	return s.store.deleteList(ctx, listID, band.BandID, user.UserID)
}

func (s Service) deliverListNotification(
	ctx context.Context,
	list models.ToDoList,
	assigneeIDs []string,
	notificationType models.NotificationType,
	body models.NotificationBody,
	pushType models.PushNotifType,
	failureMessage string,
) {
	parentType := "todo_list"
	notification := models.Notification{
		BandID:     list.BandID,
		ItemID:     list.ToDoListID,
		Type:       notificationType,
		Body:       body,
		Message:    list.Description,
		ParentID:   &list.ToDoListID,
		ParentType: &parentType,
		ParentName: list.Name,
		DueDate:    list.DueDate,
		CreatedBy:  list.UpdatedBy,
	}

	var recipientIDs []string
	var err error
	if len(assigneeIDs) > 0 {
		recipientIDs, err = s.notifications.CreateMemberNotifications(ctx, notification, assigneeIDs)
		pushType = models.PushTodoAssigned
	} else {
		recipientIDs, err = s.notifications.CreateBandNotification(ctx, notification)
	}
	if err != nil {
		slog.ErrorContext(ctx, failureMessage, "request_id", requestlog.GetRequestID(ctx), "type", notification.Type, "error", err)
		if len(assigneeIDs) > 0 {
			return
		}
	}

	bandID := *list.BandID
	if s.hub != nil {
		for _, recipientID := range recipientIDs {
			s.hub.PublishNotification(bandID, recipientID)
		}
	}
	if len(recipientIDs) == 0 {
		return
	}

	go func() {
		pushCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		for _, recipientID := range recipientIDs {
			if _, err := s.notifications.SendPushToUser(pushCtx, bandID, recipientID, pushType, list.ToDoListID); err != nil {
				slog.Warn("unable to send to-do assignment push", "user_id", recipientID, "error", err)
			}
		}
	}()
}

func (s Service) loadTodoListOptions(ctx context.Context, band models.Band, user models.User) todoListOptions {
	logger := slog.With("request_id", requestlog.GetRequestID(ctx))
	songs, err := database.SongsTableGetSongNameAndID(ctx, s.store.db, band.BandID, user.UserID)
	if err != nil {
		logger.ErrorContext(ctx, "unable to get song names and IDs", "error", err)
	}

	setlists, err := database.SetlistsTableGetSetlistNamesAndIDs(ctx, s.store.db, band.BandID, user.UserID)
	if err != nil {
		logger.ErrorContext(ctx, "unable to get setlist names and IDs", "error", err)
	}

	events, err := database.EventsTableGetEventNameAndID(ctx, s.store.db, band.BandID, user.UserID)
	if err != nil {
		logger.ErrorContext(ctx, "unable to get event names and IDs", "error", err)
	}

	members, err := database.BandMembersGetMemberNameAndID(ctx, s.store.db, band.BandID, user.UserID)
	if err != nil {
		logger.ErrorContext(ctx, "unable to get band member names and IDs", "error", err)
	}

	return todoListOptions{songs: songs, setlists: setlists, events: events, members: members}
}

func (s Service) loadToDoListData(ctx context.Context, band models.Band, user models.User, listID string, view TodoListView, addTask bool) (ToDoListPage, error) {
	var list models.ToDoList
	var err error

	if view == TodoViewActive && listID == "" && addTask {
		list, err = s.store.getPrimaryBandListByBandID(ctx, band.BandID)
		if errors.Is(err, sql.ErrNoRows) {
			list, err = s.store.getPrimaryUserListByUserID(ctx, user.UserID)
		}
		if errors.Is(err, sql.ErrNoRows) {
			return ToDoListPage{}, errNoPrimaryTodoList
		}
	} else {
		list, err = s.store.getListByID(ctx, listID, band.BandID, user.UserID)
	}
	if err != nil {
		return ToDoListPage{}, fmt.Errorf("unable to get todo list: %w", err)
	}

	loadItems := s.store.getItemsByListID

	switch view {
	case TodoViewActive:
		loadItems = s.store.getActiveItemsByListID
	case TodoViewCompleted:
		loadItems = s.store.getCompletedItemsByListID
	}

	items, err := loadItems(ctx, list.ToDoListID)
	if err != nil {
		return ToDoListPage{}, fmt.Errorf("unable to get todo list items: %w", err)
	}

	options := s.loadTodoListOptions(ctx, band, user)

	if err := s.loadToDoItemAssignees(ctx, list, band.BandID, items, options.members); err != nil {
		return ToDoListPage{}, fmt.Errorf("%w: %w", errLoadTodoListAssignees, err)
	}
	list.Items = items

	return ToDoListPage{
		View:     view,
		User:     user,
		Band:     band,
		List:     list,
		Songs:    options.songs,
		Setlists: options.setlists,
		Events:   options.events,
		Members:  options.members,
	}, nil
}

func (s Service) listInfo(ctx context.Context, user models.User, band models.Band, listID string) (ToDoListInfoPageData, error) {
	list, err := s.store.getListByID(ctx, listID, band.BandID, user.UserID)
	if err != nil {
		return ToDoListInfoPageData{}, fmt.Errorf("%w: %w", errLoadTodoList, err)
	}

	songs, err := database.SongsTableGetSongNameAndID(ctx, s.store.db, band.BandID, user.UserID)
	if err != nil {
		return ToDoListInfoPageData{}, &todoListInfoLookupError{resource: "song information", err: err}
	}
	setlists, err := database.SetlistsTableGetSetlistNamesAndIDs(ctx, s.store.db, band.BandID, user.UserID)
	if err != nil {
		return ToDoListInfoPageData{}, &todoListInfoLookupError{resource: "setlist information", err: err}
	}
	events, err := database.EventsTableGetEventNameAndID(ctx, s.store.db, band.BandID, user.UserID)
	if err != nil {
		return ToDoListInfoPageData{}, &todoListInfoLookupError{resource: "event information", err: err}
	}
	members, err := database.BandMembersGetMemberNameAndID(ctx, s.store.db, band.BandID, user.UserID)
	if err != nil {
		return ToDoListInfoPageData{}, &todoListInfoLookupError{resource: "member information", err: err}
	}
	assigneeIDs, err := s.store.getListAssigneeIDs(ctx, listID, band.BandID)
	if err != nil {
		return ToDoListInfoPageData{}, &todoListInfoLookupError{resource: "to-do list assignees", err: err}
	}
	notifications, err := database.NotifTableGetNotificationsByUserID(ctx, s.store.db, band.BandID, user.UserID)
	if err != nil {
		return ToDoListInfoPageData{}, fmt.Errorf("%w: %w", errLoadTodoNotifications, err)
	}

	assigneeLabel := "Personal"
	if list.UserID == nil {
		assigneeLabel = todoAssigneeLabel(assigneeIDs, members)
	}

	return ToDoListInfoPageData{
		User:          user,
		Band:          band,
		ToDoList:      list,
		AssigneeLabel: assigneeLabel,
		Songs:         songs,
		Setlists:      setlists,
		Events:        events,
		Notifications: notifications,
	}, nil
}
