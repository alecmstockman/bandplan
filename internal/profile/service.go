package profile

import (
	"bandplan/internal/accountverification"
	"bandplan/internal/clients"
	"bandplan/internal/images"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"mime/multipart"
	"strings"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

var (
	errEmailInUse    = errors.New("email address is already in use")
	errSaveImagePath = errors.New("could not save profile image path")
)

type Service struct {
	store        *Store
	images       *images.Service
	verification *accountverification.Service
}

func NewService(store *Store, imageService *images.Service, verification *accountverification.Service) *Service {
	return &Service{store: store, images: imageService, verification: verification}
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Service) Page(ctx context.Context, user models.User, band models.Band) (models.MenuPageData, error) {
	notifications, err := s.store.notifications(ctx, band.BandID, user.UserID)
	if err != nil {
		return models.MenuPageData{}, err
	}

	return models.MenuPageData{
		User:          user,
		Band:          band,
		Notifications: notifications,
	}, nil
}

func (s *Service) MemberPage(ctx context.Context, user models.User, band models.Band, memberID string) (UserPageData, error) {
	member, err := s.store.getBandMemberByID(ctx, band.BandID, memberID)
	if err != nil {
		return UserPageData{}, err
	}

	notifications, err := s.store.notifications(ctx, band.BandID, user.UserID)
	if err != nil {
		return UserPageData{}, err
	}

	return UserPageData{
		User:          user,
		Band:          band,
		Member:        member,
		Notifications: notifications,
	}, nil
}

func (s *Service) Update(ctx context.Context, user models.User) (UpdateResult, error) {
	user.Name = strings.TrimSpace(user.FirstName + " " + user.LastName)
	emailChanged, err := s.store.updateProfile(ctx, user)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return UpdateResult{}, fmt.Errorf("%w: %w", errEmailInUse, err)
		}
		return UpdateResult{}, err
	}

	result := UpdateResult{EmailChanged: emailChanged}
	if emailChanged {
		result.VerificationError = s.verification.SendAccountVerificationEmail(ctx, user.UserID, user.Email)
	}
	return result, nil
}

func (s *Service) AddPicture(ctx context.Context, user models.User, file multipart.File) error {
	imageID := uuid.New().String()
	browserPath, err := s.images.SaveProfileImageVersions(ctx, file, imageID, user.Slug)
	if err != nil {
		return fmt.Errorf("save profile image %s: %w", imageID, err)
	}

	if err := s.store.updateProfileImage(ctx, user.UserID, imageID, browserPath); err != nil {
		return fmt.Errorf("%w for image %s: %w", errSaveImagePath, imageID, err)
	}

	if err := s.images.DeleteProfileImageVersions(ctx, user.ProfileImageID, user.Slug); err != nil {
		slog.Warn("unable to delete previous profile image",
			"request_id", requestlog.GetRequestID(ctx),
			"user_id", user.UserID,
			"image_id", user.ProfileImageID,
			"error", err,
		)
	}

	slog.Info("updated profile image",
		"request_id", requestlog.GetRequestID(ctx),
		"user_id", user.UserID,
		"image_id", imageID,
	)
	return nil
}

func (s *Service) SendFeedback(user models.User, bandID, feedback string) error {
	return clients.SendFeedbackEmail(user, bandID, feedback)
}
