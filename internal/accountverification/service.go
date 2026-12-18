package accountverification

import (
	"bandplan/internal/clients"
	"bandplan/internal/database"
	"bandplan/internal/helpers"
	"bandplan/internal/models"
	"bandplan/internal/tokens"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

func (s Service) SendAccountVerificationEmail(ctx context.Context, userID, email string) error {

	code, err := tokens.GenerateSessionToken()
	if err != nil {
		return err
	}
	codeHash := tokens.HashRegistrationCode(code)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	err = database.EmailVerificationTableCreateCode(
		ctx,
		tx,
		userID,
		email,
		codeHash,
		time.Now().UTC().Add(30*time.Minute),
	)
	if err != nil {
		return err
	}

	data := models.AccountVerificationPage{
		Email: email,
		Token: code,
	}

	err = clients.AccountVericationEmail(data)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (s Service) ResendVerificationEmail(ctx context.Context, email string) error {
	normalizedEmail := helpers.NormalizeEmail(email)
	if !helpers.ValidateEmail(normalizedEmail) {
		return nil
	}

	user, err := database.UsersTableGetUserByEmail(normalizedEmail)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("get verification user: %w", err)
	}
	if user.IsEmailVerified {
		return nil
	}

	err = s.SendAccountVerificationEmail(ctx, user.UserID, user.Email)
	if errors.Is(err, database.ErrEmailVerificationRateLimited) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("send account verification email: %w", err)
	}
	return nil
}

func (s Service) ResendExpiredVerification(ctx context.Context, token string) error {
	if !tokens.ValidateTokenLength(token) {
		return nil
	}

	tokenHash := tokens.HashRegistrationCode(token)
	userID, email, err := database.EmailVerificationTableGetExpiredUserByTokenHash(ctx, tokenHash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("get expired verification user: %w", err)
	}

	err = s.SendAccountVerificationEmail(ctx, userID, email)
	if errors.Is(err, database.ErrEmailVerificationRateLimited) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("send account verification email: %w", err)
	}
	return nil
}
