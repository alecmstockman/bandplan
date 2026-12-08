package realtime

import (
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
		return
	}

	p.connections[client] = pushPresenceEntry{
		userID:    client.userID,
		endpoint:  endpoint,
		expiresAt: time.Now().Add(pushPresenceTimeout),
	}
}

func (p *PushPresence) remove(client *Client) {
	p.mu.Lock()
	defer p.mu.Unlock()

	delete(p.connections, client)
}

func (p *PushPresence) IsActive(userID, endpoint string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()

	now := time.Now()
	active := false

	for client, entry := range p.connections {
		if !now.Before(entry.expiresAt) {
			delete(p.connections, client)
			continue
		}

		if entry.userID == userID && entry.endpoint == endpoint {
			active = true
		}
	}

	return active
}
