package main

import "sync"

type MemoryStore struct {
	sync.RWMutex
	sessions map[string]int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{sessions: make(map[string]int)}
}

func main() {}
