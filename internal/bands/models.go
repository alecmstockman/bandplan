package bands

import "bandplan/internal/models"

type BandPageData struct {
	CSRFToken     string
	User          models.User
	Band          models.Band
	SelectedBand  models.Band
	CanEdit       bool
	Notifications []models.Notification
}

type CreateNewBandData struct {
	CSRFToken     string
	User          models.User
	Band          models.Band
	CurrentPage   string
	BackURL       string
	Notifications []models.Notification
}
