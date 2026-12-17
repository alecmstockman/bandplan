package handlers

import (
	"bandplan/internal/auth"
	"bandplan/src/database"
	"bandplan/src/helpers"
	"bandplan/src/models"
	"net/http"
)

func HelperGetAuthContext(r *http.Request) (AuthContext, error) {
	return auth.FromContext(r.Context())
}

func HelperGetAuthenticatedUser(r *http.Request) (models.User, error) {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		return models.User{}, err
	}

	tokenHash := helpers.HashSessionToken(cookie.Value)

	user, err := database.SessionsTableGetUserByToken(tokenHash)
	if err != nil {
		return models.User{}, err
	}

	return user, nil
}
