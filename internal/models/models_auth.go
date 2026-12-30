package models

import "time"

type LoginPageData struct {
	CSRFToken string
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

type PasswordResetEmailData struct {
	Token string
	Email string
}

type PasswordSettingsPageData struct {
	CSRFToken string
	Error     string
}
