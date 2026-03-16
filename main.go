package main

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func main() {

	authService := NewAuthService()

	r := chi.NewRouter()

	r.Post("/api/user/register", func(w http.ResponseWriter, r *http.Request) {

		var req RegisterRequest

		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		err = authService.Register(req.Username, req.Password)

		if err != nil {

			if err.Error() == "username too short" {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			if err.Error() == "user already exists" {
				http.Error(w, err.Error(), http.StatusConflict)
				return
			}

			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.WriteHeader(http.StatusCreated)
	})

	r.Post("/api/user/login", func(w http.ResponseWriter, r *http.Request) {

		var req LoginRequest

		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		token, err := authService.Login(req.Username, req.Password)

		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		response := LoginResponse{
			Token: token,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})

	r.Get("/api/user/profile", func(w http.ResponseWriter, r *http.Request) {

		token := r.Header.Get("X-Session-Token")

		if token == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		user, err := authService.GetUserByToken(token)

		if err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(user)
	})

	http.ListenAndServe(":8080", r)
}
