package events

import (
	"bandplan/internal/files"
	"bandplan/internal/images"
	"html/template"
)

type Handler struct {
	tmpl    *template.Template
	images  *images.Service
	files   *files.Service
	service *Service
}

func NewHandler(
	tmpl *template.Template,
	imageService *images.Service,
	fileService *files.Service,
	service *Service,
) *Handler {
	return &Handler{tmpl: tmpl, images: imageService, files: fileService, service: service}
}
