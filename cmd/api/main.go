package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/cobri/cobri/internal/api"
	"github.com/cobri/cobri/internal/auth"
	"github.com/cobri/cobri/internal/config"
	"github.com/cobri/cobri/internal/db"
)

func main() {
	cfg := config.Load()

	database, err := db.New(cfg.Database.DSN())
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer database.Close()

	authSvc := auth.New(cfg.JWT.Secret, cfg.JWT.AccessTokenTTL)

	checkoutBaseURL := os.Getenv("CHECKOUT_BASE_URL")
	if checkoutBaseURL == "" {
		checkoutBaseURL = "http://localhost:8080"
	}

	webDir := os.Getenv("WEB_DIR")
	if webDir == "" {
		webDir = "web"
	}

	handler := api.NewHandler(database, authSvc, checkoutBaseURL, webDir)
	router := handler.Router()

	srv := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	go func() {
		log.Printf("API server starting on %s:%d", cfg.Server.Host, cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")
}
