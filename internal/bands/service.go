package bands

import (
	"bandplan/internal/images"
	"database/sql"
)

type Service struct {
	db     *sql.DB
	images *images.Service
}

func NewService(db *sql.DB, imageService *images.Service) *Service {
	return &Service{db: db, images: imageService}
}
