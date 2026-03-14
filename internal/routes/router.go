package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/ra4nd0m/merchshop-go/internal/handlers"
)

func NewRouter(authHandler *handlers.AuthHandler) http.Handler {
	r := chi.NewRouter()

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	r.Post("/api/auth", authHandler.Authenticate)

	return r
}
