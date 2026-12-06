package main

import (
	"fmt"
	"log"
	"net/http"
	"regexp"
)

var validName = regexp.MustCompile(`^[a-zA-Z]+$`)

// Основной обработчик
var HelloHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	fmt.Fprintf(w, "hello %s", name)
})

// Проверка имени
func Sanitize(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")

		if !validName.MatchString(name) {
			fmt.Fprint(w, "hello dirty hacker")
			return
		}

		next(w, r)
	}
}

// Установка имени по умолчанию
func SetDefaultName(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")

		if name == "" {
			query := r.URL.Query()
			query.Set("name", "stranger")
			r.URL.RawQuery = query.Encode()
		}

		next(w, r)
	}
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/hello", SetDefaultName(Sanitize(HelloHandler)))

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
