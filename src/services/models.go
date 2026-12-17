package services

type Service struct {
	LoginEmailLimiter LoginLimiter
	PushPresence      PushPresenceChecker
}

type PushPresenceChecker interface {
	IsActive(userID, endpoint string) bool
}
