package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func cookieHandler(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:  "marketing_consent",
		Value: "true",
		Path:  "/",
	})
	w.WriteHeader(http.StatusOK)
}

func main() {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	recorder := httptest.NewRecorder()
	cookieHandler(recorder, req)

	result := recorder.Result()
	defer result.Body.Close()
	fmt.Println("Status:", result.StatusCode)
	for _, cookie := range result.Cookies() {
		fmt.Printf("%s=%s\n", cookie.Name, cookie.Value)
	}
}
