package accountverification

import (
	"bandplan/internal/clients"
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
	store *Store
}

type Store struct {
	db *sql.DB
}

func NewService(store *Store) *Service {
	return &Service{store: store}
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s Service) SendAccountVerificationEmail(ctx context.Context, userID, email string) error {

	code, err := tokens.GenerateSessionToken()
	if err != nil {
		return err
	}
	codeHash := tokens.HashRegistrationCode(code)
	data := models.AccountVerificationPage{
		Email: email,
		Token: code,
	}

	return s.store.createVerificationCode(ctx, userID, email, codeHash, func() error {
		return clients.AccountVericationEmail(data)
	})
}

func (s *Store) createVerificationCode(ctx context.Context, userID, email, codeHash string, send func() error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	err = insertVerificationCode(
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

	if err := send(); err != nil {
		return err
	}

	return tx.Commit()
}

func (s Service) ResendVerificationEmail(ctx context.Context, email string) error {
	normalizedEmail := helpers.NormalizeEmail(email)
	if !helpers.ValidateEmail(normalizedEmail) {
		return nil
	}

	user, err := s.store.getUserByEmail(ctx, normalizedEmail)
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
	if errors.Is(err, errEmailVerificationRateLimited) {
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
	userID, email, err := s.store.expiredUserByTokenHash(ctx, tokenHash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}

	err = s.SendAccountVerificationEmail(ctx, userID, email)
	if errors.Is(err, errEmailVerificationRateLimited) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("send account verification email: %w", err)
	}
	return nil
}
