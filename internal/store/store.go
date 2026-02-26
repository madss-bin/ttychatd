package store

import (
	"net"
	"sync"
)

type Session struct {
	Conn     net.Conn
	Username string
	PubKey   string
	Addr     string
}

type Registry struct {
	mu       sync.RWMutex
	sessions map[string]*Session
}

func New() *Registry {
	return &Registry{sessions: make(map[string]*Session)}
}

func (r *Registry) Add(s *Session) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.sessions[s.Username]; exists {
		return false
	}
	r.sessions[s.Username] = s
	return true
}

func (r *Registry) Remove(username string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.sessions, username)
}

func (r *Registry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.sessions))
	for name := range r.sessions {
		names = append(names, name)
	}
	return names
}

func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.sessions)
}

func (r *Registry) Broadcast(data []byte, excludeUser string) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for name, s := range r.sessions {
		if name == excludeUser {
			continue
		}
		_, _ = s.Conn.Write(data)
	}
}
