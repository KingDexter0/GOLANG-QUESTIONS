package main

import "net/http"

func correctedHandler(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: "user", Value: "alice", Path: "/"})
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Welcome!"))
}

func main() {}
