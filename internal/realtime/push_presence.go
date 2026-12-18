package realtime

import (
	"bandplan/internal/pushdiagnostics"
	"sync"
	"time"
)

const pushPresenceTimeout = 30 * time.Second

type pushPresenceEntry struct {
	userID    string
	endpoint  string
	expiresAt time.Time
}

type PushPresence struct {
	mu          sync.Mutex
	connections map[*Client]pushPresenceEntry
}

func NewPushPresence() *PushPresence {
	return &PushPresence{
		connections: make(map[*Client]pushPresenceEntry),
	}
}

func (p *PushPresence) update(client *Client, endpoint string, visible bool) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !visible {
		delete(p.connections, client)
		pushdiagnostics.Log("push presence cleared",
			"user_id", client.userID, "connection_id", client.connectionID,
			"endpoint_id", pushdiagnostics.EndpointID(endpoint), "reason", "hidden")
		return
	}

	p.connections[client] = pushPresenceEntry{
		userID:    client.userID,
		endpoint:  endpoint,
		expiresAt: time.Now().Add(pushPresenceTimeout),
	}
	pushdiagnostics.Log("push presence updated",
		"user_id", client.userID, "connection_id", client.connectionID,
		"endpoint_id", pushdiagnostics.EndpointID(endpoint),
		"expires_at", p.connections[client].expiresAt.UTC())
}

func (p *PushPresence) remove(client *Client) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if entry, ok := p.connections[client]; ok {
		delete(p.connections, client)
		pushdiagnostics.Log("push presence cleared",
			"user_id", client.userID, "connection_id", client.connectionID,
			"endpoint_id", pushdiagnostics.EndpointID(entry.endpoint), "reason", "disconnected")
	}
}

func (p *PushPresence) IsActive(userID, endpoint string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()

	now := time.Now()
	active := false
	result := "missing"
	matchedConnectionID := ""
	var matchedExpiry time.Time

	for client, entry := range p.connections {
		if !now.Before(entry.expiresAt) {
			pushdiagnostics.Log("push presence expired",
				"user_id", entry.userID, "connection_id", client.connectionID,
				"endpoint_id", pushdiagnostics.EndpointID(entry.endpoint),
				"expires_at", entry.expiresAt.UTC())
			if entry.userID == userID && entry.endpoint == endpoint && !active {
				result = "expired"
				matchedConnectionID = client.connectionID
				matchedExpiry = entry.expiresAt
			}
			delete(p.connections, client)
			continue
		}

		if entry.userID == userID && entry.endpoint == endpoint {
			active = true
			result = "matched"
			matchedConnectionID = client.connectionID
			matchedExpiry = entry.expiresAt
		}
	}

	pushdiagnostics.Log("push presence lookup",
		"user_id", userID, "endpoint_id", pushdiagnostics.EndpointID(endpoint),
		"result", result, "active", active,
		"connection_id", matchedConnectionID, "expires_at", matchedExpiry.UTC())
	return active
}
