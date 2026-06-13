package main

import "os"

func getDatabasePort() string {
	if port := os.Getenv("DB_PORT"); port != "" {
		return port
	}
	return "5432"
}

func main() {}
