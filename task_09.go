package main

import (
	"errors"
	"os"
	"strconv"
)

func getMaxAttempts() (int, error) {
	raw, exists := os.LookupEnv("MAX_ATTEMPTS")
	if !exists || raw == "" {
		return 0, errors.New("MAX_ATTEMPTS is missing")
	}
	return strconv.Atoi(raw)
}

func main() {}
