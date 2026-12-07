package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"
)

var (
	a     int = 0
	b     int = 1
	count int = 0
	mu    sync.Mutex
)

func fibonacciHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	if count == 0 || count == 1 {
		fmt.Fprintf(w, "%d\n", a)
	} else {
		fmt.Fprintf(w, "%d\n", a)
	}
	mu.Unlock()
	a, b = b, a+b
}

func fibonacciMetricHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	fmt.Fprintf(w, "rpc_duration_milliseconds_count %d\n", count)
	mu.Unlock()
}

func Metrics(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		count++
		mu.Unlock()
		next(w, r)
	}
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", Metrics(fibonacciHandler))
	mux.HandleFunc("/metrics", fibonacciMetricHandler)

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
