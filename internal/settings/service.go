package settings

import (
	"context"
	"errors"
)

var errPasswordsDoNotMatch = errors.New("passwords do not match")

type Service struct {
	updatePassword func(ctx context.Context, userID, password string) error
}

func NewService(updatePassword func(ctx context.Context, userID, password string) error) *Service {
	return &Service{updatePassword: updatePassword}
}

func (s *Service) PasswordUpdate(ctx context.Context, userID, password, confirmation string) error {
	if password != confirmation {
		return errPasswordsDoNotMatch
	}

	return s.updatePassword(ctx, userID, password)
}
