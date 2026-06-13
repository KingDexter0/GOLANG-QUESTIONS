package main

import (
	"fmt"
	"sync"
	"testing"
)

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

func benchmarkSessionLookup(b *testing.B) {
	store := NewUserStore()
	store.SetUser("token_abc_123", 42)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if _, found := store.GetUser("token_abc_123"); !found {
				b.Fatal("session not found")
			}
		}
	})
}

func main() {
	result := testing.Benchmark(benchmarkSessionLookup)
	fmt.Println(result)
}
