package main

import (
	"net/http"
	"strings"
	"sync"
)

var GlobalSessionStore = make(map[string]int)
var storeMutex sync.Mutex

func apiLogoutHandler(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimSpace(r.Header.Get("X-Session-ID"))
	if token == "" {
		http.Error(w, "missing X-Session-ID", http.StatusBadRequest)
		return
	}

	storeMutex.Lock()
	delete(GlobalSessionStore, token)
	storeMutex.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func main() {}
