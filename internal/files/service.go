package files

import (
	"bandplan/internal/storage"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"mime/multipart"
	"net/url"
	"strings"
)

type Service struct {
	storage *storage.R2Storage
	store   *Store
}

type Store struct {
	db *sql.DB
}

func NewService(r2 *storage.R2Storage, store *Store) *Service {
	return &Service{storage: r2, store: store}
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s Service) UploadBandFile(ctx context.Context, file multipart.File, fileID, bandSlug, fileType, contentType string) (string, error) {
	bandSlug = strings.TrimSpace(bandSlug)
	if fileID == "" || bandSlug == "" || BandFileLabel(fileType) == "" {
		return "", errors.New("band file requires an ID, band slug, and valid type")
	}
	key := fmt.Sprintf("%s/files/%s/%s", bandSlug, fileType, fileID)
	publicURL, err := s.storage.Upload(ctx, key, file, contentType)
	if err != nil {
		return "", fmt.Errorf("upload band file to R2: %w", err)
	}
	return publicURL, nil
}

func (s Service) DeleteBandFile(ctx context.Context, fileURL string) error {
	fileURL = strings.TrimSpace(fileURL)
	if fileURL == "" {
		return nil
	}
	publicURL, err := url.Parse(s.storage.PublicURL)
	if err != nil {
		return fmt.Errorf("parse R2 public URL: %w", err)
	}
	storedURL, err := url.Parse(fileURL)
	if err != nil {
		return fmt.Errorf("parse stored band file URL: %w", err)
	}
	if storedURL.Scheme != publicURL.Scheme || storedURL.Host != publicURL.Host {
		return errors.New("stored band file URL does not belong to configured R2 storage")
	}
	pathPrefix := strings.TrimSuffix(publicURL.Path, "/") + "/"
	if !strings.HasPrefix(storedURL.Path, pathPrefix) {
		return errors.New("stored band file URL is outside configured R2 storage path")
	}
	key := strings.TrimPrefix(storedURL.Path, pathPrefix)
	if key == "" {
		return errors.New("stored band file URL has no object key")
	}
	if err := s.storage.Delete(ctx, key); err != nil {
		return fmt.Errorf("delete band file from R2: %w", err)
	}
	return nil
}
