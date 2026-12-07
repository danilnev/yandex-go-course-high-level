package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type Store struct {
	users map[int]User
	mutex sync.RWMutex
}

func (s *Store) CreateUser(name string, age int) User {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	id := len(s.users) + 1
	newUser := User{id, name, age}
	s.users[id-1] = newUser
	return newUser
}

func (s *Store) GetUser(id int) (User, bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	user, exists := s.users[id-1]
	return user, exists
}

func NewStore() *Store {
	return &Store{
		users: make(map[int]User),
	}
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func loggingMiddleware(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		rw := &responseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		next.ServeHTTP(rw, r)

		duration := time.Since(start)

		logger.Info(
			"http request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", rw.statusCode),
			slog.Duration("duration", duration),
		)
	})
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	store := NewStore()

	mux := http.NewServeMux()

	mux.HandleFunc("POST /users", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Name string `json:"name"`
			Age  int    `json:"age"`
		}

		err := json.NewDecoder(r.Body).Decode(&input)
		if err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		user := store.CreateUser(input.Name, input.Age)

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(user)
	})

	mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id <= 0 {
			http.Error(w, "Invalid user ID", http.StatusBadRequest)
			return
		}

		user, exists := store.GetUser(id)

		if !exists {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}

		json.NewEncoder(w).Encode(user)
	})

	handler := loggingMiddleware(logger, mux)

	if err := http.ListenAndServe(":8080", handler); err != nil {
		logger.Error("server error", slog.String("error", err.Error()))
	}
}
