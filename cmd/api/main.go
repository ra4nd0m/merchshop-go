package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ra4nd0m/merchshop-go/internal/config"
	"github.com/ra4nd0m/merchshop-go/internal/handlers"
	"github.com/ra4nd0m/merchshop-go/internal/logx"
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

	logger := logx.New(cfg.LogLevel, cfg.LogFormat)
	slog.SetDefault(logger)

	db, err := postgres.Open(cfg.DatabaseURL)
	if err != nil {
		logger.Error("open database:", slog.Any("error", err))
		os.Exit(1)
	}
	defer func() {
		if err := db.Close(); err != nil {
			logger.Error("close database:", slog.Any("error", err))
		}
	}()

	if err := postgres.RunMigrations(db, "migrations"); err != nil {
		logger.Error("run migrations:", slog.Any("error", err))
		os.Exit(1)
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

	router := routes.NewRouter(logger, authHandler, infoHandler, merchHandler, coinHandler, authMW)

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
		logger.Info("starting server", slog.String("addr", cfg.HTTPAddr))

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
			logger.Error("server error:", slog.Any("error", err))
			os.Exit(1)
		}
		return
	case <-ctx.Done():
		logger.Info("shutting down server...")
	}

	stop()

	shutdpwnCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdpwnCtx); err != nil {
		logger.Error("graceful shutdown failed:", slog.Any("error", err))

		if err := srv.Close(); err != nil {
			logger.Error("force close server:", slog.Any("error", err))
		}
	}
	logger.Info("server stopped")
}
