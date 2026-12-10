package helpers

import (
	"bandplan/src/models"
	"net/url"
)

func PushNotificationsGetNotifBodyAndURL(notifType models.PushNotifType, itemID, bandID string) (models.PushNotifBody, string) {
	itemID = url.QueryEscape(itemID)
	bandID = url.QueryEscape(bandID)
	switch string(notifType) {
	case string(models.PushSongCreated):
		return models.PushSongCreatedBody, "/song?song-id=" + itemID + "&band-id=" + bandID
	case string(models.PushSongImported):
		return models.PushSongImportedBody, "/song?song-id=" + itemID + "&band-id=" + bandID

	case string(models.PushSetlistCreated):
		return models.PushSetlistCreatedBody, "/setlist?setlist-id=" + itemID + "&band-id=" + bandID
	case string(models.PushSetlistUpdated):
		return models.PushSetlistUpdatedBody, "/setlist?setlist-id=" + itemID + "&band-id=" + bandID
	case string(models.PushSetlistDeleted):
		return models.PushSetlistDeletedBody, "/setlists?band-id=" + bandID

	case string(models.PushTaskCreated):
		return models.PushTaskCreatedBody, "/todo?todo-id=" + itemID + "&band-id=" + bandID
	case string(models.PushTaskAssigned):
		return models.PushTaskAssignedBody, "/todo?todo-id=" + itemID + "&band-id=" + bandID
	case string(models.PushTaskUpdated):
		return models.PushTaskUpdatedBody, "/todo?todo-id=" + itemID + "&band-id=" + bandID
	case string(models.PushTaskDeleted):
		return models.PushTaskDeletedBody, "/todo?todo-id=" + itemID + "&band-id=" + bandID

	case string(models.PushTodoListCreated):
		return models.PushTodoListCreatedBody, "/todo?todo-id=" + itemID + "&band-id=" + bandID
	case string(models.PushTodoListUpdated):
		return models.PushTodoListUpdatedBody, "/todo?todo-id=" + itemID + "&band-id=" + bandID
	case string(models.PushTodoListAssigned), string(models.PushTodoAssigned):
		return models.PushTodoListAssignedBody, "/todo?todo-id=" + itemID + "&band-id=" + bandID
	case string(models.PushTodoListDeleted):
		return models.PushTodoListDeletedBody, "/todos?band-id=" + bandID

	case string(models.PushChecklistCreated):
		return models.PushChecklistCreatedBody, "/checklist?checklist-id=" + itemID + "&band-id=" + bandID
	case string(models.PushChecklistUpdated):
		return models.PushChecklistUpdatedBody, "/checklist?checklist-id=" + itemID + "&band-id=" + bandID
	case string(models.PushChecklistAssigned):
		return models.PushChecklistAssignedBody, "/checklist?checklist-id=" + itemID + "&band-id=" + bandID
	case string(models.PushChecklistDeleted):
		return models.PushChecklistDeletedBody, "/checklists?band-id=" + bandID

	case string(models.PushEventCreated):
		return models.PushEventCreatedBody, "/event?event-id=" + itemID + "&band-id=" + bandID
	case string(models.PushEventUpdated):
		return models.PushEventUpdatedBody, "/event?event-id=" + itemID + "&band-id=" + bandID
	case string(models.PushEventCancelled):
		return models.PushEventCancelledBody, "/event?event-id=" + itemID + "&band-id=" + bandID
	case string(models.PushEventMemberInvite):
		return models.PushEventMemberInviteBody, "/event?event-id=" + itemID + "&band-id=" + bandID
	case string(models.PushEventAllConfirmed):
		return models.PushEventAllConfirmedBody, "/event?event-id=" + itemID + "&band-id=" + bandID

	case string(models.PushChatCreated):
		return models.PushChatCreatedBody, "/chat?chat-id=" + itemID + "&band-id=" + bandID
	case string(models.PushChatMention):
		return models.PushChatMentionBody, "/chat?chat-id=" + itemID + "&band-id=" + bandID
	case string(models.PushChatMessage):
		return models.PushChatMessageBody, "/chat?chat-id=" + itemID + "&band-id=" + bandID

	case string(models.PushNewMember):
		return models.PushNewMemberBody, "/band?band-id=" + itemID
	default:
		return models.PushDefaultBody, "/notifications?band-id=" + bandID
	}
}
