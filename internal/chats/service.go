package chats

import "bandplan/src/services"

type Service struct {
	artwork *services.Service
}

func NewService(artwork *services.Service) *Service {
	return &Service{artwork: artwork}
}
