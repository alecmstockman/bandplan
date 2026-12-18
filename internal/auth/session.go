package auth

import (
	"bandplan/internal/database"
	"bandplan/internal/models"
	"bandplan/internal/tokens"
	"net/http"
)

func AuthenticatedUser(r *http.Request) (models.User, error) {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		return models.User{}, err
	}

	tokenHash := tokens.HashSessionToken(cookie.Value)

	user, err := database.SessionsTableGetUserByToken(tokenHash)
	if err != nil {
		return models.User{}, err
	}

	return user, nil
}
