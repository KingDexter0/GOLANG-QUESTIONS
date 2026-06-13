package main

import "fmt"

func validateNotificationSize(payload []byte) error {
	if len(payload) > 4096 {
		return fmt.Errorf("notification payload is %d bytes; maximum is 4096", len(payload))
	}
	return nil
}

func main() {}
