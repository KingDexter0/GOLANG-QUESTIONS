package main

import (
	"net/http"
	"strings"
)

func isServiceWorkerFetch(r *http.Request) bool {
	value := strings.TrimSpace(strings.ToLower(r.Header.Get("X-Service-Worker")))
	return value == "true" || value == "1"
}

func main() {}
