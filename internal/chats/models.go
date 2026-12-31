package chats

import "bandplan/internal/models"

type PinnedChatsPageData struct {
	User          models.User
	Band          models.Band
	ChatID        string
	Messages      []models.Message
	Notifications []models.Notification
}

type ChatPageData struct {
	BackURL       string
	User          models.User
	Band          models.Band
	Members       []models.User
	Chat          models.Chat
	Messages      []models.Message
	Notifications []models.Notification
}

type ChatSettingsPageData struct {
	User          models.User
	Band          models.Band
	Members       []models.User
	Chat          models.Chat
	Messages      []models.Message
	NonMembers    []models.User
	Notifications []models.Notification
}
