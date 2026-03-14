package main

import (
	"log"
	"net/http"
	"time"

	"github.com/ra4nd0m/merchshop-go/internal/auth"
	"github.com/ra4nd0m/merchshop-go/internal/config"
	"github.com/ra4nd0m/merchshop-go/internal/handlers"
	"github.com/ra4nd0m/merchshop-go/internal/middleware"
	"github.com/ra4nd0m/merchshop-go/internal/routes"
	authservice "github.com/ra4nd0m/merchshop-go/internal/service/auth"
	"github.com/ra4nd0m/merchshop-go/internal/service/wallet"
	"github.com/ra4nd0m/merchshop-go/internal/store/postgres"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := postgres.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	if err := postgres.RunMigrations(db, "migrations"); err != nil {
		log.Fatalf("run migrations: %v", err)
	}

	txManager := postgres.NewTxManager(db)

	userRepo := postgres.NewUserRepository(db)
	merchRepo := postgres.NewMerchRepository(db)
	purchaseRepo := postgres.NewPurchaseRepository(db)
	transferRepo := postgres.NewTransferRepository(db)

	passwordManager := auth.NewPasswordManager(0)
	tokenManager := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL)

	authService := authservice.NewService(userRepo, passwordManager, tokenManager)
	walletService := wallet.NewService(txManager, userRepo, merchRepo, purchaseRepo, transferRepo)

	authHandler := handlers.NewAuthHandler(authService)
	infoHandler := handlers.NewInfoHandler(walletService)
	merchHandler := handlers.NewMerchHandler(walletService)
	coinHandler := handlers.NewCoinHandler(walletService)

	authMW := middleware.NewAuthMiddleware(tokenManager)

	router := routes.NewRouter(authHandler, infoHandler, merchHandler, coinHandler, authMW)

	srv := &http.Server{
		Addr:         cfg.HTTPAddr,
		Handler:      router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("starting server on %s", cfg.HTTPAddr)

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("listen and serve: %v", err)
	}
}
