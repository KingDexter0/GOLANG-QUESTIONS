package main

import (
	"net/http"
	"time"
)

func clearAllCookiesHandler(w http.ResponseWriter, r *http.Request) {
	for _, cookie := range r.Cookies() {
		http.SetCookie(w, &http.Cookie{
			Name:     cookie.Name,
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			Expires:  time.Unix(1, 0),
			HttpOnly: cookie.HttpOnly,
			Secure:   cookie.Secure,
		})
	}
	w.WriteHeader(http.StatusNoContent)
}

func main() {}
