package auth

import (
	"bandplan/internal/models"
	"context"
	"errors"
)

type contextKey struct{}

type Context struct {
	User        models.User
	CurrentBand models.Band
}

func FromContext(ctx context.Context) (Context, error) {
	auth, ok := ctx.Value(contextKey{}).(Context)
	if !ok {
		return Context{}, errors.New("auth context missing from request")
	}
	return auth, nil
}

func WithContext(ctx context.Context, auth Context) context.Context {
	return context.WithValue(ctx, contextKey{}, auth)
}
