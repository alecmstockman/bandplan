package images

import (
	requestlog "bandplan/internal/logging"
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

func (s Service) ServiceSaveBandImageVersions(ctx context.Context, file multipart.File, imageID, bandSlug string) (string, error) {
	slog.Debug("saving band image versions", "request_id", requestlog.GetRequestID(ctx), "image_id", imageID)

	img, err := DecodeValidatedImage(file)
	if err != nil {
		return "", fmt.Errorf("ServiceSaveBandImageVersions - decode image: %w", err)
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

		if err := webp.Encode(&buffer, resized, &webp.Options{Quality: 85}); err != nil {
			return "", fmt.Errorf("ServiceSaveBandImageVersions - encoding webp: %w", err)
		}

		objectKey := fmt.Sprintf(
			"band-images/%s/%s/%s.webp",
			bandSlug,
			imageID,
			name,
		)

		if _, err := s.storage.Upload(
			ctx,
			objectKey,
			&buffer,
			"image/webp",
		); err != nil {
			return "", fmt.Errorf("ServiceSaveBandImageVersions - R2 save band image: %w", err)
		}
	}

	browserPath, err := url.JoinPath(
		s.storage.PublicURL,
		"band-images",
		bandSlug,
		imageID,
	)
	if err != nil {
		return "", fmt.Errorf("ServiceSaveBandImageVersions - build browser path: %w", err)
	}

	return browserPath, nil
}

func (s Service) ServiceDeleteBandImageVersions(ctx context.Context, imageID, bandSlug string) error {
	slog.Debug("deleting band image versions", "request_id", requestlog.GetRequestID(ctx), "image_id", imageID)

	if imageID == "" {
		return errors.New("ServiceDeleteBandImageVersions - image ID is empty")
	}

	sizes := []string{
		"small",
		"medium",
		"large",
	}

	for _, size := range sizes {
		key := fmt.Sprintf(
			"band-images/%s/%s/%s.webp",
			bandSlug,
			imageID,
			size,
		)

		if err := s.storage.Delete(ctx, key); err != nil {
			return fmt.Errorf("ServiceDeleteBandImageVersions - R2 delete %s image: %w", size, err)
		}
	}

	key := fmt.Sprintf(
		"band-images/%s/%s",
		bandSlug,
		imageID,
	)

	if err := s.storage.Delete(ctx, key); err != nil {
		return fmt.Errorf("ServiceDeleteBandImageVersions - R2 delete image directory: %w", err)
	}

	return nil
}
