package images

import (
	requestlog "bandplan/internal/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
)

func (s Service) ServiceCreatePermSetlistImage(ctx context.Context, imageID, bandSlug, setlistSlug string) (string, error) {
	slog.Debug("creating permanent setlist image", "request_id", requestlog.GetRequestID(ctx), "image_id", imageID)

	if imageID == "" {
		return "", errors.New("ServiceCreatePermSetlistImage - image ID is empty")
	}

	sizes := []string{"small", "medium"}
	for _, name := range sizes {
		sourceKey := fmt.Sprintf(
			"temp-images/%s/%s/%s.webp",
			bandSlug,
			imageID,
			name,
		)

		destinationKey := fmt.Sprintf(
			"setlist-images/%s/%s/%s/%s.webp",
			bandSlug,
			setlistSlug,
			imageID,
			name,
		)

		err := s.storage.Copy(
			ctx,
			sourceKey,
			destinationKey,
		)
		if err != nil {
			return "", fmt.Errorf("ServiceCreatePermSetlistImage - R2 copy %s image: %w", name, err)
		}

	}

	browserPath, err := url.JoinPath(
		s.storage.PublicURL,
		"setlist-images",
		bandSlug,
		setlistSlug,
		imageID,
	)
	if err != nil {
		return "", fmt.Errorf("ServiceCreatePermSetlistImage - build browser path: %w", err)
	}

	if err := s.deleteTempImageVersions(ctx, imageID, bandSlug, sizes); err != nil {
		slog.Warn("unable to delete temporary setlist artwork", "request_id", requestlog.GetRequestID(ctx), "image_id", imageID, "error", err)
	}

	return browserPath, nil
}

func (s Service) ServiceDeleteSetlistImageVersions(ctx context.Context, imageID, bandSlug, setlistSlug string) error {
	slog.Debug("deleting setlist image versions", "request_id", requestlog.GetRequestID(ctx), "image_id", imageID)

	if imageID == "" {
		return errors.New("ServiceDeleteSetlistImageVersions - image ID is empty")
	}

	sizes := []string{
		"small",
		"medium",
	}

	for _, size := range sizes {
		key := fmt.Sprintf(
			"setlist-images/%s/%s/%s/%s.webp",
			bandSlug,
			setlistSlug,
			imageID,
			size,
		)

		err := s.storage.Delete(ctx, key)
		if err != nil {
			return fmt.Errorf("ServiceDeleteSetlistImageVersions - R2 delete %s image: %w", size, err)
		}
	}

	key := fmt.Sprintf(
		"setlist-images/%s/%s/%s",
		bandSlug,
		setlistSlug,
		imageID,
	)

	err := s.storage.Delete(ctx, key)
	if err != nil {
		return fmt.Errorf("ServiceDeleteSetlistImageVersions - R2 delete image directory: %w", err)
	}

	return nil
}
