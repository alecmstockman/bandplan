package reminders

import (
	"context"
	"log/slog"
	"time"
)

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func Run(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := processDueReminders(ctx); err != nil {
				slog.Error(
					"process due reminders",
					"error", err,
				)
			}
		}
	}
}

func processDueReminders(ctx context.Context) error {
	return nil
}
