package main

import (
	"fmt"
	"net/http"
	"strconv"
)

func trackViewsHandler(w http.ResponseWriter, r *http.Request) {
	count := 0
	if cookie, err := r.Cookie("counter"); err == nil {
		if parsed, parseErr := strconv.Atoi(cookie.Value); parseErr == nil {
			count = parsed
		}
	}
	count++

	http.SetCookie(w, &http.Cookie{
		Name:  "counter",
		Value: strconv.Itoa(count),
		Path:  "/",
	})
	fmt.Fprint(w, count)
}

func main() {}
