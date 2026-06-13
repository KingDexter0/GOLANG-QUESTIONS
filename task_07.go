package main

import (
	"fmt"
	"os"
)

func main() {
	oldValue, existed := os.LookupEnv("API_KEY")
	_ = os.Setenv("API_KEY", "test-key-123")
	defer func() {
		if existed {
			_ = os.Setenv("API_KEY", oldValue)
		} else {
			_ = os.Unsetenv("API_KEY")
		}
	}()

	fmt.Println(os.Getenv("API_KEY"))
}
