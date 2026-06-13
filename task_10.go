package main

import "os"

func isDebugEnabled() bool {
	value := os.Getenv("APP_DEBUG")
	return value == "true" || value == "1"
}

func main() {}
