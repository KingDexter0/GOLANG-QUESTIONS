package main

import "os"

func init() {
	if _, exists := os.LookupEnv("APP_ENV"); !exists {
		_ = os.Setenv("APP_ENV", "production")
	}
}

func main() {}
