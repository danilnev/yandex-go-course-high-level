package main

import (
	"fmt"
	"net/http"
	"regexp"
)

func NameHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	if name == "" {
		fmt.Fprintf(w, "hello stranger\n")
	} else if !regexp.MustCompile(`^[a-zA-Z]+$`).MatchString(name) {
		fmt.Fprintf(w, "hello dirty hacker\n")
	} else {
		fmt.Fprintf(w, "hello %s\n", name)
	}
}

func main() {
	http.HandleFunc("/", NameHandler)

	http.ListenAndServe(":8080", nil)
}
