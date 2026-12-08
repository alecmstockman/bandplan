package services

import (
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"net/url"
	"strings"

	"bandplan/src/models"
)

// Based on the song chart storage flow; kept separate until file handling is consolidated.
func (s Service) ServicesUploadBandFile(ctx context.Context, file multipart.File, fileID, bandSlug, fileType, contentType string) (string, error) {
	bandSlug = strings.TrimSpace(bandSlug)
	if fileID == "" || bandSlug == "" || models.BandFileLabel(fileType) == "" {
		return "", errors.New("band file requires an ID, band slug, and valid type")
	}
	key := fmt.Sprintf("%s/files/%s/%s", bandSlug, fileType, fileID)
	publicURL, err := s.Storage.Upload(ctx, key, file, contentType)
	if err != nil {
		return "", fmt.Errorf("upload band file to R2: %w", err)
	}
	return publicURL, nil
}

func (s Service) ServicesDeleteBandFile(ctx context.Context, fileURL string) error {
	fileURL = strings.TrimSpace(fileURL)
	if fileURL == "" {
		return nil
	}
	publicURL, err := url.Parse(s.Storage.PublicURL)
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
	if err := s.Storage.Delete(ctx, key); err != nil {
		return fmt.Errorf("delete band file from R2: %w", err)
	}
	return nil
}
