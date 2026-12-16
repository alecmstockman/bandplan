package handlers

import (
	"bandplan/internal/auth"
	"bandplan/internal/images"
	"bandplan/src/database"
	"bandplan/src/helpers"
	"bandplan/src/models"
	"net/http"
)

func writeImageUploadError(w http.ResponseWriter, err error) {
	images.WriteUploadError(w, err)
}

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
