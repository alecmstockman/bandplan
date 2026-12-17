package images

import (
	requestlog "bandplan/internal/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
)

func (s Service) ServiceDeleteEventImageVersions(ctx context.Context, imageID, bandSlug string) error {
	slog.Debug("deleting event image versions", "request_id", requestlog.GetRequestID(ctx), "image_id", imageID)

	if imageID == "" {
		return errors.New("ServiceDeleteEventImageVersions - image ID is empty")
	}

	sizes := []string{
		"small",
		"medium",
		"large",
	}

	for _, size := range sizes {
		key := fmt.Sprintf(
			"event-images/%s/%s/%s.webp",
			bandSlug,
			imageID,
			size,
		)

		err := s.storage.Delete(ctx, key)
		if err != nil {
			return fmt.Errorf("ServiceDeleteEventImageVersions - R2 delete %s image: %w", size, err)
		}
	}

	key := fmt.Sprintf(
		"event-images/%s/%s",
		bandSlug,
		imageID,
	)

	err := s.storage.Delete(ctx, key)
	if err != nil {
		return fmt.Errorf("ServiceDeleteEventImageVersions - R2 delete image directory: %w", err)
	}

	return nil
}
