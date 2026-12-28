package songs

import (
	"bandplan/internal/database"
	"bandplan/internal/images"
	"bandplan/internal/models"
	"bandplan/internal/notifications"
	"bandplan/internal/storage"
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

type Service struct {
	store         *Store
	storage       *storage.R2Storage
	images        *images.Service
	notifications *notifications.Service
}

type Store struct {
	db *sql.DB
}

func NewService(store *Store, r2 *storage.R2Storage, imageService *images.Service, notifications *notifications.Service) *Service {
	return &Service{store: store, storage: r2, images: imageService, notifications: notifications}
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s Service) SongsPage(ctx context.Context, user models.User, band models.Band) (models.MenuPageData, error) {

	songs, err := database.SongsTableGetAllSongsSummariesByBandID(ctx, s.store.db, band.BandID)
	if err != nil {
		return models.MenuPageData{}, fmt.Errorf("unable to get songs from DB: %w", err)
	}

	setlists, err := s.store.setlistsByBandAndUser(ctx, band.BandID, user.UserID)
	if err != nil {
		return models.MenuPageData{}, fmt.Errorf("unable to get setlists: %w", err)
	}

	data := models.MenuPageData{
		User:     user,
		Band:     band,
		Songs:    songs,
		Setlists: setlists,
	}
	return data, nil
}

func (s Service) SongData(ctx context.Context, user models.User, band models.Band, songID string) (models.SongPageData, error) {

	song, err := s.store.getSongBySongID(ctx, songID, band.BandID)
	if err != nil {
		return models.SongPageData{}, fmt.Errorf("get song %s from database: %w", songID, err)
	}

	data := models.SongPageData{
		User: user,
		Band: band,
		Song: song,
	}

	return data, nil
}

func (s Service) SongPage(ctx context.Context, user models.User, band models.Band, songID string) (models.SongPageData, error) {

	song, err := s.store.getSongBySongID(ctx, songID, band.BandID)
	if err != nil {
		return models.SongPageData{}, err
	}

	setlists, err := s.store.setlistsByBandAndUser(ctx, band.BandID, user.UserID)
	if err != nil {
		return models.SongPageData{}, err
	}

	data := models.SongPageData{
		User:     user,
		Band:     band,
		Song:     song,
		Setlists: setlists,
	}

	return data, nil
}

func (s Service) SongDelete(ctx context.Context, user models.User, band models.Band, songID string) error {
	imageID, artworkPath, err := s.store.getImageIDAndPathBySongID(
		ctx,
		songID,
		band.BandID,
		user.UserID,
	)
	if err != nil {
		return fmt.Errorf("load authorized song artwork: %w", err)
	}

	if err := s.ServiceDeleteSongArtwork(ctx, imageID, artworkPath, band); err != nil {
		return err
	}

	err = s.store.deleteSongByID(ctx, songID, band.BandID, user.UserID)
	if err != nil {
		return fmt.Errorf("delete song %s: %w", songID, err)
	}

	return nil
}

func (s Service) ServiceDeleteSongArtwork(ctx context.Context, imageID, artworkPath string, band models.Band) error {
	if imageID == "" || artworkPath == "" {
		return nil
	}
	if _, err := uuid.Parse(imageID); err != nil {
		return fmt.Errorf("invalid stored song artwork ID: %w", err)
	}

	localArtworkPath := "/static/uploads/song-images/" + imageID
	storedArtworkPath, err := url.JoinPath(
		s.storage.PublicURL,
		"song-images",
		band.Slug,
		imageID,
	)
	if err != nil {
		return fmt.Errorf("build song artwork path: %w", err)
	}

	switch artworkPath {
	case localArtworkPath:
		if err := deleteITunesArtworkImageVersions(imageID); err != nil {
			return fmt.Errorf("delete imported song artwork: %w", err)
		}
	case storedArtworkPath:
		if err := s.images.ServiceDeleteArtworkImageVersions(ctx, imageID, band.Slug); err != nil {
			return fmt.Errorf("delete song artwork: %w", err)
		}
	}

	return nil
}

func deleteITunesArtworkImageVersions(imageID string) error {
	if _, err := uuid.Parse(imageID); err != nil {
		return fmt.Errorf("invalid imported artwork ID: %w", err)
	}

	uploadDir := filepath.Join("static", "uploads", "song-images", imageID)
	if err := os.RemoveAll(uploadDir); err != nil {
		return fmt.Errorf("delete imported artwork: %w", err)
	}

	return nil
}
