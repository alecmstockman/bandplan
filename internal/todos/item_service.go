package todos

import (
	"bandplan/internal/analytics"
	"bandplan/internal/database"
	"bandplan/internal/helpers"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"time"
)

var (
	errLoadTodoItemList          = errors.New("unable to load to do list")
	errCreateTodoItemForbidden   = errors.New("cannot create items on this to do list")
	errUpdateTodoItemForbidden   = errors.New("cannot edit items on this to do list")
	errDeleteTodoItemForbidden   = errors.New("cannot delete items on this to do list")
	errLoadTodoNotifications     = errors.New("unable to load notifications")
	errLoadPreviousTodoItem      = errors.New("unable to load previous task information")
	errLoadPreviousTodoAssignees = errors.New("unable to load previous task assignees")
)

type itemWriteInput struct {
	item        models.ToDoItem
	assigneeIDs []string
	dueDate     string
	dueTime     string
	dueTimezone string
}

type itemPageInput struct {
	itemID string
	listID string
	band   models.Band
	user   models.User
}

type invalidTodoItemDueFields struct{ error }

func (s Service) itemAdd(ctx context.Context, user models.User, band models.Band, input itemWriteInput) error {
	item := input.item
	list, err := s.store.getListByID(ctx, item.ToDoListID, band.BandID, user.UserID)
	if err != nil {
		return fmt.Errorf("%w: %w", errLoadTodoItemList, err)
	}

	if list.BandID != nil && !user.Permissions.CreateTodos {
		return errCreateTodoItemForbidden
	}

	item.DueDate, item.DueTime, item.DueTimezone, err = helpers.ParseOptionalDueFields(
		input.dueDate, input.dueTime, input.dueTimezone,
	)
	if err != nil {
		return invalidTodoItemDueFields{err}
	}

	item.CreatedBy = user.UserID
	item.UpdatedBy = user.UserID

	assigneeIDs := bandItemAssigneeIDs(list, input.assigneeIDs)
	itemID, err := s.store.createItem(ctx, item, band.BandID, user.UserID, assigneeIDs)
	if err != nil {
		return fmt.Errorf("unable to create to do item: %w", err)
	}

	if list.BandID == nil {
		return nil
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
	s.deliverItemNotification(ctx, notif, assigneeIDs, true)
	return nil
}

func (s Service) itemUpdate(ctx context.Context, user models.User, band models.Band, input itemWriteInput, completion *bool) (models.ToDoItem, models.ToDoList, error) {
	item := input.item
	var err error
	item.DueDate, item.DueTime, item.DueTimezone, err = helpers.ParseOptionalDueFields(
		input.dueDate, input.dueTime, input.dueTimezone,
	)
	if err != nil {
		return models.ToDoItem{}, models.ToDoList{}, invalidTodoItemDueFields{err}
	}

	list, err := s.loadEditableItemList(ctx, user, band, item.ToDoListID)
	if err != nil {
		return models.ToDoItem{}, models.ToDoList{}, err
	}

	if _, err := s.store.getItemByID(ctx, item.ItemID, item.ToDoListID, band.BandID, user.UserID); err != nil {
		return models.ToDoItem{}, models.ToDoList{}, fmt.Errorf("%w: %w", errLoadPreviousTodoItem, err)
	}
	previousAssigneeIDs, err := s.resolveItemAssigneeIDs(ctx, list, item.ItemID, band.BandID)
	if err != nil {
		return models.ToDoItem{}, models.ToDoList{}, fmt.Errorf("%w: %w", errLoadPreviousTodoAssignees, err)
	}

	assigneeIDs := bandItemAssigneeIDs(list, input.assigneeIDs)
	item.UpdatedBy = user.UserID
	updatedItem, err := s.store.updateItem(ctx, item, band.BandID, user.UserID, completion, assigneeIDs)
	if err != nil {
		return models.ToDoItem{}, models.ToDoList{}, fmt.Errorf("unable to update to do item: %w", err)
	}
	if len(assigneeIDs) == 0 {
		return updatedItem, list, nil
	}

	assignmentsChanged := !assigneeMapsEqual(previousAssigneeIDs, updatedItem.AssigneeIDs)
	parentType := "todo_list"
	notif := models.Notification{
		BandID:     &band.BandID,
		Type:       models.NotificationTaskUpdated,
		ItemID:     updatedItem.ItemID,
		Body:       models.NotifBodyTaskUpdated,
		Message:    &updatedItem.Name,
		ParentID:   &list.ToDoListID,
		ParentType: &parentType,
		ParentName: list.Name,
		DueDate:    updatedItem.DueDate,
		CreatedBy:  user.UserID,
	}
	if assignmentsChanged {
		notif.Type = models.NotificationTaskAssigned
		notif.Body = models.NotifBodyTaskAssigned
	}
	s.deliverItemNotification(ctx, notif, assigneeIDs, assignmentsChanged)
	return updatedItem, list, nil
}

func (s Service) itemDelete(ctx context.Context, user models.User, band models.Band, itemID, listID string) error {
	list, err := s.store.getListByID(ctx, listID, band.BandID, user.UserID)
	if err != nil {
		return fmt.Errorf("%w: %w", errLoadTodoItemList, err)
	}
	if list.BandID != nil && !user.Permissions.DeleteTodos {
		return errDeleteTodoItemForbidden
	}

	if err := s.store.deleteItem(ctx, itemID, listID, band.BandID, user.UserID); err != nil {
		return fmt.Errorf("unable to delete to-do item: %w", err)
	}
	return nil
}

func (s Service) setItemCompletion(ctx context.Context, user models.User, band models.Band, itemID, listID string, complete bool) error {
	list, err := s.loadEditableItemList(ctx, user, band, listID)
	if err != nil {
		return err
	}
	if err := s.store.setItemCompletion(ctx, itemID, listID, band.BandID, user.UserID, complete); err != nil {
		return fmt.Errorf("unable to update to-do item completion: %w", err)
	}

	if complete {
		analytics.Capture(ctx, "todo_item_completed", map[string]any{
			"band_id":      band.BandID,
			"todo_list_id": listID,
			"todo_item_id": itemID,
			"is_personal":  list.UserID != nil,
		})
	}
	return nil
}

func (s Service) loadEditableItemList(ctx context.Context, user models.User, band models.Band, listID string) (models.ToDoList, error) {
	list, err := s.store.getListByID(ctx, listID, band.BandID, user.UserID)
	if err != nil {
		return models.ToDoList{}, fmt.Errorf("%w: %w", errLoadTodoItemList, err)
	}
	if list.BandID != nil && !user.Permissions.EditTodos {
		return models.ToDoList{}, errUpdateTodoItemForbidden
	}
	return list, nil
}

func (s Service) deliverItemNotification(ctx context.Context, notif models.Notification, assigneeIDs []string, sendPush bool) {
	var recipientIDs []string
	var err error
	if len(assigneeIDs) > 0 {
		recipientIDs, err = s.notifications.CreateMemberNotifications(ctx, notif, assigneeIDs)
	} else {
		recipientIDs, err = s.notifications.CreateBandNotification(ctx, notif)
	}
	if err != nil {
		slog.Error(
			"unable to create notification",
			"request_id", requestlog.GetRequestID(ctx),
			"type", notif.Type,
			"error", err,
		)
		return
	}

	bandID := *notif.BandID
	if s.hub != nil {
		for _, recipientID := range recipientIDs {
			s.hub.PublishNotification(bandID, recipientID)
		}
	}

	if !sendPush || len(recipientIDs) == 0 {
		return
	}
	listID := *notif.ParentID
	go func() {
		pushCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		for _, recipientID := range recipientIDs {
			_, err := s.notifications.SendPushToUser(pushCtx, bandID, recipientID, models.PushTaskAssigned, listID)
			if err != nil {
				slog.Warn(
					"unable to send task assignment push",
					"user_id", recipientID,
					"error", err,
				)
			}
		}
	}()
}

func (s Service) loadItemDetail(ctx context.Context, input itemPageInput) (ToDoItemPage, error) {
	item, err := s.store.getItemByID(ctx, input.itemID, input.listID, input.band.BandID, input.user.UserID)
	if err != nil {
		return ToDoItemPage{}, fmt.Errorf("load task: %w", err)
	}

	list, err := s.store.getListByID(ctx, item.ToDoListID, input.band.BandID, input.user.UserID)
	if err != nil {
		return ToDoItemPage{}, fmt.Errorf("load task list: %w", err)
	}

	data, err := s.loadItemPageData(ctx, input.user, input.band, item, list)
	if err != nil {
		return ToDoItemPage{}, err
	}

	data.Notifications, err = database.NotifTableGetNotificationsByUserID(ctx, s.store.db, input.band.BandID, input.user.UserID)
	if err != nil {
		return ToDoItemPage{}, fmt.Errorf("%w: %w", errLoadTodoNotifications, err)
	}

	return data, nil
}

func (s Service) loadItemEdit(ctx context.Context, input itemPageInput) (ToDoItemPage, error) {
	item, err := s.store.getItemByID(ctx, input.itemID, input.listID, input.band.BandID, input.user.UserID)
	if err != nil {
		return ToDoItemPage{}, fmt.Errorf("load task: %w", err)
	}
	list, err := s.loadEditableItemList(ctx, input.user, input.band, input.listID)
	if err != nil {
		return ToDoItemPage{}, err
	}
	return s.loadItemPageData(ctx, input.user, input.band, item, list)
}

func (s Service) loadItemPageData(ctx context.Context, user models.User, band models.Band, item models.ToDoItem, list models.ToDoList) (ToDoItemPage, error) {
	songs, err := database.SongsTableGetSongNameAndID(ctx, s.store.db, band.BandID, user.UserID)
	if err != nil {
		return ToDoItemPage{}, fmt.Errorf("load song options: %w", err)
	}

	setlists, err := database.SetlistsTableGetSetlistNamesAndIDs(ctx, s.store.db, band.BandID, user.UserID)
	if err != nil {
		return ToDoItemPage{}, fmt.Errorf("load setlist options: %w", err)
	}

	events, err := database.EventsTableGetEventNameAndID(ctx, s.store.db, band.BandID, user.UserID)
	if err != nil {
		return ToDoItemPage{}, fmt.Errorf("load event options: %w", err)
	}

	members, err := database.BandMembersGetMemberNameAndID(ctx, s.store.db, band.BandID, user.UserID)
	if err != nil {
		return ToDoItemPage{}, fmt.Errorf("load band member options: %w", err)
	}
	assigneeIDs, err := s.resolveItemAssigneeIDs(ctx, list, item.ItemID, band.BandID)
	if err != nil {
		return ToDoItemPage{}, fmt.Errorf("load task assignees: %w", err)
	}
	item.AssigneeIDs = assigneeIDs
	item.AssigneeLabel = todoAssigneeLabel(assigneeIDs, members)

	listURL := "/todo?todo-id=" + url.QueryEscape(item.ToDoListID)
	return ToDoItemPage{
		IsPersonalList:   list.UserID != nil,
		BackURL:          listURL,
		RelatedReturnURL: listURL,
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

func (s Service) resolveItemAssigneeIDs(ctx context.Context, list models.ToDoList, itemID, bandID string) (map[string]bool, error) {
	if list.UserID != nil {
		return map[string]bool{*list.UserID: true}, nil
	}
	return s.store.getItemAssigneeIDs(ctx, itemID, bandID)
}
