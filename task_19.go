package main

import "net/http"

func apiSessionCookie() *http.Cookie {
	return &http.Cookie{
		Name:   "api_session",
		Value:  "token_val",
		Path:   "/api/v1",
		Domain: "api.example.com",
	}
}

func main() {}
