package bands

import (
	"bandplan/internal/images"
	"bandplan/src/services"
)

type Service struct {
	services *services.Service
	images   *images.Service
}

func NewService(services *services.Service, imageService *images.Service) *Service {
	return &Service{services: services, images: imageService}
}
