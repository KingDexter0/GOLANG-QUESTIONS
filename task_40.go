package main

import (
	"sync"
	"time"
)

type SessionItem struct {
	UserID    int
	ExpiresAt time.Time
}

func sweepExpiredSessions(store map[string]SessionItem, mu *sync.Mutex) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for now := range ticker.C {
		mu.Lock()
		for token, item := range store {
			if item.ExpiresAt.Before(now) || now.Sub(item.ExpiresAt) > 15*time.Minute {
				delete(store, token)
			}
		}
		mu.Unlock()
	}
}

func main() {}
