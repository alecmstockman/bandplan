package images

import (
	requestlog "bandplan/src/logging"
	"bandplan/src/storage"
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"mime/multipart"
	"net/url"

	"github.com/chai2010/webp"
	"github.com/disintegration/imaging"
)

type Service struct {
	storage *storage.R2Storage
}

func NewService(r2 *storage.R2Storage) *Service {
	return &Service{storage: r2}
}

func (s Service) SaveProfileImageVersions(ctx context.Context, file multipart.File, imageID, userSlug string) (string, error) {
	slog.Debug("saving profile image versions", "request_id", requestlog.GetRequestID(ctx), "image_id", imageID)

	img, err := DecodeValidatedImage(file)
	if err != nil {
		return "", fmt.Errorf("ServiceSaveProfileImageVersions - decode image: %w", err)
	}

	img = imaging.Fill(img, 512, 512, imaging.Center, imaging.Lanczos)

	sizes := map[string]int{
		"small":  64,
		"medium": 256,
		"large":  512,
	}

	for name, size := range sizes {
		resized := imaging.Resize(img, size, size, imaging.Lanczos)

		var buffer bytes.Buffer

		err = webp.Encode(&buffer, resized, &webp.Options{Quality: 85})
		if err != nil {
			return "", fmt.Errorf("ServiceSaveProfileImageVersions - encoding webp: %w", err)
		}

		objectKey := fmt.Sprintf(
			"profile-images/%s/%s/%s.webp",
			userSlug,
			imageID,
			name,
		)

		_, err := s.storage.Upload(
			ctx,
			objectKey,
			&buffer,
			"image/webp",
		)
		if err != nil {
			return "", fmt.Errorf("ServiceSaveProfileImageVersions - R2 save profile image: %w", err)
		}
	}

	browserPath, err := url.JoinPath(
		s.storage.PublicURL,
		"profile-images",
		userSlug,
		imageID,
	)
	if err != nil {
		return "", fmt.Errorf("ServiceSaveProfileImageVersions - build browser path: %w", err)
	}

	return browserPath, nil
}

func (s Service) DeleteProfileImageVersions(ctx context.Context, imageID, userSlug string) error {
	slog.Debug("deleting profile image versions", "request_id", requestlog.GetRequestID(ctx), "image_id", imageID)

	if imageID == "" {
		return errors.New("ServiceDeleteProfileImageVersions - image ID is empty")
	}

	sizes := []string{
		"small",
		"medium",
		"large",
	}

	for _, size := range sizes {
		key := fmt.Sprintf(
			"profile-images/%s/%s/%s.webp",
			userSlug,
			imageID,
			size,
		)

		err := s.storage.Delete(ctx, key)
		if err != nil {
			return fmt.Errorf("ServiceDeleteProfileImageVersions - R2 delete %s image: %w", size, err)
		}
	}

	key := fmt.Sprintf(
		"profile-images/%s/%s",
		userSlug,
		imageID,
	)

	err := s.storage.Delete(ctx, key)
	if err != nil {
		return fmt.Errorf("ServiceDeleteProfileImageVersions - R2 delete image directory: %w", err)
	}

	return nil
}
