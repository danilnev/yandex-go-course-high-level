package main

import (
	"fmt"
	"net/http"
)

var (
	a1    int = 0
	a2    int = 1
	count int = 0
)

func FibonacciHandler(w http.ResponseWriter, r *http.Request) {
	switch count {
	case 0:
		fmt.Fprintf(w, "0")
	case 1:
		fmt.Fprintf(w, "1")
	default:
		fmt.Fprintf(w, "%d", a2)
	}
	a1, a2 = a2, a1+a2
	count++
}

func main() {
	http.HandleFunc("/", FibonacciHandler)
	http.ListenAndServe(":8080", nil)
}
