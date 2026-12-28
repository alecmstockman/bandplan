package auth

import (
	"bandplan/internal/models"
	"bandplan/internal/tokens"
	"context"
	"net/http"
)

func (s *Service) AuthenticatedUser(r *http.Request) (models.User, error) {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		return models.User{}, err
	}

	tokenHash := tokens.HashSessionToken(cookie.Value)

	user, err := s.store.getUserBySessionToken(r.Context(), tokenHash)
	if err != nil {
		return models.User{}, err
	}

	return user, nil
}

func (s *Service) SetCurrentBand(ctx context.Context, tokenHash, bandID, userID string) (bool, error) {
	return s.store.setCurrentBand(ctx, tokenHash, bandID, userID)
}

func (s *Service) revokeSession(ctx context.Context, token string) error {
	return s.store.deleteSessionByToken(ctx, tokens.HashSessionToken(token))
}
