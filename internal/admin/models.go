package admin

import "bandplan/internal/models"

type UserPermissionsPageData struct {
	CSRFToken string
	User      models.User
	Band      models.Band
	Member    models.UserPermissions
}
