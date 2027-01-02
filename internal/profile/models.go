package profile

import "bandplan/internal/models"

type UserPageData struct {
	CSRFToken     string
	User          models.User
	Band          models.Band
	Member        models.User
	Notifications []models.Notification
	CurrentPage   string
	BackURL       string
}

type UpdateResult struct {
	EmailChanged      bool
	VerificationError error
}
