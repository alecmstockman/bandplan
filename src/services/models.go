package services

import "database/sql"

type Service struct {
	DB                *sql.DB
	LoginEmailLimiter LoginLimiter
	PushPresence      PushPresenceChecker
}

type PushPresenceChecker interface {
	IsActive(userID, endpoint string) bool
}
