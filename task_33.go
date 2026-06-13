package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
)

type WorkerLog struct {
	Message string
}

func handleWorkerLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if mediaType := strings.ToLower(strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0])); mediaType != "text/plain" {
		http.Error(w, "Content-Type must be text/plain", http.StatusUnsupportedMediaType)
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	if err != nil {
		http.Error(w, "invalid log payload", http.StatusBadRequest)
		return
	}
	entry := WorkerLog{Message: string(body)}
	log.Printf("service worker error: %s", entry.Message)
	fmt.Fprintln(w, "received")
}

func main() {}
