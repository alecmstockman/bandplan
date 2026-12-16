package calendar

import "bandplan/src/storage"

type Service struct {
	storage *storage.R2Storage
}

func NewService() *Service {
	return &Service{}
}
