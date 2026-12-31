package registration

import (
	"bandplan/internal/auth"
	"bandplan/internal/models"
	"bandplan/internal/tokens"
	"context"
	"database/sql"
	"errors"
	"log"
	"time"
	"unicode/utf8"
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

func (s Service) RegistrationLoadAccessData(ctx context.Context, registrationToken, accessCode string) (RegistrationPages, error) {

	var user UserRegistration

	if registrationToken != "" {

		valid := tokens.ValidateTokenLength(registrationToken)
		if valid == false {
			return RegistrationPages{}, registrationError(RegistrationInvalid, errors.New("invalid registration id"))
		}

		registrationTokenHash := tokens.HashRegistrationCode(registrationToken)

		registeredUser, err := s.store.UsersRegTableGetRegistrationToken(ctx, registrationTokenHash)
		if err != nil {
			return RegistrationPages{}, classifyRegistrationError(err)
		}
		user = registeredUser

	}

	data := RegistrationPages{
		AccessCode:        accessCode,
		RegistrationToken: registrationToken,
		User:              user,
	}

	return data, nil
}

func (s Service) RegistrationSaveUserProfile(ctx context.Context, user UserRegistration) (UserRegistration, error) {
	if user.RegistrationToken != "" {
		valid := tokens.ValidateTokenLength(user.RegistrationToken)
		if valid != true {
			return UserRegistration{}, registrationError(RegistrationInvalid, errors.New("invalid registration token"))
		}

		registrationToken := user.RegistrationToken
		user.RegistrationTokenHash = tokens.HashRegistrationCode(registrationToken)

		updatedUser, err := s.store.UsersRegTableUpdateInitialUser(ctx, user)
		if err != nil {
			log.Println("   Unable to update initial user registration")
			return UserRegistration{}, classifyRegistrationError(err)
		}
		updatedUser.RegistrationToken = registrationToken
		return updatedUser, nil
	}

	newRegistrationToken, err := tokens.GenerateSessionToken()
	if err != nil {
		return UserRegistration{}, registrationError(RegistrationInternal, err)
	}

	newRegistrationTokenHash := tokens.HashRegistrationCode(newRegistrationToken)

	user.RegistrationTokenHash = newRegistrationTokenHash

	err = s.store.UsersRegTableDeleteExpiredUserByEmail(ctx, user.Email)
	if err != nil {
		return UserRegistration{}, classifyRegistrationError(err)
	}

	newUser, err := s.store.UsersRegTableCreateInititialUser(ctx, user)
	if err != nil {
		log.Println("   Unable to create initial user registration")
		return UserRegistration{}, classifyRegistrationError(err)
	}

	newUser.RegistrationToken = newRegistrationToken

	return newUser, nil
}

func (s Service) RegistrationSavePassword(ctx context.Context, registrationToken, password string) (UserRegistration, error) {
	valid := tokens.ValidateTokenLength(registrationToken)
	if valid == false {
		return UserRegistration{}, registrationError(RegistrationInvalid, errors.New("invalid registration id"))
	}

	registrationTokenHash := tokens.HashRegistrationCode(registrationToken)

	user, err := s.store.UsersRegTableGetRegistrationToken(ctx, registrationTokenHash)
	if err != nil {
		return UserRegistration{}, classifyRegistrationError(err)
	}

	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		return UserRegistration{}, registrationError(RegistrationInternal, err)
	}

	user.PasswordHash = passwordHash

	return user, nil
}

func (s Service) RegistrationBandPageSubmit(ctx context.Context, registrationToken, bandName string) (RegistrationPages, error) {

	valid := tokens.ValidateTokenLength(registrationToken)
	if valid == false {
		return RegistrationPages{}, registrationError(RegistrationInvalid, errors.New("invalid registration id"))
	}

	registrationTokenHash := tokens.HashRegistrationCode(registrationToken)

	user, err := s.store.UsersRegTableGetRegistrationToken(ctx, registrationTokenHash)
	if err != nil {
		return RegistrationPages{}, classifyRegistrationError(err)
	}

	if bandName == "" || utf8.RuneCountInString(bandName) > 100 {
		return RegistrationPages{}, registrationError(RegistrationInvalid, errors.New("invalid band name entry"))
	}

	data := RegistrationPages{
		RegistrationToken: registrationToken,
		BandName:          bandName,
		User:              user,
	}

	return data, nil
}

func (s Service) RegistrationCreateAccessCode(ctx context.Context, user models.User, band models.Band) (string, error) {
	if !user.Permissions.ManageMembers {
		return "", registrationError(RegistrationForbidden, errors.New("user cannot manage members"))
	}

	code := tokens.GenerateAccessCode()
	codeHash := tokens.HashRegistrationCode(code)

	expiresAt := time.Now().Add(24 * time.Hour).UTC()

	err := s.store.AccessCodesTablesCreateCode(ctx, band.BandID, user.UserID, codeHash, expiresAt)
	if err != nil {
		return "", classifyRegistrationError(err)
	}

	return code, nil
}
