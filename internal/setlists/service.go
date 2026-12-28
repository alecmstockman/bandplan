package setlists

import (
	"bandplan/internal/helpers"
	"bandplan/internal/images"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"bandplan/internal/notifications"
	"bandplan/internal/realtime"
	"context"
	"database/sql"
	"log"
	"log/slog"
	"strings"

	"github.com/google/uuid"
)

type Service struct {
	store         *Store
	notifications *notifications.Service
	images        *images.Service
	hub           *realtime.Hub
}

type Store struct {
	db *sql.DB
}

func NewService(store *Store, notifications *notifications.Service, imageService *images.Service, hub *realtime.Hub) *Service {
	return &Service{store: store, notifications: notifications, images: imageService, hub: hub}
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

type CreateSetlistInput struct {
	Title     string
	Notes     string
	TempArtID string
}

func (s Service) SetlistCreate(ctx context.Context, user models.User, band models.Band, input CreateSetlistInput) (models.Setlist, error) {
	log.Println("- CreateSetlist")

	title := strings.TrimSpace(input.Title)
	notes := strings.TrimSpace(input.Notes)
	artworkPath := strings.TrimSpace(input.TempArtID)
	slug := helpers.MakeSlug(title)

	if input.TempArtID != "" {
		path, err := s.images.ServiceCreatePermSetlistImage(
			ctx,
			input.TempArtID,
			band.Slug,
			slug,
		)
		if err != nil {
			log.Println("   Unable to save temporary artwork image in R2: ", err)
		} else {
			artworkPath = path
		}
	}

	setlist := models.Setlist{
		SetlistID:   uuid.New().String(),
		BandID:      band.BandID,
		Name:        title,
		Slug:        slug,
		Explicit:    false,
		Notes:       notes,
		ArtworkID:   input.TempArtID,
		ArtworkPath: artworkPath,
		CreatedBy:   user.UserID,
		UpdatedBy:   user.UserID,
	}

	if err := s.store.createSetlist(ctx, setlist); err != nil {
		log.Printf("   Unable to create setlist %v in setlists table: %v\n", title, err)
		return models.Setlist{}, err
	}

	slog.Info("created setlist", "request_id", requestlog.GetRequestID(ctx), "setlist_id", setlist.SetlistID, "band_id", band.BandID, "user_id", user.UserID)

	parentType := "setlist"
	notification := models.Notification{
		BandID:     &band.BandID,
		UserID:     user.UserID,
		Type:       models.NotificationSetlistCreated,
		ItemID:     setlist.SetlistID,
		Body:       models.NotifBodySetlistCreated,
		ParentID:   &setlist.SetlistID,
		ParentType: &parentType,
		ParentName: setlist.Name,
		CreatedBy:  user.UserID,
	}

	recipientIDs, err := s.notifications.CreateBandNotification(ctx, notification)
	if err != nil {
		slog.Error(
			"unable to create notification",
			"request_id", requestlog.GetRequestID(ctx),
			"type", notification.Type,
			"error", err,
		)
	}
	if s.hub != nil {
		for _, recipientID := range recipientIDs {
			s.hub.PublishNotification(band.BandID, recipientID)
		}
	}

	return setlist, nil
}
