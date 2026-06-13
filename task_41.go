package main

import (
	"crypto/subtle"
	"net/http"
)

func verifyCSRFTokens(r *http.Request) bool {
	headerToken := r.Header.Get("X-CSRF-Token")
	cookie, err := r.Cookie("csrf_cookie")
	if err != nil || headerToken == "" || len(headerToken) != len(cookie.Value) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(headerToken), []byte(cookie.Value)) == 1
}

func main() {}
