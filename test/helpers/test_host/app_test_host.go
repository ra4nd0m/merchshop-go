package test_host

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ra4nd0m/merchshop-go/internal/handlers"
	"github.com/ra4nd0m/merchshop-go/internal/middleware"
	"github.com/ra4nd0m/merchshop-go/internal/routes"
	"github.com/ra4nd0m/merchshop-go/internal/security"
	"github.com/ra4nd0m/merchshop-go/internal/service/auth"
	"github.com/ra4nd0m/merchshop-go/internal/service/wallet"
	"github.com/ra4nd0m/merchshop-go/internal/store/postgres"
	"github.com/ra4nd0m/merchshop-go/test/helpers/testdb"
	"github.com/ra4nd0m/merchshop-go/test/helpers/testlog"
)

const (
	testJWTSecret = "app-test-secret"
	testJWTTTL    = 24 * time.Hour
)

type App struct {
	DB      *sql.DB
	Server  *httptest.Server
	Client  *http.Client
	BaseURL string
}

type AuthResponse struct {
	Token string `json:"token"`
}

type ErrorResponse struct {
	Errors string `json:"errors"`
}

func Setup(t *testing.T, migrationsDir string) *App {
	t.Helper()

	db := testdb.Setup(t, migrationsDir)
	logger := testlog.New()

	txManager := postgres.NewTxManager(db)

	userRepo := postgres.NewUserRepository(db)
	merchRepo := postgres.NewMerchRepository(db)
	purchaseRepo := postgres.NewPurchaseRepository(db)
	transferRepo := postgres.NewTransferRepository(db)

	passwordManager := security.NewPasswordManager(0)
	tokenManager := security.NewTokenManager(testJWTSecret, testJWTTTL)

	authService := auth.NewService(userRepo, passwordManager, tokenManager)
	walletService := wallet.NewService(txManager, userRepo, merchRepo, purchaseRepo, transferRepo)

	authHandler := handlers.NewAuthHandler(authService)
	infoHandler := handlers.NewInfoHandler(walletService)
	merchHandler := handlers.NewMerchHandler(walletService)
	coinHandler := handlers.NewCoinHandler(walletService)

	authMW := middleware.NewAuthMiddleware(tokenManager)

	router := routes.NewRouter(
		logger,
		authHandler,
		infoHandler,
		merchHandler,
		coinHandler,
		authMW,
	)

	server := httptest.NewServer(router)

	t.Cleanup(func() {
		server.Close()
	})

	return &App{
		DB:      db,
		Server:  server,
		Client:  server.Client(),
		BaseURL: server.URL,
	}
}
