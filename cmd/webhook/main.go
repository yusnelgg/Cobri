package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/cobri/cobri/internal/config"
	"github.com/cobri/cobri/internal/db"
	"github.com/cobri/cobri/internal/webhook"
	"github.com/nats-io/nats.go"
)

func main() {
	cfg := config.Load()

	database, err := db.New(cfg.Database.DSN())
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer database.Close()

	nc, err := nats.Connect(cfg.NATS.URL)
	if err != nil {
		log.Fatalf("failed to connect to NATS: %v", err)
	}
	defer nc.Close()

	dispatcher := webhook.NewDispatcher(database, nc, cfg.Webhook)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go dispatcher.Start(ctx)

	log.Println("[webhook] dispatcher started")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[webhook] shutting down...")
	cancel()
}
