package auth

import "time"

type LoginNotVerifiedData struct {
	CSRFToken string
	Email     string
}

type PasswordResetPageData struct {
	CSRFToken string
	Token     string
}

type CreateSessionParams struct {
	UserID    string
	BandID    *string
	Token     string
	TokenHash string
}

type Session struct {
	ID        int
	UsersID   string
	BandID    *string
	Token     string
	CreatedAt time.Time
	ExpiresAt time.Time
}
