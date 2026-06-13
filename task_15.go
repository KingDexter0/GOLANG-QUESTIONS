package main

import "net/http"

func secureAuthCookie() *http.Cookie {
	return &http.Cookie{
		Name:     "auth_token",
		Value:    "secure-payload",
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	}
}

func main() {}
