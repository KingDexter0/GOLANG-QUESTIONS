package main

import "sync"

type MemoryStore struct {
	sync.RWMutex
	sessions map[string]int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{sessions: make(map[string]int)}
}

func (m *MemoryStore) SetSession(token string, userID int) {
	m.Lock()
	defer m.Unlock()

	if m.sessions == nil {
		m.sessions = make(map[string]int)
	}
	m.sessions[token] = userID
}

func main() {
	store := NewMemoryStore()
	store.SetSession("token_abc_123", 42)
}
