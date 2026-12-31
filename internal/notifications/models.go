package notifications

import "bandplan/internal/models"

type notificationPreferences struct {
	AppEnabled   bool
	PushEnabled  bool
	EmailEnabled bool
}

type notificationSettingsPageData struct {
	CSRFToken               string
	User                    models.User
	NotificationPreferences notificationPreferences
}
