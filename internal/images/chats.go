package images

import (
	requestlog "bandplan/internal/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
)

func (s Service) ServiceCreatePermChatImage(ctx context.Context, imageID, bandSlug, setlistSlug string) (string, error) {
	slog.Debug("creating permanent chat image", "request_id", requestlog.GetRequestID(ctx), "image_id", imageID)

	if imageID == "" {
		return "", errors.New("ServiceCreatePermChatImage - image ID is empty")
	}

	sizes := []string{"small", "medium", "large"}
	for _, name := range sizes {
		sourceKey := fmt.Sprintf(
			"temp-images/%s/%s/%s.webp",
			bandSlug,
			imageID,
			name,
		)

		destinationKey := fmt.Sprintf(
			"chat-images/%s/%s/%s/%s.webp",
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
			return "", fmt.Errorf("ServiceCreatePermChatImage - R2 copy %s image: %w", name, err)
		}

	}

	browserPath, err := url.JoinPath(
		s.storage.PublicURL,
		"chat-images",
		bandSlug,
		setlistSlug,
		imageID,
	)
	if err != nil {
		return "", fmt.Errorf("ServiceCreatePermChatImage - build browser path: %w", err)
	}

	if err := s.deleteTempImageVersions(ctx, imageID, bandSlug, sizes); err != nil {
		slog.Warn("unable to delete temporary chat image", "request_id", requestlog.GetRequestID(ctx), "image_id", imageID, "error", err)
	}

	return browserPath, nil
}
