package main

import (
	"errors"
	"net/http"
	"strings"
)

func extractBearerToken(r *http.Request) (string, error) {
	scheme, token, found := strings.Cut(strings.TrimSpace(r.Header.Get("Authorization")), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
		return "", errors.New("invalid Authorization header")
	}
	if strings.ContainsAny(token, " \t\r\n") {
		return "", errors.New("bearer token contains whitespace")
	}
	return token, nil
}

func main() {}
