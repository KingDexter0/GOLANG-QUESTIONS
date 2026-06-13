package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

func isValidSignature(value, signature string, secret []byte) bool {
	provided, err := hex.DecodeString(signature)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(value))
	expected := mac.Sum(nil)
	return hmac.Equal(provided, expected)
}

func main() {}
