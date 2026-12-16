package bands

import (
	"bandplan/src/models"
	"context"
)

type Service struct {
	sendEmailVerification func(context.Context, models.Band) error
}

func NewService(sendEmailVerification func(context.Context, models.Band) error) *Service {
	return &Service{sendEmailVerification: sendEmailVerification}
}
