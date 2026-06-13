package main

import "net/http"

func serveScopedWorker(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Service-Worker-Allowed", "/")
	w.Header().Set("Content-Type", "application/javascript")
	http.ServeFile(w, r, "./static/js/sw.js")
}

func main() {}
