package main

import (
	"fmt"
	"log"
	"net/http"
)

func answerHandler(w http.ResponseWriter, r *http.Request) {
	login, _, _ := r.BasicAuth()
	fmt.Fprintf(w, "Welcome, %s!", login)
}

func Authorization(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		login, password, ok := r.BasicAuth()

		if !ok || login == "" || password == "" {
			w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	}
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/answer", Authorization(answerHandler))

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
