package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/ra4nd0m/merchshop-go/internal/config"
	"github.com/ra4nd0m/merchshop-go/internal/handlers"
	"github.com/ra4nd0m/merchshop-go/internal/middleware"
	"github.com/ra4nd0m/merchshop-go/internal/routes"
	"github.com/ra4nd0m/merchshop-go/internal/security"
	"github.com/ra4nd0m/merchshop-go/internal/service/auth"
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
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("close database: %v", err)
		}
	}()

	if err := postgres.RunMigrations(db, "migrations"); err != nil {
		log.Fatalf("run migrations: %v", err)
	}

	txManager := postgres.NewTxManager(db)

	userRepo := postgres.NewUserRepository(db)
	merchRepo := postgres.NewMerchRepository(db)
	purchaseRepo := postgres.NewPurchaseRepository(db)
	transferRepo := postgres.NewTransferRepository(db)

	passwordManager := security.NewPasswordManager(0)
	tokenManager := security.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL)

	authService := auth.NewService(userRepo, passwordManager, tokenManager)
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

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	serverErrCh := make(chan error, 1)

	go func() {
		log.Printf("starting server on %s", cfg.HTTPAddr)

		err := srv.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrCh <- err
			return
		}

		serverErrCh <- nil
	}()

	select {
	case err := <-serverErrCh:
		if err != nil {
			log.Fatalf("server error: %v", err)
		}
		return
	case <-ctx.Done():
		log.Println("shutting down server...")
	}

	stop()

	shutdpwnCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdpwnCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)

		if err := srv.Close(); err != nil {
			log.Printf("force close server %v", err)
		}
	}
	log.Println("server stopped")
}
