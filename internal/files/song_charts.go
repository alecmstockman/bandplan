package files

import (
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"net/url"
	"strings"
)

func (s Service) SongChartUpload(ctx context.Context, file multipart.File, fileID, bandSlug, titleSlug, contentType string) (string, error) {
	if fileID == "" {
		return "", errors.New("chart file ID is empty")
	}
	bandSlug = strings.TrimSpace(bandSlug)
	if bandSlug == "" {
		return "", errors.New("chart band slug is empty")
	}
	titleSlug = strings.TrimSpace(titleSlug)
	if titleSlug == "" {
		return "", errors.New("chart title slug is empty")
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	key := fmt.Sprintf("%s/charts/%s/%s", bandSlug, titleSlug, fileID)
	publicURL, err := s.storage.Upload(ctx, key, file, contentType)
	if err != nil {
		return "", fmt.Errorf("upload song chart to R2: %w", err)
	}
	return publicURL, nil
}

func (s Service) SongChartDelete(ctx context.Context, chartURL string) error {
	chartURL = strings.TrimSpace(chartURL)
	if chartURL == "" {
		return nil
	}

	publicURL, err := url.Parse(s.storage.PublicURL)
	if err != nil {
		return fmt.Errorf("parse R2 public URL: %w", err)
	}
	storedURL, err := url.Parse(chartURL)
	if err != nil {
		return fmt.Errorf("parse stored chart URL: %w", err)
	}
	if storedURL.Scheme != publicURL.Scheme || storedURL.Host != publicURL.Host {
		return errors.New("stored chart URL does not belong to configured R2 storage")
	}

	pathPrefix := strings.TrimSuffix(publicURL.Path, "/") + "/"
	if !strings.HasPrefix(storedURL.Path, pathPrefix) {
		return errors.New("stored chart URL is outside configured R2 storage path")
	}
	key := strings.TrimPrefix(storedURL.Path, pathPrefix)
	if key == "" {
		return errors.New("stored chart URL has no object key")
	}
	if err := s.storage.Delete(ctx, key); err != nil {
		return fmt.Errorf("delete song chart from R2: %w", err)
	}
	return nil
}
