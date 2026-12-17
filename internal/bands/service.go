package bands

import "bandplan/src/services"

type Service struct {
	services *services.Service
}

func NewService(services *services.Service) *Service {
	return &Service{services: services}
}
