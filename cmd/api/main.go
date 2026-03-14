package main

import (
	"log"
	"net/http"
	"time"

	"github.com/ra4nd0m/merchshop-go/internal/config"
	apphttp "github.com/ra4nd0m/merchshop-go/internal/http"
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

	router := apphttp.NewRouter()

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
