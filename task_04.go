package main

import "os"

func cleanup() error {
	return os.Unsetenv("TEMPORARY_AUTH_TOKEN")
}

func main() {}
