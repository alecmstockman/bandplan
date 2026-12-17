package images

import (
	requestlog "bandplan/internal/logging"
	"bandplan/internal/storage"
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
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

func (s Service) ServiceCreatePermSongImage(ctx context.Context, imageID, bandSlug string) (string, error) {
	if imageID == "" {
		return "", errors.New("ServiceCreatePermSongImage - image ID is empty")
	}

	browserPath, err := url.JoinPath(
		s.storage.PublicURL,
		"song-images",
		bandSlug,
		imageID,
	)
	if err != nil {
		return "", fmt.Errorf("ServiceCreatePermSongImage - build browser path: %w", err)
	}

	sizes := []string{"small", "medium", "large"}
	copiedKeys := make([]string, 0, len(sizes))
	for _, size := range sizes {
		sourceKey := fmt.Sprintf("temp-images/%s/%s/%s.webp", bandSlug, imageID, size)
		destinationKey := fmt.Sprintf("song-images/%s/%s/%s.webp", bandSlug, imageID, size)

		if err := s.storage.Copy(ctx, sourceKey, destinationKey); err != nil {
			for _, key := range copiedKeys {
				if deleteErr := s.storage.Delete(ctx, key); deleteErr != nil {
					slog.Warn("unable to roll back song image", "request_id", requestlog.GetRequestID(ctx), "image_id", imageID, "object_key", key, "error", deleteErr)
				}
			}
			return "", fmt.Errorf("ServiceCreatePermSongImage - copy %s image: %w", size, err)
		}
		copiedKeys = append(copiedKeys, destinationKey)
	}

	if err := s.ServiceDeleteTempSongImageVersions(ctx, imageID, bandSlug); err != nil {
		slog.Warn("unable to delete temporary song images", "request_id", requestlog.GetRequestID(ctx), "image_id", imageID, "error", err)
	}

	return browserPath, nil
}

func (s Service) ServiceDeleteArtworkImageVersions(ctx context.Context, imageID, bandSlug string) error {
	slog.Debug("deleting artwork image versions", "request_id", requestlog.GetRequestID(ctx), "image_id", imageID)

	if imageID == "" {
		return errors.New("ServiceDeleteArtworkImageVersions - image ID is empty")
	}

	sizes := []string{
		"small",
		"medium",
		"large",
	}

	var deleteErrors []error
	for _, size := range sizes {
		key := fmt.Sprintf(
			"song-images/%s/%s/%s.webp",
			bandSlug,
			imageID,
			size,
		)

		if err := s.storage.Delete(ctx, key); err != nil {
			deleteErrors = append(
				deleteErrors,
				fmt.Errorf("ServiceDeleteArtworkImageVersions - R2 delete %s image: %w", size, err),
			)
		}
	}

	key := fmt.Sprintf(
		"song-images/%s/%s",
		bandSlug,
		imageID,
	)

	if err := s.storage.Delete(ctx, key); err != nil {
		deleteErrors = append(
			deleteErrors,
			fmt.Errorf("ServiceDeleteArtworkImageVersions - R2 delete image directory: %w", err),
		)
	}

	return errors.Join(deleteErrors...)
}

func (s Service) ServiceSaveSongImageVersions(ctx context.Context, file multipart.File, imageID, bandSlug string) (string, error) {
	slog.Debug("saving song image versions", "request_id", requestlog.GetRequestID(ctx), "image_id", imageID)

	img, err := DecodeValidatedImage(file)
	if err != nil {
		return "", fmt.Errorf("ServiceSaveSongImageVersions - decode image: %w", err)
	}

	img = imaging.Fill(img, 1024, 1024, imaging.Center, imaging.Lanczos)

	sizes := map[string]int{
		"small":  128,
		"medium": 512,
		"large":  1024,
	}

	for name, size := range sizes {
		resized := imaging.Resize(img, size, size, imaging.Lanczos)

		var buffer bytes.Buffer

		err = webp.Encode(&buffer, resized, &webp.Options{Quality: 85})
		if err != nil {
			return "", fmt.Errorf("ServiceSaveSongImageVersions - encoding webp: %w", err)
		}

		objectKey := fmt.Sprintf(
			"song-images/%s/%s/%s.webp",
			bandSlug,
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
			return "", fmt.Errorf("ServiceSaveSongImageVersions - R2 save song artwork: %w", err)
		}
	}

	browserPath, err := url.JoinPath(
		s.storage.PublicURL,
		"song-images",
		bandSlug,
		imageID,
	)
	if err != nil {
		return "", fmt.Errorf("ServiceSaveSongImageVersions - build browser path: %w", err)
	}

	return browserPath, nil
}

func (s Service) ServiceDeleteTempSongImageVersions(ctx context.Context, imageID, bandSlug string) error {
	if imageID == "" {
		return errors.New("ServiceDeleteTempSongImageVersions - image ID is empty")
	}

	var deleteErrors []error
	for _, size := range []string{"small", "medium", "large"} {
		key := fmt.Sprintf("temp-images/%s/%s/%s.webp", bandSlug, imageID, size)
		if err := s.storage.Delete(ctx, key); err != nil {
			deleteErrors = append(
				deleteErrors,
				fmt.Errorf("ServiceDeleteTempSongImageVersions - delete %s image: %w", size, err),
			)
		}
	}

	return errors.Join(deleteErrors...)
}

func (s Service) ServiceSaveTempImage(ctx context.Context, file multipart.File, imageID, bandSlug, format string) (string, error) {
	slog.Debug("saving temporary image", "request_id", requestlog.GetRequestID(ctx), "image_id", imageID, "image_type", format)

	img, err := DecodeValidatedImage(file)
	if err != nil {
		return "", fmt.Errorf("ServiceSaveTempImage - decode image: %w", err)
	}

	var sizes map[string][2]int

	switch format {
	case "setlist":
		sizes = map[string][2]int{
			"small":  {256, 192},
			"medium": {512, 384},
		}

	case "song":
		sizes = map[string][2]int{
			"small":  {128, 128},
			"medium": {512, 512},
			"large":  {1024, 1024},
		}

	case "profile":
		sizes = map[string][2]int{
			"small":  {64, 64},
			"medium": {256, 256},
			"large":  {512, 512},
		}

	case "chat":
		sizes = map[string][2]int{
			"small":  {64, 64},
			"medium": {256, 256},
			"large":  {512, 512},
		}

	default:
		sizes = map[string][2]int{
			"small":  {128, 128},
			"medium": {512, 512},
			"large":  {1024, 1024},
		}
	}

	previewURL := ""
	uploadedKeys := make([]string, 0, len(sizes))
	cleanupUploads := func() {
		for _, key := range uploadedKeys {
			if deleteErr := s.storage.Delete(ctx, key); deleteErr != nil {
				slog.Warn("unable to clean up temporary image", "request_id", requestlog.GetRequestID(ctx), "image_id", imageID, "object_key", key, "error", deleteErr)
			}
		}
	}

	for name, size := range sizes {
		var resized *image.NRGBA
		if format == "event" {
			resized = imaging.Fit(img, size[0], size[1], imaging.Lanczos)
		} else {
			resized = imaging.Fill(img, size[0], size[1], imaging.Center, imaging.Lanczos)
		}

		var buffer bytes.Buffer

		err = webp.Encode(&buffer, resized, &webp.Options{Quality: 85})
		if err != nil {
			cleanupUploads()
			return "", fmt.Errorf("ServiceSaveTempImage - encoding webp: %w", err)
		}

		objectKey := fmt.Sprintf(
			"temp-images/%s/%s/%s.webp",
			bandSlug,
			imageID,
			name,
		)

		publicURL, err := s.storage.Upload(
			ctx,
			objectKey,
			&buffer,
			"image/webp",
		)

		if err != nil {
			cleanupUploads()
			return "", fmt.Errorf("ServiceSaveTempImage - R2 upload: %w", err)
		}
		uploadedKeys = append(uploadedKeys, objectKey)
		slog.Debug("uploaded temporary artwork", "request_id", requestlog.GetRequestID(ctx), "image_id", imageID, "size", name, "object_key", objectKey)

		if name == "medium" {
			previewURL = publicURL
		}
	}

	if previewURL == "" {
		return "", errors.New("ServiceSaveTempImage - temporary image preview URL was not created")
	}

	slog.Debug("created temporary image preview", "request_id", requestlog.GetRequestID(ctx), "image_id", imageID)

	return previewURL, nil
}

func (s Service) ServiceDeleteTempImage(ctx context.Context, imageID, bandSlug string) error {
	return s.deleteTempImageVersions(ctx, imageID, bandSlug, []string{"small", "medium", "large"})
}

func (s Service) deleteTempImageVersions(ctx context.Context, imageID, bandSlug string, sizes []string) error {
	slog.Debug("deleting temporary image", "request_id", requestlog.GetRequestID(ctx), "image_id", imageID)

	if imageID == "" {
		return errors.New("ServiceDeleteTempImage - image ID is empty")
	}

	var deleteErrors []error
	for _, size := range sizes {
		key := fmt.Sprintf("temp-images/%s/%s/%s.webp", bandSlug, imageID, size)
		if err := s.storage.Delete(ctx, key); err != nil {
			deleteErrors = append(deleteErrors, fmt.Errorf("delete temporary %s image from R2: %w", size, err))
		}
	}

	return errors.Join(deleteErrors...)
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

func (s Service) ServiceCreatePermEventImage(ctx context.Context, imageID, bandSlug string) (string, error) {
	if imageID == "" {
		return "", errors.New("ServiceCreatePermEventImage - image ID is empty")
	}

	sizes := []string{"small", "medium", "large"}
	for _, size := range sizes {
		sourceKey := fmt.Sprintf("temp-images/%s/%s/%s.webp", bandSlug, imageID, size)
		destinationKey := fmt.Sprintf("event-images/%s/%s/%s.webp", bandSlug, imageID, size)

		if err := s.storage.Copy(ctx, sourceKey, destinationKey); err != nil {
			return "", fmt.Errorf("ServiceCreatePermEventImage - R2 copy %s image: %w", size, err)
		}
	}

	for _, size := range sizes {
		key := fmt.Sprintf("temp-images/%s/%s/%s.webp", bandSlug, imageID, size)
		if err := s.storage.Delete(ctx, key); err != nil {
			slog.Warn("unable to delete temporary event image", "request_id", requestlog.GetRequestID(ctx), "image_id", imageID, "size", size, "object_key", key, "error", err)
		}
	}

	browserPath, err := url.JoinPath(
		s.storage.PublicURL,
		"event-images",
		bandSlug,
		imageID,
	)
	if err != nil {
		return "", fmt.Errorf("ServiceCreatePermEventImage - build browser path: %w", err)
	}

	return browserPath, nil
}

func (s Service) ServiceSaveEventImageVersions(ctx context.Context, file multipart.File, imageID, bandSlug string) (string, error) {
	slog.Debug("saving event image versions", "request_id", requestlog.GetRequestID(ctx), "image_id", imageID)

	img, err := DecodeValidatedImage(file)
	if err != nil {
		return "", fmt.Errorf("ServiceSaveEventImageVersions - decode image: %w", err)
	}

	sizes := map[string]int{
		"small":  128,
		"medium": 512,
		"large":  1024,
	}

	for name, size := range sizes {
		resized := imaging.Fit(img, size, size, imaging.Lanczos)

		var buffer bytes.Buffer

		err = webp.Encode(&buffer, resized, &webp.Options{Quality: 85})
		if err != nil {
			return "", fmt.Errorf("ServiceSaveEventImageVersions - encoding webp: %w", err)
		}

		objectKey := fmt.Sprintf(
			"event-images/%s/%s/%s.webp",
			bandSlug,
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
			return "", fmt.Errorf("ServiceSaveEventImageVersions - R2 save event image: %w", err)
		}
	}

	browserPath, err := url.JoinPath(
		s.storage.PublicURL,
		"event-images",
		bandSlug,
		imageID,
	)
	if err != nil {
		return "", fmt.Errorf("ServiceSaveEventImageVersions - build browser path: %w", err)
	}

	return browserPath, nil
}
