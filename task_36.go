package main

import (
	"encoding/json"
	"net/http"
)

type loginCredentials struct {
	Password string `json:"password"`
}

func loginAPIHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var credentials loginCredentials
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&credentials); err != nil {
		http.Error(w, "invalid credentials payload", http.StatusBadRequest)
		return
	}
	if credentials.Password != "secret123" {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"token": "token_abc_123"})
}

func main() {}
