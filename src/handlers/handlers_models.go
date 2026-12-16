package handlers

import (
	"bandplan/internal/accountverification"
	"bandplan/internal/auth"
	"bandplan/src/realtime"
	"bandplan/src/services"
	"bandplan/src/storage"
	"database/sql"
	"html/template"
)

type Handler struct {
	DB                  *sql.DB
	Tmpl                *template.Template
	Storage             *storage.R2Storage
	Hub                 *realtime.Hub
	Services            *services.Service
	AccountVerification *accountverification.Service
	SessionCookieSecure bool
}

// AuthContext is retained for handlers that have not migrated to internal/auth.
type AuthContext = auth.Context
