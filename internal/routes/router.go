package routes

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/ra4nd0m/merchshop-go/internal/handlers"
	"github.com/ra4nd0m/merchshop-go/internal/middleware"
)

func NewRouter(
	logger *slog.Logger,
	authHandler *handlers.AuthHandler,
	infoHandler *handlers.InfoHandler,
	merchHandler *handlers.MerchHandler,
	coinHandler *handlers.CoinHandler,
	authMiddleware func(http.Handler) http.Handler,
) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.NewRecoverMiddleware(logger))
	r.Use(middleware.NewRequestLogMiddleware(logger))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	r.Post("/api/auth", authHandler.Authenticate)

	r.Group(func(r chi.Router) {
		r.Use(authMiddleware)
		r.Get("/api/info", infoHandler.GetInfo)
		r.Get("/api/buy/{item}", merchHandler.BuyItem)
		r.Post("/api/sendCoin", coinHandler.SendCoin)
	})

	return r
}
