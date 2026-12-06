package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, middleware!")
}

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slog.Info("incoming request", slog.String("method", r.Method), slog.String("path", r.URL.Path))

		next.ServeHTTP(w, r)
	})
}

func main() {
	mux := http.NewServeMux()

	hh := http.HandlerFunc(helloHandler)

	mux.Handle("/hello", Logger(hh))

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
