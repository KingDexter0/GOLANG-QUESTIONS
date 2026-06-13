package main

import (
	"errors"
	"os"
	"time"
)

func getServerTimeout() (time.Duration, error) {
	raw, exists := os.LookupEnv("SERVER_TIMEOUT")
	if !exists || raw == "" {
		return 0, errors.New("SERVER_TIMEOUT is missing")
	}
	return time.ParseDuration(raw)
}

func main() {}
