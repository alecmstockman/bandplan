package home

import "bandplan/internal/models"

type HomePageData struct {
	CSRFToken     string
	User          models.User
	Band          models.Band
	ChatID        string
	Event         models.Event
	ToDoItems     []models.ToDoItem
	Messages      []models.Message
	Notifications []models.Notification
}
