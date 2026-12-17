package chats

import "bandplan/internal/images"

type Service struct {
	artwork *images.Service
}

func NewService(artwork *images.Service) *Service {
	return &Service{artwork: artwork}
}
