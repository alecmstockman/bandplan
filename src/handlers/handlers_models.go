package handlers

import (
	"bandplan/internal/accountverification"
	"bandplan/internal/auth"
	"bandplan/src/services"
	"html/template"
)

type Handler struct {
	Tmpl                *template.Template
	Services            *services.Service
	AccountVerification *accountverification.Service
	SessionCookieSecure bool
}

type AuthContext = auth.Context
