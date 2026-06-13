package main

import "net/http"

func serveManifest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/manifest+json")
	http.ServeFile(w, r, "./static/manifest.json")
}

func main() {}
