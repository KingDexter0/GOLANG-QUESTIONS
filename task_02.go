package main

import (
	"fmt"
	"os"
)

func printSecretKeyStatus() {
	val, exists := os.LookupEnv("SECRET_KEY")
	switch {
	case !exists:
		fmt.Println("SECRET_KEY is unset")
	case val == "":
		fmt.Println("SECRET_KEY is set but empty")
	default:
		fmt.Println("SECRET_KEY is set")
	}
}

func main() {}
