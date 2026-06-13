package main

import "net/http"

func setSessionHandler(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:  "session_token",
		Value: "xyz987",
		Path:  "/",
	})
	w.WriteHeader(http.StatusNoContent)
}

func main() {}
