package registration

import (
	"bandplan/internal/models"
	"time"
)

type RegistrationPages struct {
	CSRFToken         string
	User              UserRegistration
	Band              models.Band
	AccessCode        string
	RegistrationToken string
	CanResume         bool
	BandName          string
}

type UserRegistration struct {
	CSRFToken             string
	ID                    string
	RegistrationToken     string
	RegistrationTokenHash string
	AccessCodeHash        string

	FirstName   string
	LastName    string
	DisplayName string

	BandID        string
	Timezone      string
	Email         string
	EmailVerified bool
	PasswordHash  string

	CreatedAt time.Time
	UpdatedAt time.Time
	ExpiresAt time.Time
}
