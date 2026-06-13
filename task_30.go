package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func dynamicSWHandler(w http.ResponseWriter, r *http.Request) {
	urls := []string{"/index.html", "/styles.css", "/app.js"}
	encodedURLs, err := json.Marshal(urls)
	if err != nil {
		http.Error(w, "failed to build service worker", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/javascript")
	fmt.Fprintf(w, `const CACHE_NAME = "assets-v1";
const ASSETS = %s;
self.addEventListener("install", event => {
  event.waitUntil(caches.open(CACHE_NAME).then(cache => cache.addAll(ASSETS)));
});`, encodedURLs)
}

func main() {}
