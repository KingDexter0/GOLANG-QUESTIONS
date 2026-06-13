package main

import "sync"

type UserStore struct {
	mu    sync.RWMutex
	users map[string]int
}

func NewUserStore() *UserStore {
	return &UserStore{users: make(map[string]int)}
}

func (s *UserStore) GetUser(token string) (int, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	userID, found := s.users[token]
	return userID, found
}

func (s *UserStore) SetUser(token string, userID int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.users[token] = userID
}

func main() {}
