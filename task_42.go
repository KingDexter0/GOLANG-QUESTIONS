package main

import (
	"crypto/rand"
	"encoding/hex"
)

func generateSecureToken() (string, error) {
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		return "", err
	}
	return hex.EncodeToString(token), nil
}

func main() {}
