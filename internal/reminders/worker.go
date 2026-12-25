package reminders

import (
	"bandplan/internal/models"
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
)

func (s *Service) Run(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	workerID := uuid.NewString()
	const batchSize = 50

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.processDueReminders(ctx, batchSize, workerID); err != nil {
				slog.Error(
					"process due reminders",
					"error", err,
				)
			}
		}
	}
}

func (s *Service) processDueReminders(ctx context.Context, batchSize int, workerID string) error {

	reminders, err := s.RemindersTablePullCurrent(ctx, batchSize, workerID)
	if err != nil {
		return err
	}

	for _, r := range reminders {

		notification := models.Notification{
			BandID:     r.BandID,
			UserID:     r.UserID,
			ReminderID: r.ReminderID,
			Type:       models.NotificationEventReminder,
			ItemID:     r.ResourceID,
			Body:       models.NotifBodyEventCreated,
			ParentName: "Reminder",
			Message:    &r.Body,
			DueDate:    nil,
			CreatedBy:  r.CreatedBy,
		}

		recipients, err := s.notifications.CreateReminderNotifications(ctx, notification, []string{r.UserID})
		if err != nil {
			slog.Error(
				"unable to create reminder notification",
				"type", notification.Type,
				"reminder_id", r.ReminderID,
				"band_id", r.BandID,
				"user_id", r.UserID,
				"error", err,
			)

			updateCtx, cancelUpdate := context.WithTimeout(context.Background(), 5*time.Second)

			err = s.RemindersTableClearClaim(updateCtx, r)
			cancelUpdate()
			if err != nil {
				slog.Error(
					"unable to clear reminder claim",
					"reminder_id", r.ReminderID,
					"error", err)
			}

		} else if len(recipients) == 0 {
			finishedAt := time.Now().UTC()
			r.CancelledAt = &finishedAt

			updateCtx, cancelUpdate := context.WithTimeout(context.Background(), 5*time.Second)

			err = s.RemindersTableUpdateReminder(updateCtx, r)
			cancelUpdate()
			if err != nil {
				slog.Error(
					"unable to cancel reminder with no eligible recipients",
					"reminder_id", r.ReminderID,
					"error", err,
				)
			}
		} else {
			for _, recipient := range recipients {
				if recipient.Created && s.hub != nil {
					s.hub.PublishNotification(*r.BandID, recipient.UserID)
				}
			}

			go func(recipients []models.ReminderNotificationResult) {
				for _, recipient := range recipients {
					userID := recipient.UserID

					if recipient.NotificationID != nil {
						r.NotificationID = recipient.NotificationID
						r.SentAt = recipient.CreatedAt
					}

					attemptedAt := time.Now().UTC()
					r.LastAttemptAt = &attemptedAt
					r.AttemptCount++
					r.LastError = nil
					r.UpdatedBy = &r.UserID

					pushCtx, cancelPush := context.WithTimeout(context.Background(), 15*time.Second)
					sentAt, err := s.notifications.SendPushToUserWithBody(pushCtx, *r.BandID, userID, models.PushEventCreated, r.ResourceID, r.Body)
					cancelPush()

					if !sentAt.IsZero() {
						r.PushSentAt = &sentAt
						if r.SentAt == nil {
							r.SentAt = &sentAt
						}
					}

					if err != nil {
						slog.Warn(
							"unable to send event created push",
							"user_id", userID,
							"band_id", r.BandID,
							"resource_type", r.ResourceType,
							"resource_id", r.ResourceID,
							"error", err,
						)

						pushErr := err.Error()
						r.LastError = &pushErr
					}

					if r.SentAt == nil {
						finishedAt := time.Now().UTC()
						if err != nil {
							r.FailedAt = &finishedAt
						} else {
							r.CancelledAt = &finishedAt
						}
					}

					updateCtx, cancelUpdate := context.WithTimeout(context.Background(), 5*time.Second)
					err = s.RemindersTableUpdateReminder(updateCtx, r)
					cancelUpdate()
					if err != nil {
						slog.Error(
							"unable to save reminder delivery outcome",
							"user_id", userID,
							"band_id", r.BandID,
							"resource_type", r.ResourceType,
							"resource_id", r.ResourceID,
							"error", err,
						)
					}
				}
			}(recipients)
		}
	}
	return nil
}
