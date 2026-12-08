package services

import (
	"bandplan/src/storage"
	"database/sql"
)

type Service struct {
	DB                *sql.DB
	Storage           *storage.R2Storage
	LoginEmailLimiter LoginLimiter
	PushPresence      PushPresenceChecker
}

type CreateSetlistInput struct {
	Title     string
	Notes     string
	TempArtID string
}

type PushPresenceChecker interface {
	IsActive(userID, endpoint string) bool
}
