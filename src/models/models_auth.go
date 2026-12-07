package models

import "time"

type LoginPageData struct {
	CSRFToken string
}

type RegistrationPages struct {
	CSRFToken         string
	User              UserRegistration
	Band              Band
	AccessCode        string
	RegistrationToken string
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

type NewUserSignupData struct {
	UserID      string
	FirstName   string
	LastName    string
	DisplayName string
	Email       string
	TimeZone    string
	IsAdmin     bool
	BandName    string
	BandID      string
	CreatedAt   time.Time
}

type AccountVerificationPage struct {
	CSRFToken string
	Email     string
	Token     string
	Expired   bool
}

type ProfileVerificationPage struct {
	CSRFToken string
	Email     string
	Sent      bool
}

type BandVerificationPage struct {
	CSRFToken string
	BandID    string
	BandName  string
	Email     string
	Token     string
	Sent      bool
}

type LoginNotVerifiedData struct {
	CSRFToken string
	Email     string
}

type PasswordResetEmailData struct {
	Token string
	Email string
}

type PasswordResetPageData struct {
	CSRFToken string
	Token     string
}

type PasswordSettingsPageData struct {
	CSRFToken string
	Error     string
}
