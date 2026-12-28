package notifications

import (
	"bandplan/internal/database"
	"bandplan/internal/models"
	"context"
	"errors"
	"net/url"
	"strings"
)

func (s *Service) notificationDestination(ctx context.Context, notif models.Notification, bandID, userID string) (string, error) {
	itemID := url.QueryEscape(notif.ItemID)
	switch notif.Type {
	case models.NotificationSongCreated, models.NotificationSongImported:
		return "/song?song-id=" + itemID, nil
	case models.NotificationSetlistCreated, models.NotificationSetlistUpdated:
		return "/setlist?setlist-id=" + itemID, nil
	case models.NotificationSetlistDeleted:
		return "/setlists", nil
	case models.NotificationTaskCreated, models.NotificationTaskAssigned, models.NotificationTaskUpdated, models.NotificationTaskDeleted:
		if notif.ParentType == nil || *notif.ParentType != "todo_list" ||
			notif.ParentID == nil || strings.TrimSpace(*notif.ParentID) == "" {
			return "/todos", nil
		}
		_, err := database.TodoListsTableGetListByIDWithDB(ctx, s.store.db, *notif.ParentID, bandID, userID)
		if errors.Is(err, database.ErrTodoListNotFound) {
			return "/todos", nil
		}
		if err != nil {
			return "", err
		}
		return "/todo?todo-id=" + url.QueryEscape(*notif.ParentID), nil
	case models.NotificationTodoListCreated, models.NotificationTodoListUpdated, models.NotificationTodoListAssigned:
		return "/todo?todo-id=" + itemID, nil
	case models.NotificationTodoListDeleted:
		return "/todos", nil
	case models.NotificationChecklistCreated, models.NotificationChecklistUpdated, models.NotificationChecklistAssigned:
		return "/checklist?checklist-id=" + itemID, nil
	case models.NotificationChecklistDeleted:
		return "/checklists", nil
	case models.NotificationEventCreated, models.NotificationEventUpdated, models.NotificationEventCancelled,
		models.NotificationEventMemberInvite, models.NotificationEventAllConfirmed, models.NotificationEventReminder:
		return "/event?event-id=" + itemID, nil
	case models.NotificationChatCreated, models.NotificationChatMention:
		return "/chat?chat-id=" + itemID, nil
	case models.NotificationNewMember:
		return "/band?band-id=" + itemID, nil
	default:
		return "/notifications", nil
	}
}

func internalBackURL(returnTo, fallback string) string {
	returnTo = strings.TrimSpace(returnTo)
	if returnTo == "" || strings.HasPrefix(returnTo, "//") {
		return fallback
	}

	parsed, err := url.ParseRequestURI(returnTo)
	if err != nil || parsed.IsAbs() || parsed.Host != "" || !strings.HasPrefix(parsed.Path, "/") {
		return fallback
	}

	return returnTo
}

type pushSubscriptionRequest struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256DH string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
}
