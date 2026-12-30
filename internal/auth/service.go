package auth

import (
	"bandplan/internal/clients"
	"bandplan/internal/helpers"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"bandplan/internal/tokens"
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidPassword    = errors.New("invalid password")
	ErrLoginRateLimited   = errors.New("login rate limited")
	ErrNotVerified        = errors.New("user not verified")
)

type LoginLimiter interface {
	Allow(string) bool
	Reset(string)
}

type Service struct {
	loginEmailLimiter LoginLimiter
	store             *Store
}

func NewService(loginEmailLimiter LoginLimiter, store *Store) *Service {
	return &Service{loginEmailLimiter: loginEmailLimiter, store: store}
}

func (s *Service) AuthenticatedUserAndBand(r *http.Request) (models.User, models.Band, error) {

	bandID := strings.TrimSpace(r.URL.Query().Get("band-id"))

	cookie, err := r.Cookie("session_token")
	if err != nil {
		return models.User{}, models.Band{}, err
	}

	tokenHash := tokens.HashSessionToken(cookie.Value)
	ctx := r.Context()

	user, band, err := s.store.getUserAndBandBySessionToken(ctx, tokenHash)
	if err == nil {
		if time.Since(user.LastActiveAt) >= 30*time.Minute {
			if err := s.store.touchLastActive(ctx, user.UserID); err != nil {
				slog.Warn(
					"unable to update user activity",
					"user_id", user.UserID,
					"error", err,
				)
			}
		}

		if band.BandID != bandID && bandID != "" {
			updated, newBand, newUser, err := s.store.setCurrentBandAndLoadUserAndBand(ctx, tokenHash, user, bandID)
			if err != nil {
				return models.User{}, models.Band{}, fmt.Errorf("HelperGetAuthenticatedUserAndBand - band ID mismatch: %w", err)
			}
			if !updated {
				return models.User{}, models.Band{}, errors.New("unable to set current band for active session")
			}
			band = newBand
			user = newUser
		}

		return user, band, nil
	}
	if !errors.Is(err, sql.ErrNoRows) || user.UserID == "" {
		return models.User{}, models.Band{}, err
	}

	if bandID != "" {
		updated, band, user, err := s.store.setCurrentBandAndLoadUserAndBand(ctx, tokenHash, user, bandID)
		if err != nil {
			return models.User{}, models.Band{}, fmt.Errorf("HelperGetAuthenticatedUserAndBand - set requested band: %w", err)
		}
		if !updated {
			return models.User{}, models.Band{}, errors.New("unable to set current band for active session")
		}
		return user, band, nil
	}

	band, err = s.store.getDefaultBand(ctx, user.UserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return user, models.Band{}, ErrNoBand
		}
		return models.User{}, models.Band{}, err
	}

	updated, err := s.store.setCurrentBand(ctx, tokenHash, band.BandID, user.UserID)
	if err != nil {
		return models.User{}, models.Band{}, err
	}
	if !updated {
		return models.User{}, models.Band{}, errors.New("unable to set current band for active session")
	}

	user, band, err = s.store.getUserAndBandBySessionToken(ctx, tokenHash)
	if err != nil {
		log.Println("   Unable to get user and band after setting current band: ", err)
		return models.User{}, models.Band{}, err
	}

	return user, band, nil
}

func (s Service) LoginValidation(ctx context.Context, email, password string) (Session, error) {
	if email == "" || len(email) > 254 {
		return Session{}, ErrInvalidCredentials
	}

	normalizedEmail := helpers.NormalizeEmail(email)
	validatedEmail := helpers.ValidateEmail(normalizedEmail)

	if !validatedEmail {
		return Session{}, ErrInvalidCredentials
	}

	if !s.loginEmailLimiter.Allow(normalizedEmail) {
		return Session{}, ErrLoginRateLimited
	}

	if len(password) < 8 || len(password) > 255 {
		return Session{}, ErrInvalidCredentials
	}

	user, err := s.store.getUserByEmail(ctx, normalizedEmail)
	if errors.Is(err, sql.ErrNoRows) {
		_, err := runDummyArgon2Hash(password)
		if err != nil {
			return Session{}, fmt.Errorf("compare dummy password hash: %w", err)
		}
		return Session{}, ErrInvalidCredentials
	}
	if err != nil {
		return Session{}, fmt.Errorf("get user by email: %w", err)
	}

	match, err := argon2id.ComparePasswordAndHash(password, user.PasswordHash)
	if err != nil {
		return Session{}, fmt.Errorf("compare password hash: %w", err)

	}
	if !match {
		return Session{}, ErrInvalidCredentials
	}

	verified, err := s.store.checkEmailVerification(ctx, user.UserID)
	if err != nil {
		return Session{}, err
	}
	if verified != true {
		return Session{}, ErrNotVerified
	}

	token, err := tokens.GenerateSessionToken()
	if err != nil {
		slog.Error(
			"unable to generate session token",
			"request_id", requestlog.GetRequestID(ctx),
			"error", err,
		)
		return Session{}, fmt.Errorf("unable to generate session token: %w", err)
	}

	tokenHash := tokens.HashSessionToken(token)

	params := CreateSessionParams{
		UserID:    user.UserID,
		Token:     token,
		TokenHash: tokenHash,
	}

	session, err := s.store.createSession(ctx, params)
	if err != nil {
		return Session{}, fmt.Errorf("unable to create session: %w", err)
	}

	return session, nil

}

func (s Service) PasswordResetSendEmail(ctx context.Context, email string) error {

	if email == "" || len(email) > 254 {
		return ErrInvalidCredentials
	}

	normalizedEmail := helpers.NormalizeEmail(email)
	validatedEmail := helpers.ValidateEmail(normalizedEmail)

	if !validatedEmail {
		return ErrInvalidCredentials
	}

	if !s.loginEmailLimiter.Allow(normalizedEmail) {
		return ErrLoginRateLimited
	}

	user, err := s.store.getUserByEmail(ctx, normalizedEmail)
	if err != nil {
		return fmt.Errorf("Unable to get user: %w", err)
	}

	verified, err := s.store.checkEmailVerification(ctx, user.UserID)
	if err != nil {
		return err
	}
	if verified != true {
		return ErrNotVerified
	}

	token, err := tokens.GenerateSessionToken()
	if err != nil {
		return err
	}

	tokenHash := tokens.HashRegistrationCode(token)

	expiration := time.Now().Add(30 * time.Minute)

	err = s.store.createPasswordResetToken(ctx, user.UserID, tokenHash, expiration)
	if err != nil {
		return err
	}

	data := models.PasswordResetEmailData{
		Token: token,
		Email: user.Email,
	}

	err = clients.SendPasswordResetEmail(data)
	if err != nil {
		return err
	}

	return nil

}

func (s Service) PasswordReset(ctx context.Context, token, password string) error {

	if len(token) != 64 {
		return errors.New("invalid reset token")
	}

	if _, err := hex.DecodeString(token); err != nil {
		return errors.New("invalid reset token")
	}

	tokenHash := tokens.HashRegistrationCode(token)

	if len(password) < 8 || len(password) > 255 {
		return ErrInvalidCredentials
	}

	valid := PasswordValidateLength(password)
	if valid != true {
		return errors.New("invalid password length")
	}

	passwordHash, err := HashPassword(password)
	if err != nil {
		return errors.New("unable to hash password")
	}

	return s.store.resetPassword(ctx, tokenHash, passwordHash)
}

func (s Service) PasswordUpdate(ctx context.Context, userID, password string) error {
	if userID == "" {
		return errors.New("user is required")
	}

	if !PasswordValidateLength(password) {
		return ErrInvalidPassword
	}

	passwordHash, err := HashPassword(password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	if err := s.store.updatePassword(ctx, userID, passwordHash); err != nil {
		return fmt.Errorf("update password: %w", err)
	}

	return nil
}
