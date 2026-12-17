package calendar

import "bandplan/internal/storage"

type Service struct {
	storage *storage.R2Storage
}

func NewService() *Service {
	return &Service{}
}
