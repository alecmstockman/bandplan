package bands

import (
	"bandplan/internal/images"
	"database/sql"
)

type Service struct {
	store  *Store
	images *images.Service
}

type Store struct {
	db *sql.DB
}

func NewService(store *Store, imageService *images.Service) *Service {
	return &Service{store: store, images: imageService}
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}
