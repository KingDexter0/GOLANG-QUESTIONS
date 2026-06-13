package main

import (
	"fmt"
	"os"
	"strings"
)

func printStripeEnvVars() {
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "STRIPE_") {
			fmt.Println(entry)
		}
	}
}

func main() {}
