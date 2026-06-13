package main

import (
	"fmt"
	"net/http"
)

func getPreferenceHandler(w http.ResponseWriter, r *http.Request) {
	theme := "light"
	if cookie, err := r.Cookie("user_preference"); err == nil {
		theme = cookie.Value
	}
	fmt.Fprint(w, theme)
}

func main() {}
