package setlists

import (
	"bandplan/internal/database"
	"bandplan/internal/helpers"
	"bandplan/internal/images"
	"bandplan/internal/models"
	"bandplan/internal/notifications"
	"bandplan/internal/realtime"
	"context"
	"log"
	"strings"

	"github.com/google/uuid"
)

type Service struct {
	notifications *notifications.Service
	images        *images.Service
	hub           *realtime.Hub
}

func NewService(notifications *notifications.Service, imageService *images.Service, hub *realtime.Hub) *Service {
	return &Service{notifications: notifications, images: imageService, hub: hub}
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

	if err := database.SetlistsTableCreateSetlist(setlist); err != nil {
		log.Printf("   Unable to create setlist %v in setlists table: %v\n", title, err)
		return models.Setlist{}, err
	}

	return setlist, nil
}
